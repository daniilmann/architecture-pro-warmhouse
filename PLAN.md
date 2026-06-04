# План реализации: architecture-pro-warmhouse

## Обзор

Цель: реализовать минимальную To-Be систему «Умный дом» по текущим архитектурным артефактам: 3 Go microservices `apps/iam`, `apps/devices`, `apps/telemetry`, отдельный Vue UI, один PostgreSQL инстанс с тремя базами `UsersDB`, `DevicesDB`, `TelemetryDB`, NATS для событий триггеров.

План не включает Dockerfile/docker-compose: по подтвержденному решению пользователь реализует container-часть самостоятельно. Video Service и Mail Provider остаются заглушками.

## Архитектурные границы

### `apps/iam`

Ответственность:

- регистрация пользователя;
- логин;
- refresh/logout токенов;
- отдельная валидация JWT для других сервисов;
- владение `UsersDB`;
- создание пользователя с паролем `123`;
- заглушка Mail Provider.

Не должен:

- читать `DevicesDB` или `TelemetryDB`;
- знать про устройства, сценарии и телеметрию;
- ходить в NATS.

### `apps/devices`

Ответственность:

- управление устройствами;
- управление сценариями;
- управление триггерами;
- владение `DevicesDB`;
- вызов IAM для валидации JWT;
- публикация `TriggerUpdated` в NATS;
- получение `TriggerOccurred` из NATS;
- применение сценариев после срабатывания триггера;
- заглушка Video Service.

Не должен:

- валидировать JWT локально как источник истины;
- читать `UsersDB`;
- читать `TelemetryDB`;
- синхронно вызывать Telemetry для обработки каждого измерения.

### `apps/telemetry`

Ответственность:

- прием телеметрии от модуля;
- сохранение телеметрии в `TelemetryDB`;
- загрузка триггеров из Devices при старте;
- получение `TriggerUpdated` из NATS;
- локальная проверка поступающих значений против известных триггеров;
- публикация `TriggerOccurred` в NATS;
- простой batch/cache repository по C4 Code Telemetry.

Не должен:

- управлять устройствами или сценариями;
- менять `DevicesDB`;
- валидировать пользовательский JWT для модулей, пока это не подтверждено отдельным решением.

## Предлагаемая структура

### Общая структура

- `apps/iam`
- `apps/devices`
- `apps/telemetry`
- `ui`
- `pkg/trace` или локальные trace-модули в каждом сервисе
- `pkg/httpx` или локальные HTTP helpers
- `pkg/natsx` или локальные NATS helpers

Если учебная цель важнее переиспользования, общие `pkg/*` можно не выделять сразу. Минимальный вариант: дублировать небольшую trace-обвязку в сервисах, а общий пакет добавить только после повторения в 2-3 местах.

### Структура Go-сервиса

Для каждого сервиса:

- `cmd/<service>/main.go` — composition root.
- `internal/config` — env/config parsing.
- `internal/http` — Gin routes, request/response DTO, middleware.
- `internal/service` — use cases.
- `internal/repository` — pgx-доступ к своей БД.
- `internal/model` — доменные структуры сервиса.
- `internal/trace` — trace_id extraction/generation/log fields.
- `internal/app` — сборка зависимостей.

Дополнительно:

- `apps/iam/internal/jwt`
- `apps/iam/internal/mailstub`
- `apps/devices/internal/iamclient`
- `apps/devices/internal/nats`
- `apps/devices/internal/videostub`
- `apps/telemetry/internal/devicesclient`
- `apps/telemetry/internal/nats`
- `apps/telemetry/internal/worker`

## HTTP contracts

### Общие HTTP правила

Для всех сервисов:

- `X-Trace-Id` принимается во входящем запросе.
- Если заголовка нет, сервис генерирует новый `trace_id`.
- Все исходящие HTTP-запросы передают `X-Trace-Id`.
- Все ответы могут возвращать `X-Trace-Id`.
- Все логи содержат `trace_id`, `service`, `operation`, `status`.

Единый формат ошибки:

- `error.code`
- `error.message`

### IAM API

Базовый порт по OpenAPI: `8080`.

#### `POST /auth/sign-in`

Назначение: регистрация пользователя.

Request:

- `email`: string, email.

Поведение:

- если пользователь не существует, создать пользователя;
- пароль всегда `123`;
- создать tenant по умолчанию, если реализация требует `tenantId` в JWT;
- Mail Provider не вызывать реально, только stub/log;
- пароль в ответ не возвращать.

Responses:

- `201` — пользователь создан.
- `400 bad_request` — некорректный email/body.
- `403 user_already_exists` — пользователь уже существует.

Стоп-точка: если нужен не один tenant по умолчанию, а ввод `tenant_name` при регистрации, это новое решение пользователя.

#### `POST /auth/login`

Request:

- `email`
- `password`

Поведение:

- для свежезарегистрированного пользователя ожидаемый пароль `123`;
- при успехе вернуть access/refresh токены;
- JWT payload должен включать поля из OpenAPI: `id`, `tenantId`, `email`, `createdAt`, `expiresIn`.

Responses:

- `200` с `access_token`, `refresh_token`.
- `400 bad_request`.
- `401 invalid_credentials`.

#### `POST /auth/refresh`

Headers:

- `Authorization: Bearer <refresh_token>`

Responses:

- `200` с новой парой токенов.
- `400 bad_request`.
- `401 invalid_refresh_token`.

#### `POST /auth/logout`

Request:

- `access_token`
- `refresh_token`

Минимальное поведение:

- принять запрос;
- если в MVP нет server-side blacklist, считать logout идемпотентным;
- при наличии token storage/blacklist — инвалидировать пару токенов.

Responses:

- `200`.
- `400 bad_request`.
- `401 invalid_token`.

Стоп-точка: если пользователь хочет полноценную серверную инвалидизацию JWT до истечения срока, нужно новое решение о хранении сессий/refresh-токенов.

#### `POST /auth/validate`

Новый подтвержденный endpoint.

Headers:

- `Authorization: Bearer <access_token>`

Response `200`:

- `valid`: true.
- `userId`: uuid.
- `tenantId`: uuid.
- `email`: string.
- `expiresAt`: date-time или `expiresIn`: int64.

Responses:

- `200`.
- `400 bad_request`.
- `401 invalid_token`.
- `401 expired_token`.

Используется `apps/devices` для проверки запросов UI.

## Devices API

Базовый порт по OpenAPI: `8081`.

Все пользовательские endpoints требуют:

- `Authorization: Bearer <access_token>`
- `X-Trace-Id` опционально.

Перед выполнением use case сервис вызывает IAM `POST /auth/validate`.

### `POST /devices`

Request:

- `tenantId`
- `type`
- `name`
- `status`
- `state`

Response `201`:

- `id`
- `tenantId`
- `type`
- `name`
- `status`
- `state`

Responses:

- `201`.
- `400 bad_request`.
- `401 unauthorized`.
- `403 forbidden`.

Правило доступа:

- `tenantId` в request должен совпадать с `tenantId` из валидированного JWT.
- Если не совпадает: `403 forbidden`.

### `GET /devices`

Разрешенное расширение API.

Query:

- `tenantId` опционально; если отсутствует, используется `tenantId` из JWT.

Response `200`:

- массив устройств с полями `id`, `tenantId`, `type`, `name`, `status`, `state`.

Responses:

- `200`.
- `401 unauthorized`.
- `403 forbidden`.

### `PUT /devices/{id}`

Полное обновление устройства.

Request:

- `tenantId`
- `type`
- `name`
- `status`
- `state`

Responses:

- `200`.
- `400 bad_request`.
- `401 unauthorized`.
- `403 forbidden`.
- `404 device_not_found`.

### `PATCH /devices/{id}`

Частичное обновление устройства.

Request:

- минимум одно из: `tenantId`, `type`, `name`, `status`, `state`.

Responses:

- `200`.
- `400 bad_request`.
- `401 unauthorized`.
- `403 forbidden`.
- `404 device_not_found`.

### `GET /scenarios`

Разрешенное расширение API.

Query:

- `tenantId` опционально; если отсутствует, используется `tenantId` из JWT.
- `deviceId` опционально.

Response `200`:

- массив сценариев:
  - `id`
  - `deviceId`
  - `triggerId`
  - `state`
  - `status`

Responses:

- `200`.
- `401 unauthorized`.
- `403 forbidden`.

### Минимальные endpoints для сценариев и триггеров

Чтобы Telemetry могла загрузить триггеры при старте, нужен внутренний HTTP endpoint Devices.

#### `GET /internal/triggers`

Назначение: Telemetry загружает все активные триггеры.

Security MVP:

- без пользовательского JWT;
- ограничить сетевым контуром compose/local environment;
- передавать `X-Trace-Id`.

Response `200`:

- массив:
  - `triggerID`
  - `deviceID`
  - `type`
  - `value`

Стоп-точка: если нужно сервис-сервис auth вместо доверенного internal endpoint, нужно новое решение пользователя.

#### `POST /scenarios`

Нужен, если UI должен создавать сценарии.

Request:

- `deviceId`
- `triggerId`
- `state`
- `status`

Response `201`:

- `id`
- `deviceId`
- `triggerId`
- `state`
- `status`

#### `POST /triggers`

Нужен, если UI должен создавать триггеры.

Request:

- `deviceId`
- `type`
- `value`

Response `201`:

- `id`
- `deviceId`
- `type`
- `value`

Side effect:

- после создания/изменения триггера Devices публикует `TriggerUpdated`.

Если не реализовывать создание сценариев/триггеров через UI, их можно seed-ить миграцией/тестовыми данными. Но тогда `GET /scenarios` будет только read-only.

## Telemetry API

Базовый порт по OpenAPI: `8082`.

### `POST /telemetry/{deviceId}/{value}`

Назначение: модуль умного дома отправляет значение телеметрии.

Path:

- `deviceId`: uuid.
- `value`: number.

Поведение:

- создать `DeviceValue`:
  - `deviceID`
  - `value`
  - `occurredAt`
- сохранить значение через cached/batch repository;
- передать значение в `TriggersWorker`;
- если значение удовлетворяет триггеру, опубликовать `TriggerOccurred`.

Responses:

- `201`.
- `400 bad_value`.
- `403 forbidden`.
- `404 device_not_found`.

Стоп-точка: проверка `device_not_found` требует либо синхронного запроса к Devices, либо локального справочника устройств. В C4 для Telemetry явно указана загрузка триггеров, но не устройств. Для MVP можно не проверять существование устройства и не возвращать `404`, либо проверять только наличие deviceId среди загруженных триггеров. Для строгого `404` нужно новое решение пользователя.

## NATS contracts

### Общие правила NATS

- Все сообщения публикуются с `X-Trace-Id` в NATS headers.
- Если входящее сообщение не содержит `X-Trace-Id`, consumer генерирует новый trace_id.
- Consumer логирует subject, trace_id, event type, success/error.
- Payload JSON.
- События должны быть идемпотентны на стороне consumer.

### Subject names

Предлагаемые subject names:

- `devices.trigger.updated`
- `telemetry.trigger.occurred`

Эти имена соответствуют направлению события, а не команде.

### `devices.trigger.updated`

Publisher: `apps/devices`.

Consumer: `apps/telemetry`.

Когда публикуется:

- trigger создан;
- trigger изменен;
- trigger включен/отключен, если появится поле активности;
- trigger удален — только если пользователь подтвердит delete-семантику.

Payload по `C4_Code_Telemetry.puml`:

- `trigger`
  - `triggerID`
  - `deviceID`
  - `type`
  - `value`

Рекомендуемое расширение без изменения смысла:

- `eventId`
- `occurredAt`
- `operation`: `created` или `updated`

Стоп-точка: `Trigger` в C4 Code содержит только `triggerID`, `type`, `value`, но для привязки к устройству ER содержит `device_id`. Без `deviceID` Telemetry не сможет сопоставить значение устройства с триггером. В плане используется `deviceID` как вывод из ER. Если пользователь запрещает расширять payload, нужно новое решение.

### `telemetry.trigger.occurred`

Publisher: `apps/telemetry`.

Consumer: `apps/devices`.

Когда публикуется:

- Telemetry получила значение;
- `TriggersWorker` нашел подходящий trigger;
- событие еще не было опубликовано для того же условия в рамках выбранной антидребезговой политики.

Payload по `C4_Code_Telemetry.puml`:

- `triggerID`
- `occurredAt`

Рекомендуемое расширение:

- `eventId`
- `deviceID`
- `value`

Стоп-точка: C4 Code задает только `triggerID` и `occurredAt`. Devices может найти scenario по `triggerID`, поэтому `deviceID/value` не обязательны. Если нужны аудит и отладка сценариев, расширение полезно, но это уже отдельное решение.

## Базы данных

### `UsersDB`

Владелец: `apps/iam`.

Таблицы по ER:

- `User`
- `UserLog`
- `Tenants`

Минимальные требования:

- email уникален;
- password хранится не в открытом виде, даже если стандартный пароль `123`;
- tenant создается и связывается с user;
- user log можно отложить, если не требуется для MVP.

Стоп-точка: если учебное ограничение требует буквально хранить `123` как строку, это нужно подтвердить отдельно. Архитектурно безопаснее хранить hash от `123`.

### `DevicesDB`

Владелец: `apps/devices`.

Таблицы по ER:

- `Devices`
- `Scenario`
- `Trigger`
- `ChangeLog`

Минимальные требования:

- `tenant_id` хранится как внешний идентификатор из IAM, но без cross-db foreign key;
- `device_id` связывает devices, triggers, scenarios внутри DevicesDB;
- изменения устройств/сценариев/триггеров пишутся в `ChangeLog`, если это входит в MVP;
- при изменении Trigger публикуется NATS event.

### `TelemetryDB`

Владелец: `apps/telemetry`.

Таблицы по ER:

- `Telemetry`

Минимальные требования:

- составной ключ: `device_id`, `occurred_at`;
- `device_id` хранится как внешний идентификатор из DevicesDB, но без cross-db foreign key;
- запись может идти батчами;
- потеря процесса не должна приводить к неожиданно большой потере данных: для MVP допустим малый in-memory buffer, но это риск.

## Этапы реализации

### Этап 0. Каркас и правила интеграции

1. Создать каркасы `apps/iam`, `apps/devices`, `apps/telemetry`.
2. Зафиксировать порты:
   - IAM: `8080`
   - Devices: `8081`
   - Telemetry: `8082`
3. Добавить health endpoints в каждый сервис:
   - `GET /health`
4. Добавить trace middleware:
   - читать/генерировать `X-Trace-Id`;
   - добавлять в logs;
   - прокидывать в outbound HTTP/NATS.
5. Подготовить config:
   - service port;
   - database DSN;
   - NATS URL;
   - IAM URL;
   - Devices URL.

Проверка:

- каждый сервис стартует отдельно;
- `/health` отвечает;
- logs содержат `trace_id`.

### Этап 1. IAM

1. Реализовать `UsersDB` migration.
2. Реализовать User Repository.
3. Реализовать Tenant Repository.
4. Реализовать регистрацию `POST /auth/sign-in`.
5. Реализовать стандартный пароль `123` через hash.
6. Реализовать Mail Provider stub.
7. Реализовать login.
8. Реализовать JWT Service.
9. Реализовать refresh.
10. Реализовать logout в минимальной идемпотентной форме.
11. Реализовать `POST /auth/validate`.

Проверка:

- регистрация нового email возвращает `201`;
- повторная регистрация возвращает `403`;
- login с `123` возвращает токены;
- login с неверным паролем возвращает `401`;
- validate с access token возвращает `tenantId`;
- validate с битым токеном возвращает `401`.

### Этап 2. Devices без NATS

1. Реализовать `DevicesDB` migration.
2. Реализовать IAM client для `POST /auth/validate`.
3. Реализовать auth middleware.
4. Реализовать Device Repository.
5. Реализовать `POST /devices`.
6. Реализовать `GET /devices`.
7. Реализовать `PUT /devices/{id}`.
8. Реализовать `PATCH /devices/{id}`.
9. Реализовать Scenario Repository.
10. Реализовать `GET /scenarios`.
11. Реализовать минимальные create endpoints для scenario/trigger, если UI должен создавать данные.
12. Реализовать `GET /internal/triggers`.
13. Реализовать Video Service stub.

Проверка:

- без токена Devices возвращает `401`;
- с валидным токеном можно создать устройство;
- нельзя создать устройство для чужого `tenantId`;
- `GET /devices` возвращает только данные tenant из JWT;
- `GET /internal/triggers` возвращает триггеры в формате Telemetry.

### Этап 3. Telemetry без NATS publish

1. Реализовать `TelemetryDB` migration.
2. Реализовать Devices client для загрузки триггеров.
3. Реализовать Telemetry Repository.
4. Реализовать cached/batch save по C4 Code Telemetry.
5. Реализовать `POST /telemetry/{deviceId}/{value}`.
6. Реализовать `TriggersWorker`.
7. При старте загрузить triggers из Devices.
8. Проверять incoming telemetry value against triggers.

Проверка:

- telemetry request возвращает `201`;
- значение сохраняется в `TelemetryDB`;
- worker получает значение;
- trigger matching покрыт unit-тестами.

### Этап 4. NATS интеграция

1. В Devices добавить publisher `devices.trigger.updated`.
2. В Telemetry добавить consumer `devices.trigger.updated`.
3. В Telemetry обновлять локальный список triggers через `UpdateTrigger`.
4. В Telemetry добавить publisher `telemetry.trigger.occurred`.
5. В Devices добавить consumer `telemetry.trigger.occurred`.
6. В Devices по `triggerID` находить active scenarios.
7. В Devices менять состояние целевого устройства согласно scenario.

Проверка:

- изменение trigger в Devices доходит до Telemetry;
- telemetry value вызывает `TriggerOccurred`;
- Devices получает событие;
- scenario меняет состояние устройства;
- trace_id сохраняется от HTTP request до NATS consumer logs.

### Этап 5. Vue UI

1. Создать отдельный Vue UI.
2. Экран регистрации:
   - email;
   - после регистрации показать, что стандартный пароль `123`.
3. Экран login.
4. Хранение access/refresh token на клиенте в минимальной форме для MVP.
5. Экран списка устройств через `GET /devices`.
6. Форма создания устройства.
7. Экран списка сценариев через `GET /scenarios`.
8. Минимальные controls для patch/update device.
9. Обработка `401`:
   - попробовать refresh;
   - если refresh не прошел, отправить на login.

Проверка:

- пользователь регистрируется;
- логинится с `123`;
- видит устройства;
- создает устройство;
- видит сценарии;
- изменение состояния отображается после scenario-trigger flow.

## Порядок тестирования

### Unit tests

IAM:

- password hashing для `123`;
- JWT create/validate;
- login success/failure;
- duplicate email;
- validate expired/invalid token.

Devices:

- auth middleware вызывает IAM client;
- tenant mismatch дает forbidden;
- device create/update/patch;
- scenario lookup by triggerID;
- trigger event payload builder.

Telemetry:

- parsing path params `deviceId/value`;
- telemetry save use case;
- trigger matching;
- `UpdateTrigger`;
- `TriggerOccurred` creation;
- batch repository behavior.

### Integration tests

1. IAM + UsersDB.
2. Devices + DevicesDB + fake IAM validate.
3. Telemetry + TelemetryDB + fake Devices internal triggers.
4. Devices + NATS + Telemetry event flow.
5. Full flow:
   - register;
   - login;
   - create device;
   - create trigger/scenario;
   - send telemetry;
   - receive scenario effect.

### Contract tests

Проверять соответствие:

- `iam.openapi.yaml`;
- `devices.openapi.yaml` плюс разрешенные `GET /devices`, `GET /scenarios`;
- `telemetry.openapi.yaml`;
- NATS payloads из `C4_Code_Telemetry.puml`.

### Manual smoke

1. Запустить PostgreSQL/NATS/container окружение, когда пользователь подготовит.
2. Зарегистрировать пользователя.
3. Войти с паролем `123`.
4. Создать устройство.
5. Создать trigger и scenario.
6. Отправить telemetry value.
7. Проверить:
   - telemetry сохранена;
   - `TriggerOccurred` опубликован;
   - Devices применил scenario;
   - logs показывают один `trace_id` по цепочке.

## Риски

### Cross-db связи из ER не enforce-ятся БД

`tenant_id` в DevicesDB и `device_id` в TelemetryDB являются внешними идентификаторами, но не настоящими foreign key между базами.

Митигация:

- проверять tenant через IAM validate;
- проверять device ownership в Devices;
- не делать cross-db join;
- держать владельца данных единственным источником истины.

### `TriggerUpdated` payload неполный в C4 Code

C4 Code задает `Trigger { triggerID, type, value }`, но ER задает `device_id` у Trigger.

Митигация:

- включить `deviceID` в событие как необходимый атрибут для matching;
- остановиться, если пользователь хочет строго оставить только поля C4 Code.

### `Telemetry 404 device_not_found` неоднозначен

OpenAPI Telemetry содержит `404`, но архитектурно Telemetry не владеет устройствами.

Митигация:

- для MVP не делать строгую проверку устройства;
- либо считать известными только устройства из загруженных triggers;
- для строгой проверки запросить отдельное решение.

### Logout может быть формальным

JWT stateless logout без blacklist не инвалидирует access token немедленно.

Митигация:

- короткий TTL access token;
- refresh token storage/blacklist только после отдельного решения.

### In-memory batch в Telemetry может терять данные

Если процесс упадет до flush, часть telemetry потеряется.

Митигация:

- небольшой batch;
- регулярный flush;
- явно принять как MVP-компромисс.

## Стоп-точки

Нельзя продолжать без нового решения пользователя, если возникает одно из условий:

- нужно строго проверять существование устройства в Telemetry перед записью;
- требуется service-to-service authentication для `/internal/triggers`;
- нужно расширить `TriggerUpdated` строго сверх/вопреки C4 Code;
- нужен полноценный logout с server-side token revocation;
- нужен не стандартный tenant при регистрации, а пользовательский tenant model;
- Video Service должен стать реальным streaming-сервисом;
- Mail Provider должен отправлять настоящие письма;
- Docker/container часть нужно реализовывать агенту;
- UI должен управлять созданием сценариев и триггеров, но endpoints для create/update сценариев/триггеров не утверждены;
- требуется production-надежность telemetry delivery вместо MVP batch/in-memory подхода.

## Success Criteria

- [ ] Есть 3 Go-сервиса: `apps/iam`, `apps/devices`, `apps/telemetry`.
- [ ] Каждый сервис владеет только своей БД.
- [ ] Один PostgreSQL инстанс содержит `UsersDB`, `DevicesDB`, `TelemetryDB`.
- [ ] IAM регистрирует пользователя с паролем `123`.
- [ ] IAM выдает и валидирует JWT через отдельный endpoint.
- [ ] Devices валидирует JWT через IAM.
- [ ] Devices поддерживает `POST /devices`, `GET /devices`, `PUT /devices/{id}`, `PATCH /devices/{id}`.
- [ ] Devices поддерживает `GET /scenarios`.
- [ ] Telemetry принимает `POST /telemetry/{deviceId}/{value}`.
- [ ] NATS передает `TriggerUpdated` и `TriggerOccurred`.
- [ ] `trace_id` проходит через HTTP, NATS и логи.
- [ ] Video Service и Mail Provider остаются заглушками.
- [ ] Vue UI работает отдельно от Go-сервисов.