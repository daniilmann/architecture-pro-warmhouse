Заметки к Спринту 1

# Общее описание в свободной форме

Описание формируется по мере сбора инфомрации о существующем решении и может быть неточным. Описание написано в свободной форме с допущениями, которые понятны и необходимы только мне для выполнения задач.

## Бизнес контекст
- Цель продукта: Организация удаленного управления отоплением в доме
- Планы: Создание экосистемы умных поселков на территории нескольких регионов
    - Расширение функционала от управления отоплением до умного дома
        - Добавляются умные устройства
    - Переход от изолированного процесса к связанным процессам (экосистема)
    - Увеличение количества пользователей
    - Появление требований к гео распределению
- Ограничения: Для подключения требуются специальные датчики и реле, которые есть только в половине домов, которые хотят подключиться
    - Необходима поставка и подключения новых датчиков и реле для большого числа пользователей
- Количество пользователей: У приложения 100 веб-клиентов, к системе подключены 100 модулей управления отоплением
    - Не больше 100 клиентов
    - 100 модулей управления

## AS-IS функциональность и роли
- Роль: пользователь
    - Функции
        - Управлять отоплением. В описании эта функциональность заявлена, но фактически в коде ее реализации нет.
        - Проверять температуру
    - Ограничения
        - Не может подключать оборудование
- Роль: Специалист по подключению
    - Функции
        - Установка и подключение оборудования

## Инфраструктура
- Модули управления отоплением
    - Управляются сервером
- Датчики
    - Являются переферийными устройствами для системы
    - Пассивные, только отвечают на запрос
- Монолит на Go
    - Только синхронная работа
    - Опрашивает датчики для сбора температуры
- БД PostgreSQL


# TO-BE

## Функуиональность
- Пользователь
    - Регистрация и авторизация в системе
    - Добавлять, изменять и удалять устройства в экосистеме
    - Создавать, изменять и удалять сценарии 
    - Управлять отоплением - изменять температуру на устройствах отопления
    - Включать и выключать свет - изменять состояние осветительных приборов
    - Запирать и отпирать ворота - изменять состояние ворот
    - Получать стрим с камеры в доме - удаленно наблюдать за домом
    - Получать телеметрию - данные с датчиков и устройств
- Поддержка
    - Получить информацию о пользователей
    - Получать информацию об устройствах пользователя
- Система
    - Получить статус подключенного устройства
    - Изменить состояние подключенного устройства

## Требования и ограничения
|Требования и ограничения|Влияние|Решение|
|---|---|---|
|Модули управления приборами должны быть максимально готовы к подключению.|В условиях не сказано, производит ли компания модули. Также не уточняется что значит максимально готовы к подключению.|Допускаем, что модули производятся сторонней компанией. Готовность принимаем, что пользователь может передать информацию об устройстве в систему, по которой система сможет подключиться к устройству. Настройку самого устройства оставляем за скоупом системы.|
|Экосистема доступна пользователю в режиме самообслуживания по модели SaaS.|В условиях ничего не сказано о данных, предоставляемых пользователем, и о соответствующих законах. В текущей реализации нет управления пользователями.|Регистрация происходит по почте. Пароль генерируется и приходит на почту. Установить свой пароль нельзя. Допущение принято для упрощения выполнения задачи.|
|Команда обслуживания будет осуществлять поддержку пользователей.|Ничего не сказано о том, что входит в поддержку и будет ли поддержка как-то идентифицировать пользователей и набор доступных им услуг.|Допускаем, что пользователи поддержки только 1 и его креды захардкожены.|
    

## Домены
- Управление умным домом
    - Управление пользователями и доступом
    - Управление устройствами и сценариями
    - Работа с телеметрией


# C4 Context Diagram

## Роли
- Пользователь (External Person) - Пользователь системы управления отоплением в доме
- Монтажник (Person) - Специалист по подключению и настройке оборудования

## Системы
- Тёплый дом (System)
    - Описание: Система управления отоплением в доме
    - Комментарий: Центральная система проекта и следовательно диаграммы. Модули управления отоплением дома являются внешними для монолитного приложения, но являются частью системы Тёплый дом

## Связи
- Пользователь управляет температурой в доме через Тёплый дом
- Монтажник подключает модули управления отоплением и датчики к Тёплому дому

# Группы
- Управление отоплением
    - Тип: Domain
    - Состав группы:
        - Тёплый дом
- Тёплый дом
    - Тип: Enterprise
    - Состав группы:
        - Домен Управление отоплением
        - Монтажник


# C4 Container Diagram

## Роли
- Пользователь (External Person) - Пользователь системы управления отоплением в доме
- Поддержка (Person) - Специалист поддержки пользователей
- Модуль (Device) - Модуль умного дома

## Системы
- Умный дом (System)
    - Описание: Система управления умным домом
    - Комментарий: Ранее система Тёплый дом

# Контейнеры
- UI
    - Container: JavaScript and Vue
    - System: Умный дом
    - Описание: Фронтенд приложение
- Identity and Acсess Management
    - Container: Go and Gin
    - System: Умный дом
    - Описание: Управление пользователями и доступом
- Device Management
    - Container: Go and Gin
    - System: Умный дом
    - Описание: Управление устройствами и сценариями
- Telemetry
    - Container: Go and Gin
    - System: Умный дом
    - Описание: Обработка телеметрии и стриминг с камер
- Message Broker
    - Container: NATS
    - System: Умный дом
    - Описание: Брокерс сообщений
- Database
    - Container: PostgreSQL
    - System: Умный дом
    - Описание: СУБД, 1 микросервис 1 БД


## Связи
- Пользователь использует UI для работы с Умным домом
- Поддержка использует UI для просмотра данных о Пользователе
- UI регистрируется и авторизуется по API(JSON/HTTP) в Identity and Acсess Management
- UI управляет устройствами и сценариями по API(JSON/HTTP) в Device Management
- Модуль отправляет данные телеметрии по API(JSON/HTTP) в Telemetry
- Device Management валидирует JWT по API(JSON/HTTP) в Identity and Acсess Management
- Device Management отправляет событие для Telemetry в Message Broker
- Telemetry отправляет событие для Device Management в Message Broker
- Telemetry обновляет данные по триггерам для сценариев по API(JSON/HTTP) из Device Management
- Device Management хранит и использует данные в Database
- Telemetry хранит и использует данные в Database
- Identity and Acсess Management хранит и использует данные в Database



# Группы
- Управление умным домом
    - Тип: Domain
    - Состав группы:
        - UI
        - Модуль
        - Поддержка
        - Управление пользователями и доступом
        - Управление устройствами и сценариями
        - Работа с телеметрией
        - Message Broker
        - Database
- Управление пользователями и доступом
    - Тип: Subdomain
    - Состав:
        - Identity and Acсess Management
- Управление устройствами и сценариями
    - Тип: Subdomain
    - Состав:
        - Device Management
- Работа с телеметрией
    - Тип: Subdomain
    - Состав:
        - Telemetry
- Умный дом
    - Тип: Enterprise
    - Состав группы:
        - Управление умным домом
        - Поддержка


# C4 Component Diagram

## Identity and Access Management

C4_Component_IAM.puml

### Комоментны
- API
    - Component: Gin
- JWT Service
    - Component: Go
- User Service
    - Component: Go
- User Repository
    - Component: pgx
- Logger
    - Component: log/slog

### Связи
- UI отправляет запросы на авторизацию и регистрацию по API(JSON/HTTP) к API
- Device Management отправляет запросы на валидацию JWT по API(JSON/HTTP) к API
- API создает и валидирует JWT в JWT Service
- API работает с пользователем в User Service
- JWT Service работает с данными пользователя через User Repository
- User Service работает с данными пользователя через User Repository
- User Repository читает и записывает данные пользователя в Database
- Logger сохраняет логи в stdout

## Device Management

C4_Component_Devices.puml

### Комопненты
- API
    - Component: Gin
- Auth Service
    - Component: Go
- Device Service
    - Component: Go
- Scenario Service
    - Component: Go
- Device Repository
    - Component: pgx
- Scenario Repository
    - Component: pgx
- Logger
    - Component: log/slog

### Связи
- UI отправляет запросы на отображение устройств и сценариев по API(JSON/HTTP) к API
- API валидирует JWT в Auth Service
- Auth Service отправляет запрос по API(JSON/HTTP) к Identity and Access Management
- API работает с устройствами в Device Service
- API работает со сценариями в Scenario Service
- Device Service работает с данными устройств через Device Repository
- Scenario Service работает с данными сценариев через Scenario Repository
- Device Repository читает и записывает данные устройств в Database
- Scenario Repository читает и записывает данные сценариев в Database
- Logger сохраняет логи в stdout

## Telemetry

C4_Component_Telemetry.puml

### Комопненты
- API
    - Component: Gin
- Message Handler
    - Component: nats.go
- Messages Service
    - Component: nats.go
- Telemetry Service
    - Component: Go
- Telemetry Cache
    - Component: Go
- Telemetry Repository
    - Component: pgx
- Logger
    - Component: log/slog

### Связи
- Модуль отправляет данные телеметрии по API(JSON/HTTP) к API
- API добавляет данные телеметрии через Telemetry Service
- Message Handler получает события от Device Management из Message Broker
- Telemetry Service работает с данными телеметрии в Telemetry Cache
- Telemetry Service отправляет события для Device Management через Message Broker
- Telemetry Service сохраняет данные телеметрии батчами в Telemetry Repository
- Logger сохраняет логи в stdout

## Комментарии

Предложение использовать кеш норм, но реализация плохая. Паттерн использования кеша в данном случае называется write behind. Сервис вызывает репозиторий, который складывает все в буфер. В отдельном потоке запущен воркер, который проверяет буфер и при наступлении условий сохраняет данные в бд.

Вместо Telemetry Cache будет Cache Worker, который будет писать в БД. По-хорошему надо сделать отдльную реализацию репозитория типа BatchTelemetryRepository, но это слишком долго, поэтому и так сойдет.

Последние данные TelemetryRepository будет отдавать из буфера.

А вообще для диаграммы компонентов это не принципиально, так как репозиторий и кэш это слой работы с данными, а использование кеша и прочей логики просто детали реализации, а не ключевые компоненты схемы.

А еще чтение из этого сервиса вообще не нужно, так как он нагружен по записи. В итоге получится что-то типа CQRS на минималках. С допущением, что БД телеметрии одна и на текущий момент это ок.

# Заметки после аудита 1
- Исправить текст про слой db.go
- Исправить описание действий пользователя на AS-IS
- Добавить решение в строку про асинхронность
- Исправить Person на System для датчика
- Убрать enterprise на диаграммах контекста и контейнеров
- Добавить комментарий, что на схеме контейнер БД указана как СУБД
- Убрать обращение Telemetry к Devices, так как это избыточно. Изначально предполагалось сделать легкое сообщение и жирный запрос, чтобы не отправлять в сообщение весь сценарий, но это будто бы и не требовалось. Достаточно идентификаторы сценария и датчика и триггерное значение датчика.
- Добавить Mail Service как внешнюю систему на схемы
- Убрать логгер из диаграмм и оставить только в описании
- Описать зачем нужен кеш и почему в данном случае можно его использовать
- Добавить в IAM сервис мультитенантности с допущением, что объединение с управлением пользователями только на этапе MVP. В дальнейшем развитии надо будет разделять IAM и локации.
- Добавить комментарий, что Devices проверяет токен и роль в IAM и ограничивает доступы к эндпоинтам по ролям
- Добавить описание подписки на события телеметрии для триггера сценария
- Добавить обращение к модулю от Devices на диаграммы
- Перенести стриминг видео из телеметрии в Devices
- Описать логику миграции
- Добавить в JWT идентификатор тенанта, чтобы ограничивать доступ по тенанту

# C4 Code Diagram

TelemetryConfig
- GetEnv()
+ TelemetryController(): ITelemetryController
+ TelemetryService(): ITelemetryService
+ TelemetryRepository(): ITelemetryRepository
+ DevicesService(): IDevicesService

DevicesService implements IDevicesService
- url: String
+ GetTriggers(): Array<Trigger>

TriggerOccured
- triggerId: TriggerId
- occuredAt: Time.Date

TriggerUpdated
- trigger: Trigger

MessageHandler
- triggersWorker: ITriggersWorker
+ NewMessageHandler(triggersWorker: ITriggersWorker)
+ Handle(event: TriggerUpdated)

MessageService
+ Send(TriggerOccured)

TelemetryController implements ITelemetryController
- telemetryService: ITelemetryService
+ NewTelemetryController(telemetryService: ITelemetryService)
+ PostTelemetry(deviceId: DeviceId, value: float32)

TelemetryService implemets ITelemetryService
- telemetryRepository: ITelemetryRepository
- triggersWorker: ITriggersWorker
+ NewTelemetryService(
    telemetryRepository: ITelemetryRepository)
+ Save(deviceId: DeviceId, value: float32): boolean
- CheckTriggers()

DeviceValue
- deviceId: deviceId
- value: float32
- occuredAt: Time.Date

Trigger
- triggerId: TriggerId
- type: String
- value: float32

TriggersWorker implemets ITriggersWorker
- messageService: IMessageService
- triggers: Array<Trigger>
- triggerMutex: Mutex
- telemetryMap: Map<DeviceId, DeviceValue>
- buffer: channel<DeviceValue>
+ NewTriggersWorker(
    messageService: IMessageService,
    triggers: Array<Trigger>)
+ AddValue(deviceId: DeviceId, value: float32, occuredAt: Time.Date)
- Run()
- Send(TriggerOccured)
+ UpdateTrigger(trigger: Trigger)

TelemetryCachedRepository implements ITelemetryRepository
- db: DB
- buffer: channel<DeviceValue>
+ NewTelemetryCachedRepository(db: DB, capacity: int, batch: int)
+ Save(deviceId: DeviceId, value: float32, occuredAt: Time.Date)
- Run()


TelemetryConfig is a factory to call from main.go
TelemetryController.PostTelemetry(...) calls ITelemetryService.Save(...)
ITelemetryService.Save(...) calls ITelemetryRepository.Save(...)
ITelemetryService.Save(...) calls ITriggersWorker.AddValue(...)
ITriggersWorker.Send(...) calls MessageService.Send(...)
MessageHandler.Handle(...) calls ITriggersWorker.UpdateTrigger(...)


# API

## IAM

- POST /auth/sign-in "{"email": "example@email.site"}"
    - 201 успешная регистрация
    - 400 кривое тело запроса
    - 403 такой пользователь уже существует
- POST /auth/login "{"email": "email@email.site", "password": "password"}"
    - statuses
        - 200 в ответе access/refresh токены
        - 400 кривое тело запроса
        - 401 неправильные логин/пароль
    - response body
        - access_token: jwt
        - refresh_token: jwt
- POST /auth/refresh header Authorization: refresh token
    - 200 в ответе access/refresh токены
    - 400 кривое тело запроса
    - 401 невалидный рефреш токен
- POST /auth/logout body: access/refresh tokens
    - 200 токены удалены или уже были протухшие
    - 400 кривое тело запроса
    - 401 невалидный токен

jwt
- id: uuid
- tenantId: uuid
- email: string
- createdAt: datetime
- expiresIn: long

## Devices

- POST /devices deviceRequestBody
    - Authorization Header JWT
    - статусы
        - 201 успешное добавление
        - 400 кривое тело запроса
        - 401 не автооризован
        - 403 нельзя добавтиь
    - responseBody
- PUT /devices/:id deviceRequestBody
    - Authorization Header JWT
    - статусы
        - 200 успешное обновление
        - 400 кривое тело запроса
        - 401 не автооризован
        - 403 нельзя добавтиь
        - 404 девайс не найден
    - responseBody
- PATCH /devices/:id
    - Authorization Header JWT
    - статусы
        - 200 успешное изменение
        - 400 кривое тело запроса
        - 401 не автооризован
        - 403 нельзя добавтиь
        - 404девайс не найде
    - responseBody

deviceRequestBody
- tenantId: uuid
- type: string
- name: string
- status: boolean
- state: string

responseBody
- id: uuid
- tenantId: uuid
- type: string
- name: string
- status: boolean
- state: string

## Telemetry

- POST /telemetry/:deviceId/:value без тела запроса
    - 201 успешно добавлено
    - 400 кривое значение
    - 403 нельзя добавить
    - 404 устройство не найдено



# ER Diagram

## UsersDB for IAM

User
- PK user_id uuid
- name varchar not null
- email varchar not null
- password varchar not null

UserLog
- PK log_id uuid
- FK user_id uuid
- occured_at datetime not null
- action varchar

Tenants
- PK tenant_id uuid
- FK user_id uuid
- tenant_name varchar not null

## DevicesDB for Device Management

Devices
- PK device_id uuid
- FK tenant_id uuid
- name varchar not null
- type varchar not null
- status boolean not null
- state varchar not null

Scenario
- PK scenario_id uuid
- FK device_id uuid
- FK trigger_id uuid
- state varchar not null
- status boolean not null

Trigger
- PK trigger_id uuid
- FK device_id uuid
- type varchar not null
- value numeric not null

ChangeLog
- PK log_id uuid
- entity_id uuid not null
- changed_at datetime not null
- old_data json not null
- new_data json not null
- diff json not null


## TelemetryDB for Telemetry

Telemetry
- PK device_id uuid
- PK occured_at datetime
- value numeric not null