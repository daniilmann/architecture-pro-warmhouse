# ADR-0004: Целевая SaaS-архитектура с устойчивым технологическим baseline

**Дата**: 2026-06-03
**Статус**: accepted
**Supersedes**: ADR-0003
**Deciders**: пользователь, Codex

## Context

Компания "Теплый дом" переходит от Go-монолита с PostgreSQL к SaaS-экосистеме умных поселков. Текущий монолит `apps/smart_home` хранит только `sensors`, предоставляет CRUD по датчикам и синхронно получает температуру из `temperature-api`; пользователей, домов, сценариев, команд управления и web-приложения в коде сейчас нет.

ADR-0003 добавил web-приложение, домены, bounded contexts и первичный выбор технологий. Последующий аудит выявил проблемы технологического baseline: чрезмерный polyglot для команды из пяти разработчиков, короткий горизонт поддержки .NET 8, незакрытые развилки вида "A или B", слишком тяжелый IAM-lite, неясную область RabbitMQ, расплывчатую модель хранения web-токенов и слабую observability-базу.

Эта версия сохраняет доменную модель ADR-0003, но меняет технологическое решение: целевая архитектура получает один основной backend-стек для новых сервисов, конкретные версии и библиотеки, явную модель web-auth и минимальную наблюдаемость для распределенной системы.

## Decision

Принять целевую архитектуру как SaaS-систему с web-приложением, API-слоем и пятью backend bounded contexts в MVP:

1. Identity & Tenant Access.
2. Home & Device Management.
3. Telemetry & Observed State.
4. Device Command Execution.
5. Automation.

Для новых backend-сервисов выбрать единый основной стек: **Go 1.22+, Gin, pgx, golang-migrate**. Это сохраняет совместимость с текущим монолитом, снижает нагрузку на команду из пяти разработчиков и не мешает микросервисной декомпозиции по bounded contexts.

Web-приложение остается отдельным presentation container на **TypeScript + React + Vite**. Edge Router / API Gateway Lite реализуется на **Nginx**. Для надежных событий команд и автоматизации используется **RabbitMQ**, но он не объявляется универсальным хранилищем всего потока телеметрии.

Практическое учебное требование "каждый новый микросервис на своем ООП-языке" допускается как отдельный implementation exercise для задания 6, но не является целевым технологическим baseline для устойчивой архитектуры.

## Domain Model

### Domains And Bounded Contexts

| Домен | Bounded context | Тип | Ответственность | Владелец данных |
|-------|-----------------|-----|------------------|-----------------|
| Пользовательский доступ и SaaS tenancy | Identity & Tenant Access | Generic/supporting | Регистрация, вход, JWT/session, tenant id, минимальные роли пользователя и поддержки | IAM-lite |
| Дом и состав умного дома | Home & Device Management | Core | Дома, локации, подключенные устройства, pairing, capabilities, встроенный каталог комплектов и моделей | Device Management |
| Наблюдаемое состояние дома | Telemetry & Observed State | Core | Прием телеметрии, последнее известное состояние, исторические измерения, надежные события для сценариев | Telemetry |
| Исполнение команд устройствами | Device Command Execution | Core | Прием команд, идемпотентность, доставка через адаптеры протоколов, lifecycle команды | Device Command Gateway |
| Пользовательская автоматизация | Automation | Core | Пользовательские сценарии, условия, действия, реакция на события телеметрии | Automation |
| Поддержка клиентов | Customer Support | Supporting | Просмотр tenant context, помощь пользователю, ограниченные действия от имени поддержки | IAM-lite + Web App support area |
| Каталог партнерских комплектов | Device Catalog | Supporting, внутри MVP не отдельный сервис | Комплекты, модели устройств, capabilities, protocol adapter mapping | Device Management в MVP |
| Удаленное наблюдение | Observation | Future supporting/core candidate | Камеры и видеопотоки | Не выделяется в MVP |

### Boundary Rules

- Identity & Tenant Access не хранит дома, устройства, сценарии или телеметрию. Его контракт для остальных контекстов - проверяемая server-side session или JWT-derived claims с `tenantId`, `userId` и role.
- Home & Device Management является источником правды о том, какие устройства существуют, кому они принадлежат и какие capabilities они поддерживают. Он не хранит потоковую телеметрию и не исполняет сценарии.
- Telemetry & Observed State является источником правды о последнем наблюдаемом состоянии устройства. Он не решает, кому принадлежит устройство, и не отправляет команды.
- Device Command Execution владеет только жизненным циклом команды. Он не является источником правды о фактическом состоянии устройства после команды.
- Automation владеет сценариями и их версиями. Он не хранит inventory устройств и не пишет телеметрию напрямую.
- Web App не обходит backend contexts прямым доступом к базам и не принимает доменных решений на клиенте.

## Container Architecture

### MVP Containers

| Container | Тип | Назначение |
|-----------|-----|------------|
| Web App | Browser SPA | Пользовательский self-service: регистрация, вход, дома, устройства, телеметрия, команды, сценарии; отдельная зона поддержки |
| Edge Router / API Gateway Lite | Nginx reverse proxy | TLS termination, CORS, routing `/auth`, `/devices`, `/telemetry`, `/commands`, `/automation`, basic rate limit |
| IAM-lite service | Go backend service | Identity & Tenant Access |
| Device Management service | Go backend service | Home & Device Management и встроенный Device Catalog |
| Telemetry service | Go backend service | Telemetry & Observed State |
| Device Command Gateway service | Go backend service | Device Command Execution |
| Automation service | Go backend service | Automation |
| RabbitMQ | Message broker | Надежные trigger/command events: `TelemetryObserved`, `AutomationCommandRequested`, `CommandStatusChanged` |
| PostgreSQL per service | Database | Отдельное хранилище каждого backend context |
| Legacy smart_home monolith | Legacy Go backend | Временный источник legacy sensors и адаптер миграции отопления |

## Technology Choices

### Runtime And Frameworks

| Container / service | Язык и runtime | Фреймворки и библиотеки | Причина выбора |
|---------------------|----------------|--------------------------|----------------|
| Web App | TypeScript, Node.js 24 LTS | React, Vite, React Router, TanStack Query | Типизированный UI, быстрый MVP, удобная работа с REST state |
| Edge Router / API Gateway Lite | Nginx stable | Nginx reverse proxy, CORS, basic rate limiting | Единая точка входа без полноценного enterprise API Gateway |
| IAM-lite | Go 1.22+ | Gin, pgx, golang-jwt/jwt, bcrypt, golang-migrate | Достаточно для email-login, session/JWT issuing и tenant claims; проще Spring Security для MVP |
| Device Management | Go 1.22+ | Gin, pgx, go-playground/validator, golang-migrate | Совместимо с текущим монолитом, хорошо для CRUD-rich bounded context |
| Telemetry | Go 1.22+ | Gin, pgx, RabbitMQ Go client, worker pool, golang-migrate | Простая batch-запись, ingest endpoint и публикация надежных trigger events |
| Device Command Gateway | Go 1.22+ | Gin, pgx, RabbitMQ Go client, idempotency middleware, golang-migrate | Единый command lifecycle, delivery attempts и adapters без дополнительного runtime |
| Automation | Go 1.22+ | Gin, pgx, RabbitMQ Go client, expr-lang/expr, golang-migrate | Правила автоматизации можно выразить через ограниченный expression engine без Python-runtime |
| Legacy smart_home monolith | Go 1.22 | Gin, pgx | Существующая реализация; не переписывается в рамках миграции |

### Infrastructure

| Компонент | Выбор | Причина |
|-----------|-------|---------|
| Primary database | PostgreSQL 16, отдельная БД на сервис | Уже используется проектом, подходит для CRUD, команд, сценариев и стартовой телеметрии |
| Message broker | RabbitMQ 4.x | Подходит для durable queues, retry и dead-letter queue в command/automation контуре |
| Historical telemetry storage | PostgreSQL 16 with batching and partitioning | Приемлемо для учебного MVP; переход на time-series/event-log storage только после измеримой проблемы |
| Database migrations | golang-migrate | Один инструмент для Go-сервисов и SQL-миграций |
| API documentation | OpenAPI 3.x | Контракт REST API для Web App и backend services |
| Async documentation | AsyncAPI 3.x | Контракт событий `TelemetryObserved`, `AutomationCommandRequested`, `CommandStatusChanged` |
| Local deployment | Docker Compose | Достаточно для учебной проверки нескольких сервисов и инфраструктуры |
| Observability MVP | Structured logs, health endpoints, correlation id propagation | Минимум для распределенного MVP: связывать запросы, команды и события |

### Technology Boundaries

- Единый Go backend baseline является целевым решением для устойчивой архитектуры. Polyglot-реализация допускается только как учебное упражнение, если это явно требуется практической частью.
- Версии фиксируются в ADR как baseline: Node.js 24 LTS, Go 1.22+, PostgreSQL 16, RabbitMQ 4.x. Перед реализацией версии проверяются по актуальным release notes.
- Каждый сервис публикует REST API через OpenAPI и не раскрывает внутренние SQL/ORM-модели наружу.
- Общие DTO не выносятся в shared library; контракты фиксируются через OpenAPI/AsyncAPI и генерируются при необходимости.
- RabbitMQ используется для надежных trigger/command events, а не как универсальный event log для всей телеметрии.
- Историческая телеметрия может быть best-effort в учебном MVP; события `TelemetryObserved`, которые запускают Automation, должны идти через durable queue с retry и dead-letter queue.
- PostgreSQL остается стартовым хранилищем для Telemetry; Kafka/Redpanda или time-series storage рассматриваются только при измеримой проблеме с throughput, retention или replay.
- Keycloak не вводится в MVP, но IAM-lite должен сохранять переносимую модель `tenantId`, `userId`, role claims.

## Web Auth And Session Model

Web App не хранит JWT в `localStorage`.

MVP использует один из двух допустимых вариантов, выбранный как baseline:

- server-issued `HttpOnly`, `Secure`, `SameSite=Lax` session cookie для browser session;
- короткоживущий access token только in-memory плюс refresh cookie `HttpOnly`, если потребуется Bearer-token модель.

Для ADR принимается первый вариант: `HttpOnly Secure SameSite=Lax` cookie. Backend получает tenant/user context из session, а внутренним сервисам передает проверенные claims через gateway/service-to-service middleware. Это снижает XSS-риск для web-приложения и соответствует self-service SaaS UI.

## Observability Baseline

Даже в MVP каждый сервис должен:

- иметь `/health` endpoint;
- писать structured logs в JSON или единообразном key-value формате;
- принимать и пробрасывать `X-Correlation-Id`;
- добавлять в логи `tenantId`, `deviceId`, `commandId`, `ruleId`, если они есть в контексте;
- публиковать `CommandStatusChanged` с тем же `commandId`, что был создан при `POST /commands`;
- не писать secrets, tokens, passwords и `deviceSecret` в логи.

Метрики и distributed tracing можно добавить позже, но correlation id обязателен с первого MVP, иначе отладка Web App -> Gateway -> service -> broker -> service станет непрозрачной.

## Web App Scope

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

Web App хранит только session/UI state: фильтры, состояние форм, optimistic UI state. Бизнес-состояние должно приходить из backend API.

## MVP Service Boundaries

| Сервис | Bounded context | Ответственность в MVP | Данные во владении |
|--------|-----------------|------------------------|--------------------|
| IAM-lite | Identity & Tenant Access | Email-регистрация, вход, session cookie, tenant id, минимальные роли | tenants, users, support account, roles, sessions |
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

- IAM-lite выдает server-side session для пользователя; backend сервисы получают проверенный `tenantId` и role claims.
- Device Management выдает одноразовый `pairingToken` при регистрации устройства.
- После pairing устройство получает или регистрирует `deviceSecret`.
- Входящая телеметрия содержит `deviceId` и проверяемый token/signature.
- Device Command Gateway отправляет команды только устройствам, принадлежащим tenant из session context или tenant context события Automation.
- Support role не может выполнять команды без явного tenant context.
- Секреты устройств не возвращаются в Web App и не пишутся в логи.

## Data Ownership

Каждый backend service владеет собственной БД. Межсервисные связи выполняются через стабильные идентификаторы (`tenantId`, `homeId`, `deviceId`, `commandId`, `ruleId`), а не через foreign key между базами.

Web App не имеет собственной бизнес-БД. Если потребуется серверная сессия или audit UI actions, это должно быть отдельным решением и не должно становиться скрытым источником доменных данных.

Для MVP используется PostgreSQL на сервис. Telemetry может начать с PostgreSQL, батчевой записи и партиционирования; time-series хранилище не вводится без измеримой проблемы.

## API And Events

Минимальный набор REST-контрактов для Web App:

- `POST /auth/register`, `POST /auth/login`, `POST /auth/logout`, `GET /auth/me`.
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

### Alternative 3: Polyglot baseline из ADR-0003

- **Pros**: показывает независимость микросервисов и разные ООП-экосистемы.
- **Cons**: слишком дорого для команды из пяти разработчиков: разные сборки, DI/ORM, миграции, тесты, security updates и runtime-операции.
- **Why not**: polyglot допустим как учебная реализация отдельных сервисов, но не как целевой baseline устойчивой архитектуры.

### Alternative 4: .NET 10 LTS как единый backend-стек

- **Pros**: актуальный LTS-горизонт до 2028, сильная типизация, хороший web/API stack.
- **Cons**: текущий монолит уже на Go; миграционная команда должна поддерживать Go legacy и .NET new stack одновременно.
- **Why not**: для этого проекта дешевле развивать новые сервисы на Go и использовать существующую экспертизу/кодовую базу.

### Alternative 5: Spring Boot для IAM-lite

- **Pros**: зрелая экосистема безопасности, удобный путь к enterprise IAM patterns.
- **Cons**: тяжелее минимального email-login/session scope; добавляет JVM-runtime только ради одного сервиса.
- **Why not**: Keycloak остается future replacement, а IAM-lite в MVP проще реализовать в едином Go baseline.

### Alternative 6: Kafka/Redpanda вместо RabbitMQ

- **Pros**: лучше для event log, replay и больших потоков телеметрии.
- **Cons**: тяжелее для учебного MVP и избыточно для command/automation events.
- **Why not**: RabbitMQ выбран для надежных очередей команд и trigger events. Kafka/Redpanda рассматриваются позже, если появятся требования replay/retention для массовой телеметрии.

## Consequences

### Positive

- Архитектура показывает, как пользователь реально взаимодействует с системой через Web App.
- Сервисные границы выведены из доменов и bounded contexts.
- Технологический baseline стал воспроизводимым: без "или" в критичных библиотеках и без короткого .NET 8 support window.
- Единый Go backend снижает операционную нагрузку на команду и использует текущий стек монолита.
- Web App не хранит JWT в localStorage, что снижает XSS-риск.
- RabbitMQ ограничен областью, где он действительно полезен: надежные trigger/command events.
- Observability baseline содержит correlation id, command id и tenant/device context для отладки распределенного MVP.

### Negative

- Единый Go baseline хуже демонстрирует polyglot-микросервисы, если учебный проверяющий ожидает разные языки в реализации задания 6.
- Edge Router/API Gateway Lite добавляет еще один runtime-компонент.
- Отсутствие BFF может привести к нескольким REST-запросам на один экран Web App.
- Встроенный каталог внутри Device Management может потребовать выделения в отдельный сервис при развитии партнерских комплектов.
- Capabilities-модель усложняет Device Management по сравнению с отдельными сервисами на каждый тип устройства.

### Risks

- **Assignment requires polyglot implementation**: для практического задания можно реализовать демонстрационные сервисы на разных ООП-языках, но ADR фиксирует, что это учебный компромисс, а не целевой production baseline.
- **Backend contracts become chatty**: если Web App делает слишком много запросов на экран, выделить BFF или read model.
- **RabbitMQ is stretched into telemetry log**: не использовать RabbitMQ как бесконечный event log; для replay/retention рассмотреть Kafka/Redpanda позже.
- **Domain boundaries blur**: не переносить telemetry history в Device Management и не считать command accepted фактическим состоянием устройства.
- **Legacy migration remains ambiguous**: до миграции зафиксировать default mapping или mapping-файл домов/локаций.
- **Device security remains minimal**: token/signature модель годится для учебного MVP, но перед production нужен security review.
