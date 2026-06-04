# ADR-0001

**Findings**

**High: ADR переусложняет MVP и не задает минимальный срез.**  
В [ADR](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:17) сразу вводятся IAM, Device Catalog, Device Management, Telemetry, Automation, Device Command Gateway, Heating, Lighting, Gate Access, Observation. Для учебного проекта и команды из 5 разработчиков это слишком широкий первый шаг. На [строках 118-119](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:118) риск сложности признан, но архитектурно не снят. Нужен явный MVP-срез: например IAM-lite, Device Management, Telemetry, Command Gateway, а Heating/Lighting/Gates как типы capability внутри Device Management до появления отдельной логики.

**High: миграция текущих данных недоопределена.**  
ADR говорит, что `sensors.location` переносится в локацию дома, а `sensor.id` становится legacy reference ([строка 72](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:72)). Но текущая таблица `sensors` не содержит `tenant`, `home`, `owner`, `device serial`, `pairing status` или хотя бы стабильный внешний идентификатор ([init.sql](/Users/daniilmann/Documents/architecture-pro-warmhouse/apps/smart_home/init.sql:8)). Значит миграция не может корректно восстановить SaaS-модель без ручного правила: default tenant, synthetic home, mapping location -> room, legacy device id. Сейчас это скрытое допущение.

**High: потеря телеметрии конфликтует со сценариями автоматизации.**  
ADR принимает риск потери части телеметрии при буферизации ([строка 43](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:43), [строка 125](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:125)), но одновременно Automation зависит от событий телеметрии ([строка 44](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:44)). Если событие потеряно, сценарий может не сработать. Для учебного MVP это можно оставить, но надо разделить: telemetry history может теряться, trigger events для сценариев должны быть durable или хотя бы иметь retry/dead-letter.

**Medium: безопасность устройств вынесена за скобки слишком широко.**  
В контексте ADR фиксирует, что безопасность пайринга вне детальной проработки ([строка 13](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:13)), но дальше проектирует интернет-доступные устройства, команды и телеметрию. Даже для учебного решения нужно минимальное архитектурное правило: устройство имеет `deviceSecret`/pairing token, telemetry содержит `deviceId + signature/token`, команды авторизуются tenant scope. Иначе граница tenant isolation в JWT защищает только пользователя, но не устройство.

**Medium: Device Catalog как отдельный микросервис преждевременен.**  
Каталог комплектов выделен отдельно ([строка 28](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:28)), но в ADR нет отдельного жизненного цикла, команды-владельца или нагрузки, которая требует изоляции. Для MVP это может быть таблица/модуль внутри Device Management. Отдельный сервис оправдан позже, если каталогом управляют продажи/маркетинг, есть версии комплектов, совместимость, публикация моделей партнеров.

**Medium: Command Gateway описан как паттерн, но не как контракт состояния.**  
Есть `POST /commands`, `GET /commands/{commandId}` и статусы ([строки 41, 61](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:41)), но не зафиксировано, кто владеет фактическим состоянием устройства после команды: Gateway, профильный сервис, Device Management или Telemetry. Без этого быстро появится расхождение между “команда отправлена”, “устройство реально переключилось” и “UI показывает состояние”.

**Low: Observation лучше оставить как future capability, а не сервис первого этапа.**  
ADR честно говорит, что видео вне MVP ([строки 36, 77](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0001-target-saas-smart-home-architecture.md:36)), но наличие Observation в списке сервисов создает ощущение обязательной реализации. Лучше записать как future context/extension point, не как сервис MVP.

**Итог**

Решение в целом двигается в правильную сторону: границы не сведены к таблицам, телеметрия отделена от устройств, миграция из монолита хотя бы намечена. Главная проблема ADR сейчас не в идее, а в уровне детализации: он одновременно хочет быть учебным MVP и почти платформенной архитектурой.

Я бы усилил ADR тремя правками по смыслу: явно выделить MVP-срез, дописать правила миграции `sensors -> tenant/home/device`, и разделить “потерянная историческая телеметрия допустима” от “события для сценариев должны доставляться надежнее”.


# ADR-003

**Findings**

**High: Polyglot-стек слишком тяжелый для команды и MVP.**  
В ADR выбраны TypeScript/React, Nginx, Java/Spring, C#/.NET, Kotlin/Ktor, TypeScript/NestJS, Python/FastAPI и Go-монолит одновременно ([ADR-0003:79-86](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:79)). Для команды из пяти разработчиков это почти гарантированная операционная сложность: разные сборки, тестовые фреймворки, ORM, миграции, DI, логирование, Dockerfiles, security updates. ADR признает риск ([строка 277](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:277)), но не снижает его. Лучше: либо явно пометить polyglot как требование учебной реализации, либо сократить backend до 1-2 стеков.

**High: .NET 8 как новый выбор в июне 2026 слабый из-за горизонта поддержки.**  
Device Management выбран на `.NET 8` ([строка 82](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:82)). По официальной политике Microsoft, .NET 8 LTS поддерживается до ноября 2026, то есть для нового целевого решения на дату 2026-06-03 окно поддержки слишком короткое. Microsoft уже указывает .NET 10 LTS как активный релиз с поддержкой до 2028. Источники: [Microsoft .NET releases and support](https://learn.microsoft.com/en-us/dotnet/core/releases-and-support), [official .NET support policy](https://dotnet.microsoft.com/en-us/platform/support/policy). Лучше выбрать `.NET 10 LTS` или не фиксировать версию до реализации.

**High: ADR местами не делает технологический выбор, а оставляет развилки.**  
`jjwt или jose4j`, `Minimal API или Controllers`, `Exposed или jOOQ`, `AsyncAPI или markdown contract` ([строки 81-96](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:81)) - это не ADR-решения, а незакрытые варианты. ADR должен фиксировать выбор и rationale. Иначе дальше невозможно оценивать сложность, тестирование и риски.

**Medium: IAM-lite на Spring Boot/Spring Security выглядит тяжелее заявленного scope.**  
Для упрощенной регистрации по email/JWT из README ([README:93](/Users/daniilmann/Documents/architecture-pro-warmhouse/README.md:93)) Spring Boot + Spring Security ([ADR:81](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:81)) может быть избыточен. Если цель - будущая замена на Keycloak, можно либо сразу оставить Keycloak как future и сделать IAM-lite в одном из уже выбранных backend-стеков, либо честно объяснить, почему сложность Spring Security полезна в MVP.

**Medium: RabbitMQ подходит для команд и automation, но слаб как универсальный ответ на телеметрию.**  
ADR выбирает RabbitMQ как брокер для reliable events ([строка 93](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:93)). Для `TelemetryObserved` и команд это нормально. Но если телеметрия реально становится большим потоком, RabbitMQ не дает той же модели replay/retention, что event log. Решение приемлемо для MVP, но ADR должен явно разделить: RabbitMQ для команд/триггеров, PostgreSQL batch для истории, Kafka/Redpanda только как future при измеримой нагрузке.

**Medium: Web App security choice слишком расплывчат.**  
ADR говорит про JWT в “безопасном клиентском хранилище” ([строка 128](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:128)), но это не технологическое решение. Для web-приложения нужно выбрать: httpOnly secure cookie session или access token in memory + refresh cookie. LocalStorage для JWT лучше явно запретить, иначе SaaS/self-service контур получает XSS-риск.

**Low: Observability MVP недостаточен для выбранной распределенной архитектуры.**  
`Structured logs + health endpoints` ([строка 98](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:98)) мало для пяти сервисов и брокера. Даже в MVP стоит добавить correlation/request id и propagation `commandId`, `deviceId`, `tenantId` в логах. Метрики и tracing можно отложить, но correlation ids нужны сразу.

**Low: Node.js LTS не зафиксирован версией.**  
ADR пишет `Node.js LTS` ([строки 79, 84](/Users/daniilmann/Documents/architecture-pro-warmhouse/docs/architecture/agents/0003-target-saas-smart-home-architecture-domains-and-web.md:79)), но LTS - движущаяся цель. По официальному расписанию Node.js 24 LTS поддерживается до 2028-04-30. Источник: [Node.js Release schedule](https://github.com/nodejs/Release). Лучше указать `Node.js 24 LTS` для воспроизводимости.

**Рекомендация**

Для ADR-0003 я бы изменил технологический раздел так:

- оставить polyglot только если это требование учебного задания;
- заменить `.NET 8` на `.NET 10 LTS` или убрать конкретную версию;
- выбрать конкретные библиотеки вместо “или”;
- явно ограничить RabbitMQ областью команд и automation events;
- зафиксировать web auth storage: `httpOnly Secure SameSite cookie` или `access token in memory + refresh cookie`;
- добавить `correlationId`/`commandId`/`tenantId` в observability baseline.