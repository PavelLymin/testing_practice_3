# Subscription Service

Учебный REST API для учёта пользовательских подписок и расчёта **предполагаемых** расходов. Сервис не проводит платежи и не получает банковские транзакции.

## Возможности

- регистрация и авторизация по email/паролю;
- JWT Bearer-аутентификация (HS256);
- CRUD собственных подписок;
- отмена подписки с указанной или текущей датой;
- месячная и годовая периодичность;
- расчёт предполагаемых списаний за включительный период `[from, to]`;
- хранение денежных сумм в целых минимальных единицах валюты;
- SQLite и слоистая структура `HTTP → Service → Repository`;
- PBKDF2-HMAC-SHA256 с индивидуальной случайной солью для хранения паролей (310 000 итераций);
- реализация не требует внешних Go-модулей.

## Запуск

Требуется Go 1.23+ и CGO с установленной библиотекой SQLite 3.

1. Задайте переменные окружения:

```bash
export DATABASE_PATH='./subscriptions.db'
export JWT_SECRET='replace-this-with-a-random-secret-at-least-32-bytes-long'
export HTTP_ADDR=':8080' # необязательно, значение по умолчанию :8080
export JWT_TTL='24h'     # необязательно, значение по умолчанию 24h
export CURRENCY='RUB'   # необязательно, значение по умолчанию RUB
```

2. Запустите сервис:

```bash
go run ./cmd/api
```

Файл SQLite и схема БД создаются автоматически при старте (`migrations/001_init.sql`).

## Структура

```text
cmd/api/                 точка входа
internal/config/         конфигурация из переменных окружения
internal/domain/         модели и ошибки предметной области
internal/repository/     интерфейсы и SQLite-реализация
internal/service/        бизнес-логика и расчёты
internal/security/       PBKDF2-HMAC-SHA256 и JWT
internal/httpapi/        маршруты, handlers, middleware, request/response DTO
  requests.go            DTO входящих HTTP-запросов
  responses.go           DTO исходящих HTTP-ответов и преобразования из domain
migrations/              SQL-схема
```

## API

Все маршруты имеют префикс `/api/v1`.

| Метод | Endpoint | Назначение | Авторизация |
|---|---|---|---|
| POST | `/auth/register` | Регистрация | Нет |
| POST | `/auth/login` | Вход | Нет |
| GET | `/users/me` | Текущий пользователь | Да |
| POST | `/subscriptions` | Создать подписку | Да |
| GET | `/subscriptions?status=active` | Список подписок | Да |
| GET | `/subscriptions/{id}` | Получить подписку | Да |
| PATCH | `/subscriptions/{id}` | Изменить подписку | Да |
| POST | `/subscriptions/{id}/cancel` | Отменить подписку | Да |
| DELETE | `/subscriptions/{id}` | Удалить подписку | Да |
| GET | `/analytics/expenses?from=2026-01-01&to=2026-01-31` | Расходы за период | Да |

### Регистрация

`POST /api/v1/auth/register`

```json
{
  "email": "user@example.com",
  "password": "strong-password"
}
```

Ответ `201 Created`:

```json
{
  "id": 1,
  "email": "user@example.com",
  "created_at": "2026-01-01T12:00:00Z"
}
```

### Вход

`POST /api/v1/auth/login` — те же поля `email` и `password`.

```json
{
  "access_token": "<jwt>",
  "token_type": "Bearer",
  "expires_at": "2026-01-02T12:00:00Z"
}
```

Для защищённых маршрутов передавайте заголовок:

```text
Authorization: Bearer <jwt>
```

### Создание подписки

`POST /api/v1/subscriptions`

```json
{
  "name": "Netflix",
  "amount_minor": 149900,
  "billing_period": "monthly",
  "first_payment_date": "2026-01-31",
  "payment_source": "Основная карта"
}
```

- `amount_minor` — сумма в минимальных единицах валюты, например в копейках для RUB.
- `billing_period` — `monthly` или `yearly`.
- `payment_source` — необязательная текстовая пометка, не платёжный реквизит.
- `status` при создании устанавливается в `active`.

### Изменение и отмена

`PATCH /api/v1/subscriptions/{id}` принимает любое непустое подмножество полей `name`, `amount_minor`, `billing_period`, `first_payment_date`, `payment_source`. Чтобы очистить `payment_source`, передайте пустую строку.

`POST /api/v1/subscriptions/{id}/cancel` без тела отменяет подписку текущей датой UTC. Можно передать дату явно:

```json
{
  "cancelled_at": "2026-06-15"
}
```

Дата отмены включена в дату прекращения: списание **в саму дату отмены и позднее не учитывается**. Подписка остаётся в базе со статусом `cancelled`.

### Аналитика

`GET /api/v1/analytics/expenses?from=2026-01-01&to=2026-01-31`

Пример ответа:

```json
{
  "period": {"from": "2026-01-01", "to": "2026-01-31"},
  "currency": "RUB",
  "total_amount_minor": 249900,
  "charges_count": 2,
  "items": [
    {"subscription_id": 1, "subscription_name": "Netflix", "charge_date": "2026-01-10", "amount_minor": 149900},
    {"subscription_id": 2, "subscription_name": "Yandex Plus", "charge_date": "2026-01-15", "amount_minor": 100000}
  ]
}
```

Начальная и конечная даты периода включаются. Если списаний нет, `total_amount_minor` и `charges_count` равны `0`, а `items` — пустой массив.

## Бизнес-правила расчёта дат

- Первая дата списания задаётся при создании подписки.
- Последующие даты рассчитываются от исходной даты, а не от предыдущего фактического результата. Например, дата 31 января даёт 28/29 февраля, затем снова 31 марта.
- Для ежегодного списания 29 февраля в невисокосный год используется 28 февраля.
- Для активных подписок списания продолжаются без заданного срока окончания.
- Для отменённых подписок учитываются только списания строго раньше `cancelled_at`.
- При изменении стоимости или периодичности история изменений не ведётся: аналитика за прошлые периоды рассчитывается по текущим данным подписки.
- Для однозначности date-only значения и даты аналитики обрабатываются в UTC.

## DTO HTTP API

Входящие и исходящие HTTP-структуры разделены и находятся в пакете `internal/httpapi`:

- `requests.go`: `RegisterRequest`, `LoginRequest`, `CreateSubscriptionRequest`, `UpdateSubscriptionRequest`, `CancelSubscriptionRequest`;
- `responses.go`: структуры ответов пользователя, авторизации, подписки и аналитики, а также функции преобразования из domain-моделей.

Для `PATCH /subscriptions/{id}` поля request DTO представлены указателями: это позволяет отличить отсутствующее поле от переданного нулевого значения или пустой строки. DTO не используются в сервисном и репозиторном слоях.

## Ошибки API

Все ошибки возвращаются в одном формате:

```json
{"error":{"code":"VALIDATION_ERROR","message":"Invalid subscription amount"}}
```

Используемые статусы: `400`, `401`, `404`, `409`, `500`.

## Тесты и покрытие бизнес-логики

Запуск всех тестов проекта:

```bash
go test ./...
```

Unit-тесты бизнес-логики расположены в `internal/service` и используют тестовые реализации интерфейсов репозиториев. Поэтому сервисные тесты не зависят от SQLite и проверяют сценарии бизнес-слоя изолированно.

Отдельный замер покрытия бизнес-логики:

```bash
make cover
```

Команда формирует `coverage.out` и выводит покрытие по функциям. Чтобы открыть HTML-отчёт:

```bash
go tool cover -html=coverage.out
```

На момент последней проверки покрытие операторов пакета `internal/service` составляет **100%**. В стандартном `go test -cover` используется покрытие операторов (statement coverage): Go 1.23 не выводит отдельный процент покрытия ветвей (branch coverage). Поэтому ветви дополнительно проверяются сценариями успешных и ошибочных операций репозиториев, валидных и невалидных входных данных, периодичности, границ дат, отмены, переполнения и защитного ограничения цикла. Подробности — в [TESTING.md](TESTING.md).

Тесты репозитория SQLite создают временные файлы БД и не требуют отдельного сервера. Для работы встроенного SQLite-драйвера используется CGO и системная библиотека SQLite 3. Приложение не использует внешние Go-модули.
