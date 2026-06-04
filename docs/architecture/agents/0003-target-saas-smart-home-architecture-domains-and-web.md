# ADR-0003: Целевая SaaS-архитектура с web-приложением и доменными границами

**Дата**: 2026-06-03
**Статус**: superseded by ADR-0004
**Supersedes**: ADR-0002
**Deciders**: пользователь, Codex

## Context

Компания "Теплый дом" переходит от Go-монолита с PostgreSQL к SaaS-экосистеме умных поселков. Текущий монолит `apps/smart_home` хранит только `sensors`, предоставляет CRUD по датчикам и синхронно получает температуру из `temperature-api`; пользователей, домов, сценариев, команд управления и web-приложения в коде сейчас нет.

ADR-0002 сузил MVP до реалистичного набора сервисных границ, но в нем не были явно отражены пользовательское web-приложение и доменная модель. Из-за этого сервисы выглядели как технический список, а не как следствие bounded contexts и пользовательских сценариев.

Проект учебный. Архитектура должна быть достаточно полной, чтобы показать To-Be решение и миграцию, но достаточно простой, чтобы ее могла реализовать небольшая команда без production-grade IoT platform.

## Decision

Принять целевую архитектуру как SaaS-систему с web-приложением для пользователей и службы поддержки, API-слоем для маршрутизации запросов и пятью backend bounded contexts в MVP:

1. Identity & Tenant Access.
2. Home & Device Management.
3. Telemetry & Observed State.
4. Device Command Execution.
5. Automation.

Web-приложение является отдельным presentation container. Оно не владеет бизнес-данными и не содержит доменную логику: вся авторизация, владение домами, устройствами, телеметрией, командами и сценариями остаются в backend bounded contexts.

Отопление, освещение и ворота в MVP моделируются как device capabilities и command adapters внутри Home & Device Management и Device Command Execution. Наблюдение за домом остается future capability: камера может быть зарегистрирована как устройство, но видеостриминг не входит в MVP.

## Domain Model

### Domains And Bounded Contexts

| Домен | Bounded context | Тип | Ответственность | Владелец данных |
|-------|-----------------|-----|------------------|-----------------|
| Пользовательский доступ и SaaS tenancy | Identity & Tenant Access | Generic/supporting | Регистрация, вход, JWT, tenant id, минимальные роли пользователя и поддержки | IAM-lite |
| Дом и состав умного дома | Home & Device Management | Core | Дома, локации, подключенные устройства, pairing, capabilities, встроенный каталог комплектов и моделей | Device Management |
| Наблюдаемое состояние дома | Telemetry & Observed State | Core | Прием телеметрии, последнее известное состояние, исторические измерения, надежные события для сценариев | Telemetry |
| Исполнение команд устройствами | Device Command Execution | Core | Прием команд, идемпотентность, доставка через адаптеры протоколов, lifecycle команды | Device Command Gateway |
| Пользовательская автоматизация | Automation | Core | Пользовательские сценарии, условия, действия, реакция на события телеметрии | Automation |
| Поддержка клиентов | Customer Support | Supporting | Просмотр tenant context, помощь пользователю, ограниченные действия от имени поддержки | IAM-lite + Web App support area |
| Каталог партнерских комплектов | Device Catalog | Supporting, внутри MVP не отдельный сервис | Комплекты, модели устройств, capabilities, protocol adapter mapping | Device Management в MVP |
| Удаленное наблюдение | Observation | Future supporting/core candidate | Камеры и видеопотоки | Не выделяется в MVP |

### Boundary Rules

- Identity & Tenant Access не хранит дома, устройства, сценарии или телеметрию. Его контракт для остальных контекстов - проверяемый JWT с `tenantId`, `userId` и role claims.
- Home & Device Management является источником правды о том, какие устройства существуют, кому они принадлежат и какие capabilities они поддерживают. Он не хранит потоковую телеметрию и не исполняет сценарии.
- Telemetry & Observed State является источником правды о последнем наблюдаемом состоянии устройства. Он не решает, кому принадлежит устройство, и не отправляет команды.
- Device Command Execution владеет только жизненным циклом команды. Он не является источником правды о фактическом состоянии устройства после команды.
- Automation владеет сценариями и их версиями. Он не хранит inventory устройств и не пишет телеметрию напрямую.
- Web App не обходит backend contexts прямым доступом к базам и не принимает доменных решений на клиенте.

## Container Architecture

### MVP Containers

| Container | Тип | Назначение |
|-----------|-----|------------|
| Web App | Browser SPA или server-rendered web UI | Пользовательский self-service: регистрация, вход, дома, устройства, телеметрия, команды, сценарии; отдельная зона поддержки |
| Edge Router / API Gateway Lite | Reverse proxy или простой gateway | TLS termination, CORS, routing `/auth`, `/devices`, `/telemetry`, `/commands`, `/automation`, rate limit на входе |
| IAM-lite service | Backend service | Identity & Tenant Access |
| Device Management service | Backend service | Home & Device Management и встроенный Device Catalog |
| Telemetry service | Backend service | Telemetry & Observed State |
| Device Command Gateway service | Backend service | Device Command Execution |
| Automation service | Backend service | Automation |
| Message Broker | Infrastructure | Надежные события `TelemetryObserved`, `AutomationCommandRequested`, `CommandStatusChanged` |
| PostgreSQL per service | Database | Отдельное хранилище каждого backend context |
| Legacy smart_home monolith | Legacy backend | Временный источник legacy sensors и адаптер миграции отопления |

## Technology Choices

Технологии выбраны как учебный MVP baseline, а не как production standard. Для реального продукта предпочтительнее унифицировать backend-стек, но в рамках учебной реализации допускается polyglot-подход, чтобы показать независимость сервисов и разные ООП-экосистемы.

### Runtime And Frameworks

| Container / service | Язык и runtime | Фреймворки и библиотеки | Причина выбора |
|---------------------|----------------|--------------------------|----------------|
| Web App | TypeScript, Node.js LTS | React, Vite, React Router, TanStack Query | Быстро собрать self-service UI, типизировать DTO, удобно работать с REST state и формами |
| Edge Router / API Gateway Lite | Nginx | Nginx reverse proxy, basic rate limiting, CORS config | Достаточно для MVP: маршрутизация, единая точка входа, без полноценного API Gateway |
| IAM-lite | Java 21 | Spring Boot, Spring Security, jjwt или jose4j, JDBC/Flyway | Типовой стек для auth/JWT и понятная замена на Keycloak в будущем |
| Device Management | C# / .NET 8 | ASP.NET Core Minimal API или Controllers, EF Core, Npgsql, FluentValidation | Хорошо ложится на CRUD-rich домен домов, устройств, capabilities и каталога |
| Telemetry | Kotlin/JVM | Ktor, Exposed или jOOQ, RabbitMQ client, HikariCP | JVM-стек удобен для потоковой обработки, батчевой записи и явной типизации событий |
| Device Command Gateway | TypeScript, Node.js LTS | NestJS, amqplib или @golevelup/nestjs-rabbitmq, node-postgres | Удобно моделировать adapters, command handlers, idempotency middleware и async integration |
| Automation | Python 3.12 | FastAPI, SQLAlchemy, Pydantic, aio-pika | Быстро описывать правила, условия и обработчики событий в учебном MVP |
| Legacy smart_home monolith | Go 1.22 | Gin, pgx | Существующая реализация; не переписывается в рамках миграции |

### Infrastructure

| Компонент | Выбор | Причина |
|-----------|-------|---------|
| Primary database | PostgreSQL 16, отдельная БД или schema на сервис в MVP | Уже используется проектом, подходит для CRUD, команд, сценариев и стартовой телеметрии |
| Message broker | RabbitMQ | Проще Kafka для учебного MVP, поддерживает durable queues, retry и dead-letter queue для Automation |
| Database migrations | Flyway SQL migrations | Один подход к миграциям для разных языков и фреймворков |
| API documentation | OpenAPI 3.x | Подходит для REST-контрактов Web App и backend services |
| Async documentation | AsyncAPI 3.x или markdown contract на MVP | Нужен для `TelemetryObserved`, `AutomationCommandRequested`, `CommandStatusChanged` |
| Local deployment | Docker Compose | Достаточно для учебной проверки нескольких сервисов и инфраструктуры |
| Observability MVP | Structured logs + health endpoints | Метрики и tracing можно добавить позже; в MVP важнее видимые ошибки интеграции |

### Technology Boundaries

- Polyglot используется только для учебного MVP. В реальном продукте команда из пяти разработчиков должна рассмотреть унификацию backend-стека до одного-двух языков.
- Каждый сервис публикует REST API через OpenAPI и не раскрывает внутренние ORM-модели наружу.
- Общие DTO не выносятся в shared library между разными языками; контракты фиксируются через OpenAPI/AsyncAPI.
- RabbitMQ используется только для событий между backend contexts, а не как замена всем синхронным API.
- PostgreSQL остается стартовым хранилищем для Telemetry; переход на time-series storage допустим только после измеримой проблемы с объемом или скоростью записи.
- Keycloak не вводится в MVP, но IAM-lite должен проектироваться так, чтобы JWT claims и tenant model можно было перенести во внешний IAM.

### Web App Scope

Web App покрывает следующие пользовательские сценарии MVP:

- регистрация и вход пользователя;
- создание дома и локаций;
- просмотр каталога поддерживаемых комплектов и моделей;
- добавление и pairing устройства;
- просмотр списка устройств и последнего состояния;
- отправка команды устройству: включить свет, изменить отопление, открыть/закрыть ворота;
- создание простого сценария автоматизации;
- просмотр статуса последней команды;
- вход поддержки и просмотр tenant context для помощи пользователю.

Web App хранит только session/UI state: JWT в безопасном клиентском хранилище с учетом выбранной реализации, фильтры, состояние форм, optimistic UI state. Бизнес-состояние должно приходить из backend API.

## MVP Service Boundaries

| Сервис | Bounded context | Ответственность в MVP | Данные во владении |
|--------|-----------------|------------------------|--------------------|
| IAM-lite | Identity & Tenant Access | Email-регистрация, вход, JWT, tenant id, минимальные роли | tenants, users, support account, roles |
| Device Management | Home & Device Management + встроенный Device Catalog | Дома, локации, устройства, модели, комплекты, capabilities, pairing status | homes, locations, devices, device models, kits, capabilities, pairing metadata |
| Telemetry | Telemetry & Observed State | Прием телеметрии, latest state, история измерений, надежные события для сценариев | telemetry events, latest device state, telemetry batches |
| Device Command Gateway | Device Command Execution | Прием команд, идемпотентность, доставка через protocol adapters, lifecycle команды | commands, delivery attempts, command status, adapter mapping |
| Automation | Automation | Правила пользователя, условия, действия, подписки на события | automation rules, rule versions, trigger subscriptions |

## Split Later

Эти границы не выделяются в отдельные сервисы в MVP:

- **Device Catalog**: остается модулем Device Management, пока каталог не получает отдельный жизненный цикл со стороны продаж, маркетинга или партнеров.
- **Heating, Lighting, Gate Access**: остаются capabilities и adapters, пока не появится самостоятельная бизнес-логика.
- **Customer Support**: остается ролью и зоной Web App, пока не появятся полноценные процессы поддержки, аудит действий и SLA.
- **Observation**: остается future capability, потому что видеостриминг резко увеличивает инфраструктурную сложность.
- **BFF for Web App**: не вводится в MVP. Если UI начнет собирать слишком много данных из разных сервисов или появятся разные клиенты, можно выделить BFF/API composition layer.

## Interaction Model

- Web App обращается к backend через Edge Router / API Gateway Lite.
- Синхронные REST-запросы используются для регистрации, входа, настройки дома, добавления устройств, создания сценариев, отправки команд и чтения состояния.
- Телеметрия от устройств принимается через ingest endpoint или broker-facing adapter и обрабатывается асинхронно.
- Историческая телеметрия может писаться батчами с учебным риском частичной потери истории.
- События, которые запускают Automation, должны проходить через durable topic/queue с retry и dead-letter queue: потеря trigger event означает неверное поведение сценария.
- Automation публикует `AutomationCommandRequested`, а Device Command Gateway превращает это событие в команду с `commandId`.
- Web App показывает command lifecycle из Device Command Gateway и latest observed state из Telemetry как разные сущности.

## State Ownership

| Тип состояния | Владелец | Видно в Web App как |
|---------------|----------|--------------------|
| Auth/session state | IAM-lite + Web App session | пользователь вошел, роль, tenant |
| Inventory state | Device Management | дом, локация, устройство, pairing status |
| Command lifecycle | Device Command Gateway | команда принята, доставляется, failed, expired |
| Observed device state | Telemetry | последняя температура, свет включен, ворота закрыты |
| Automation state | Automation | сценарий включен, версия правила, последнее срабатывание |

Web App не должен подменять latest observed state результатом `POST /commands`. Успешный прием команды означает только то, что платформа приняла команду к исполнению.

## Minimal Device Security

MVP не проектирует production-grade IoT security, но минимальная граница обязательна:

- IAM-lite выдает JWT пользователю; backend сервисы проверяют `tenantId` и role claims.
- Device Management выдает одноразовый `pairingToken` при регистрации устройства.
- После pairing устройство получает или регистрирует `deviceSecret`.
- Входящая телеметрия содержит `deviceId` и проверяемый token/signature.
- Device Command Gateway отправляет команды только устройствам, принадлежащим tenant из JWT или tenant context события Automation.
- Support role не может выполнять команды без явного tenant context.
- Секреты устройств не возвращаются в Web App и не пишутся в логи.

## Data Ownership

Каждый backend service владеет собственной БД. Межсервисные связи выполняются через стабильные идентификаторы (`tenantId`, `homeId`, `deviceId`, `commandId`, `ruleId`), а не через foreign key между базами.

Web App не имеет собственной бизнес-БД. Если потребуется серверная сессия или audit UI actions, это должно быть отдельным решением и не должно становиться скрытым источником доменных данных.

Для MVP используется PostgreSQL на сервис. Telemetry может начать с PostgreSQL, батчевой записи и партиционирования; time-series хранилище не вводится без измеримой проблемы.

## API And Events

Минимальный набор REST-контрактов для Web App:

- `POST /auth/register`, `POST /auth/login`, `GET /auth/me`.
- `POST /homes`, `GET /homes`, `POST /homes/{homeId}/locations`.
- `GET /kits`, `GET /device-models`.
- `POST /devices`, `GET /devices`, `PATCH /devices/{deviceId}/pairing`.
- `GET /devices/{deviceId}/state/latest`.
- `POST /commands`, `GET /commands/{commandId}`.
- `POST /automation/rules`, `GET /automation/rules`, `PATCH /automation/rules/{ruleId}`.

Минимальный набор событий:

- `TelemetryIngested`: сырое или нормализованное событие телеметрии.
- `TelemetryObserved`: надежное событие для сценариев после валидации устройства и tenant.
- `AutomationCommandRequested`: команда, которую Automation просит выполнить.
- `CommandStatusChanged`: изменение lifecycle команды.

## Migration Plan

Первичная миграция допускает короткий даунтайм, потому что текущая система небольшая: 100 веб-клиентов и 100 модулей отопления.

Порядок миграции:

1. Развернуть IAM-lite, Device Management, Telemetry и Web App в режиме, где новые пользователи уже работают через новую модель.
2. Создать `default tenant` для legacy-данных, если в старой системе нет владельцев.
3. Создать `default home` или применить заранее подготовленный mapping-файл домов.
4. Преобразовать уникальные значения `sensors.location` в locations/rooms внутри `default home`.
5. Для каждой строки `sensors` создать device:
   - `legacySensorId = sensors.id`;
   - `deviceModel = legacy-temperature-sensor`;
   - `capability = temperature`;
   - `location = mapped sensors.location`;
   - `pairingStatus = legacy_paired`;
   - `tenantId = default tenant`.
6. Начальное `latest device state` в Telemetry заполнить из `sensors.value`, `sensors.status`, `sensors.last_updated`.
7. Оставить монолит read-only или adapter-only, чтобы не было двух владельцев одних и тех же данных.
8. Перевести Web App на чтение устройств из Device Management и состояния из Telemetry.
9. После проверки чтения перевести новые температурные показания на Telemetry ingest.
10. После проверки командного контура перевести команды отопления через Device Command Gateway.

Если миграция неуспешна, старая система поднимается со старой БД. Миграционный скрипт должен быть идемпотентным по `legacySensorId`.

## Alternatives Considered

### Alternative 1: Web App напрямую вызывает каждый backend service без Edge Router

- **Pros**: меньше инфраструктуры.
- **Cons**: сложнее CORS, auth propagation, rate limiting и смена внутренних адресов сервисов.
- **Why not**: даже простой Edge Router/API Gateway Lite дает стабильную точку входа для Web App без полноценного enterprise gateway.

### Alternative 2: Сразу ввести BFF для Web App

- **Pros**: удобная композиция данных для UI, меньше round-trips.
- **Cons**: дополнительный сервис и риск перетащить доменную логику в presentation слой.
- **Why not**: для MVP достаточно Edge Router и прямых REST-контрактов. BFF можно выделить позже, если UI станет перегружен композиционными запросами.

### Alternative 3: Сервисы без явной доменной модели

- **Pros**: быстрее перечислить технические компоненты.
- **Cons**: непонятно, почему сервисы выделены именно так и кто владеет данными.
- **Why not**: учебная цель требует показать домены, bounded contexts и ответственность, а не только список микросервисов.

### Alternative 4: Отдельные сервисы Heating, Lighting и Gate Access уже в MVP

- **Pros**: явно отражает функции из задания.
- **Cons**: создает пустые сервисы вокруг типов устройств и дублирует общие механизмы команд, телеметрии и pairing.
- **Why not**: в MVP эти функции лучше выразить через capabilities; отдельные сервисы появятся при самостоятельной бизнес-логике.

### Alternative 5: Один backend-стек для всех сервисов

- **Pros**: проще поддержка, найм, тестирование, CI/CD и переиспользование практик.
- **Cons**: хуже соответствует учебному требованию показать микросервисы на разных ООП-языках.
- **Why not**: для этого учебного проекта выбран polyglot baseline. Для реального продукта это решение стоило бы пересмотреть в сторону Go или JVM/.NET как единого backend-стека.

## Consequences

### Positive

- Архитектура теперь показывает, как пользователь реально взаимодействует с системой через Web App.
- Сервисные границы выведены из доменов и bounded contexts.
- Web App не становится скрытым владельцем бизнес-логики.
- API и state ownership понятнее для UI: command status и latest observed state разделены.
- MVP остается ограниченным и не превращается в набор пустых сервисов.

### Negative

- Edge Router/API Gateway Lite добавляет еще один runtime-компонент.
- Отсутствие BFF может привести к нескольким REST-запросам на один экран Web App.
- Polyglot-стек повышает нагрузку на команду: разные сборки, библиотеки, стили тестирования и отладки.
- Встроенный каталог внутри Device Management может потребовать выделения в отдельный сервис при развитии партнерских комплектов.
- Capabilities-модель усложняет Device Management по сравнению с отдельными сервисами на каждый тип устройства.

### Risks

- **UI starts owning business rules**: проверять, что Web App не решает доступность команд, ownership устройств или результат выполнения сценариев без backend.
- **Backend contracts become chatty**: если Web App делает слишком много запросов на экран, выделить BFF или read model.
- **Polyglot complexity grows**: если поддержка разных языков начнет тормозить команду, унифицировать новые сервисы на одном backend-стеке.
- **Domain boundaries blur**: не переносить telemetry history в Device Management и не считать command accepted фактическим состоянием устройства.
- **Legacy migration remains ambiguous**: до миграции зафиксировать default mapping или mapping-файл домов/локаций.
- **Device security remains minimal**: token/signature модель годится для учебного MVP, но перед production нужен security review.
