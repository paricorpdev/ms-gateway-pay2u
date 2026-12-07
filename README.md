# Paygate Service

Payment gateway microservice integrating internal applications with external payment providers. The service processes Virtual Account (VA), QRIS, and Credit Card (CC) transactions via Pay2U, tracks transaction states, ingests callbacks, and records asynchronous audit logs.

## Tech Stack

- Programming language: Go 1.25
- HTTP framework: Fiber v2 (`github.com/gofiber/fiber/v2`)
- Database ORM: GORM (`gorm.io/gorm`) with PostgreSQL driver (`gorm.io/driver/postgres`)
- Caching: Redis (`github.com/redis/go-redis/v9`) and Fiber Redis storage (`github.com/gofiber/storage/redis/v3`)
- Configuration management: Viper (`github.com/spf13/viper`)
- Request validation: Go Playground Validator v10 (`github.com/go-playground/validator/v10`)
- Structured logging: Logrus (`github.com/sirupsen/logrus`)
- API documentation: Swagger / OpenAPI via Swag (`github.com/swaggo/swag`, `github.com/gofiber/swagger`)
- Database migrations: golang-migrate (`github.com/golang-migrate/migrate/v4`)

## Layout

```text
ms-paygate/
├── cmd/
│   └── api/
│       └── main.go                # Service entrypoint and graceful shutdown setup
├── config.yml.example             # Configuration file template
├── Makefile                       # Build, run, test, and migration scripts
├── Dockerfile                     # Multi-stage Docker container build
├── db/
│   └── migrations/                # Schema migration SQL files
└── internal/
    ├── audit/                     # Non-blocking audit queue and worker
    ├── bootstrap/                 # Dependency injection and HTTP router setup
    ├── common/                    # Constants and key generators
    ├── config/                    # Config loaders (Viper, DB, Redis, Fiber, Logrus)
    ├── delivery/
    │   └── http/
    │       ├── controller/        # HTTP controllers (Payment, Merchant, Health)
    │       ├── middleware/        # Middlewares (API Key, Audit, Request ID, Timeout)
    │       ├── response/          # Response helper and error handler
    │       └── route/
    │           ├── route.go                 # Middleware pipeline and route composition
    │           ├── system_routes.go         # Health, metrics, and API docs
    │           ├── provider_routes.go       # Provider route composition and legacy aliases
    │           ├── pay2u_routes.go          # Pay2U route group
    │           ├── merchant_routes.go      # Merchant-facing payment and payout APIs
    │           └── dashboard_routes.go     # Dashboard merchant and payout APIs
    ├── entity/                    # GORM entity models and types
    ├── exception/                 # Application error types
    ├── model/
    │   ├── converter/             # Entity to response DTO mappers
    │   └── payload/               # Request, response, and pagination structs
    ├── provider/
    │   └── pay2u/                 # Pay2U client, token manager, and billing adapters
    ├── repository/                # Data access layer for PostgreSQL and Redis
    └── usecase/                   # Business logic layer
```

## HTTP Route Modules

Public application APIs stay provider-neutral. A merchant creates or checks payments through `/api/v1/payments` and disbursements through `/api/v1/disbursements`; the gateway selects the configured provider behind those routes. Dashboard APIs are registered separately under `/api/v1/admin` and use the dashboard user's key.

Each provider owns its callback route group:

| Route | Purpose |
| --- | --- |
| `POST /api/v1/providers/pay2u/payments/callback` | Pay2U payment notifications |
| `POST /api/v1/providers/pay2u/disbursements/callback` | Pay2U transfer notifications |

Pay2U-generated callbacks now use these paths. The previous `/api/v1/payments/callback/{provider}` and `/api/v1/disbursements/callback/{provider}` paths remain available as compatibility aliases for provider requests already in flight.

Route registration is divided by audience and provider in `internal/delivery/http/route`: `merchant_routes.go` owns merchant APIs, `dashboard_routes.go` owns dashboard APIs, and `pay2u_routes.go` registers the Pay2U group with its payment and disbursement callbacks. When another provider is integrated, it can get its own route module. Provider adapters live under `internal/provider/{name}` and implement the shared contracts in `internal/provider/contract.go` where applicable.

## Configuration

The service reads configuration values from `config.yml`. Create this file using `config.yml.example` as a baseline.

You can override any YAML setting using environment variables prefixed with `APP_`. Replace dot separators with underscores. For example, `database.postgresql.host` becomes `APP_DATABASE_POSTGRESQL_HOST`.

You can also specify an explicit configuration path via `CONFIG_FILE` (absolute path to a file) or `CONFIG_PATH` (directory containing `config.yml`).

### Core Settings Reference

| Category | Key | Default | Description |
| --- | --- | --- | --- |
| Application | `app.env` | `development` | Runtime environment (`development`, `staging`, `production`) |
| Application | `app.timezone` | `Asia/Jakarta` | Local server timezone |
| Application | `app.shutdown_timeout` | `15s` | Maximum time allowed for graceful shutdown |
| HTTP Server | `web.host` | `0.0.0.0` | Bind IP address |
| HTTP Server | `web.port` | `8081` | Bind port number |
| HTTP Server | `web.request_timeout` | `30s` | Request deadline enforced by timeout middleware |
| HTTP Server | `web.rate_limit.enabled` | `true` | Rate limiting toggle |
| HTTP Server | `web.rate_limit.max` | `120` | Max requests allowed per expiration window |
| HTTP Server | `web.rate_limit.expiration` | `1m` | Sliding window duration for rate limits |
| Logging | `log.level` | `info` | Minimum log level (`debug`, `info`, `warn`, `error`) |
| Logging | `log.format` | `json` | Log format (`json` or `text`) |
| PostgreSQL | `database.postgresql.host` | `localhost` | Database host |
| PostgreSQL | `database.postgresql.port` | `5432` | Database port |
| PostgreSQL | `database.postgresql.name` | `pay2u` | Database name; must match the Dashboard backend database so per-user dashboard keys can be validated |
| PostgreSQL | `database.postgresql.pool.max` | `100` | Maximum open database connections |
| Redis | `database.redis.host` | `localhost` | Redis host |
| Redis | `database.redis.port` | `6379` | Redis port |
| Provider (Pay2U) | `pay2u.sandbox` | `true` | Sandbox mode switch |
| Provider (Pay2U) | `pay2u.base_url_sandbox` | `https://api-dev.pay2u.co.id` | Pay2U sandbox API root |
| Provider (Pay2U) | `pay2u.base_url_production` | `https://api.pay2u.co.id` | Pay2U production API root |
| Provider (Pay2U) | `pay2u.client_id` | - | OAuth client ID provided by Pay2U |
| Provider (Pay2U) | `pay2u.client_secret` | - | OAuth client secret provided by Pay2U |
| Provider (Pay2U) | `pay2u.merchant_code` | - | Merchant code assigned by Pay2U |
| Provider (Pay2U) | `pay2u.callback_base_url` | `http://localhost:8081` | Public base URL where Pay2U sends payment notifications |

## Quick Start

### Prerequisites

- Go 1.25 or newer
- PostgreSQL 14 or newer
- Redis 6 or newer
- `golang-migrate` CLI (installed automatically by the Makefile if missing)
- `swag` CLI (optional, needed only when updating OpenAPI docs)

### Step 1: Create Configuration

Generate your local configuration file:

```bash
make config
```

Open `config.yml` and enter your PostgreSQL credentials, Redis connection settings, and Pay2U merchant keys.

### Step 2: Run Database Migrations

Apply the database schema to the PostgreSQL instance configured in `config.yml`:

```bash
go run ./cmd/migrate up
```

To roll back only the latest migration:

```bash
go run ./cmd/migrate down 1
```

The migration runner invokes the `migrate` CLI, which must be installed and available on `PATH`. Install it with `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`, or use the existing `make check-migrate` target.

### Step 3: Seed a Demo Merchant

Set the merchant fields under `seed.merchant` in `config.yml` (defaults are in `config.yml.example`), then run:

```bash
go run ./cmd/seed
```

The seeder creates the merchant only if its code does not already exist. It generates an API key and webhook secret on first creation and prints them once; re-running it leaves existing credentials unchanged.

### Step 4: Start the Service

Run the API service:

```bash
make run-api
```

The server starts on `http://0.0.0.0:8080`.

### Step 5: Verify Service Health

Check service liveness:

```bash
curl -i http://localhost:8081/health/live
```

Check database and Redis readiness:

```bash
curl -i http://localhost:8081/health/ready
```

Access OpenAPI documentation in your browser:

```text
http://localhost:8081/api/v1/docs/index.html
```

### Additional Make Targets

- `make build`: Compiles the binary to `bin/paygate`.
- `make test`: Runs unit tests with race detection enabled.
- `make cover`: Runs test coverage and generates an HTML report.
- `make lint`: Runs `golangci-lint` to check code style and errors.
- `make swagger`: Recompiles Swagger documentation from Go comments.

## Request Flow

```text
Client Application / Webhook Caller
                │
                ▼
┌────────────────────────────────────────┐
│ Fiber Middleware Pipeline              │
│ 1. Recover                             │
│ 2. Request ID (X-Request-Id or UUID)   │
│ 3. CORS & Helmet Security Headers      │
│ 4. Compression                         │
│ 5. Audit Middleware (Inbound Capture)  │
│ 6. Access Logger                       │
│ 7. Rate Limiter (Skipped on /health)   │
│ 8. Request Timeout Context             │
└──────────────────┬─────────────────────┘
                   │
                   ▼
┌────────────────────────────────────────┐
│ Authentication Check                   │
│ • Public: /health, /docs, /callback    │
│ • Admin: Master key check              │
│ • Payment: Merchant key (Redis -> DB)  │
└──────────────────┬─────────────────────┘
                   │
                   ▼
┌────────────────────────────────────────┐
│ Controller Layer                       │
│ Parse JSON body and URL parameters     │
└──────────────────┬─────────────────────┘
                   │
                   ▼
┌────────────────────────────────────────┐
│ Usecase Layer                          │
│ 1. Struct validation (validator/v10)   │
│ 2. Request ID lookup (Postgres)        │
│    (Return stored record if replay)    │
└──────────────────┬─────────────────────┘
                   │
                   ▼
┌────────────────────────────────────────┐
│ Provider Integration (Pay2U)           │
│ 1. Fetch OAuth token (Redis or API)    │
│ 2. Request transaction token           │
│ 3. Submit billing (VA / QRIS / CC)     │
│ 4. Log outbound call via AuditWorker   │
└──────────────────┬─────────────────────┘
                   │
                   ▼
┌────────────────────────────────────────┐
│ Database Persistence                   │
│ Save transaction record (PENDING)      │
└──────────────────┬─────────────────────┘
                   │
                   ▼
┌────────────────────────────────────────┐
│ Response Writer                        │
│ Format standardized response envelope  │
└──────────────────┬─────────────────────┘
                   │
                   ▼ (Background)
┌────────────────────────────────────────┐
│ Audit Worker (Buffered Channel)        │
│ Inserts into Postgres:                 │
│ • inbound_requests                     │
│ • outbound_requests                    │
│ Callback inbound_requests are saved    │
│ synchronously before responding        │
└────────────────────────────────────────┘
```

## Merchant Administration API

Dashboard merchant reads and writes use these MS endpoints. Requests require the signed-in dashboard user's `X-API-Key`, stored in `users.ms_master_key` in the shared PostgreSQL database. Configure `database.postgresql` in both services to point to that same database; there is no global master key in MS configuration. When an Admin creates a merchant, MS derives `admin_id` from the authenticated key and stores the foreign key to `users.id`. Admin keys can list and change only their own merchants; Super Admin keys are read-only and can view all merchants. Existing merchants remain unassigned (`admin_id` is null) because their original owner is unknown.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| `POST` | `/api/v1/admin/merchants/` | Create a merchant and issue its API key and webhook secret |
| `GET` | `/api/v1/admin/merchants/?page=1&per_page=10` | List merchants; supports `search`, `is_active`, `sort_by`, and `sort_dir` |
| `GET` | `/api/v1/admin/merchants/:uuid` | Read merchant details |
| `PUT` | `/api/v1/admin/merchants/:uuid` | Update merchant name, webhook URL, or active state |
| `POST` | `/api/v1/admin/merchants/:uuid/rotate-key` | Rotate the merchant API key |
| `POST` | `/api/v1/admin/merchants/:uuid/rotate-webhook-secret` | Rotate the webhook secret |

The Dashboard backend stores the MS base URL under `ms_gateway.base_url` in its own `config.yml`. Credential rotation remains available only through this MS administration API.

Apply Dashboard migrations first, then apply MS migrations so the shared `users` table exists before migration `000010_add_admin_id_to_merchants` creates its foreign key. The `admin_id` column is nullable for historical merchants whose owner cannot be determined; all merchants created through Dashboard receive an Admin owner.

## Payment method and fee masters

Payment and transfer configuration lives in one table: `payment_method_masters`. Fee type, fee value, maximum amount, active status, and provider method code are stored per row, so each VA bank can have different fees and limits. Changes apply without changing the application config. Transactions store `payment_method` and `provider`; payment refresh looks up the current provider method code from those values.

The payment-method seeds start with minimum amount `1`, VA fixed fee `3500` and maximum `200000000`, QRIS rate `0.007` (0.70%) and maximum `50000000`, and CC fixed fee `0` with no maximum. Each VA row has its own values even though they start the same. The `TRANSFER_TF` row stores the transfer fee, seeded as fixed `2500`, and defaults the provider channel to `TF-MITRA`. Set a row's `is_active` to `false` to disable that method; payment requests return `payment method tidak aktif`, while transfer inquiries for `TRANSFER_TF` return a temporary-unavailable response. An unknown payment method code returns `payment method tidak terdaftar`. `min_amount` defaults to `1`; `max_amount` is optional, and `NULL` means no maximum.

The seeded request payment-method codes are `QRIS`, `CC`, `VA`, `VA_BNI`, `VA_BRI`, `VA_BSI`, `VA_BTN`, `VA_CIMB`, `VA_DANAMON`, `VA_MANDIRI`, and `VA_PERMATA`. Edit `payment_method_masters.provider_method_code` to change the code sent to the provider; for example, set `VA_BRI` to `VA-BRI` while its `method_type` remains `VA`.

Platforms can list available payment methods with `GET /api/v1/payments/methods` using the merchant `X-API-Key`. The response contains active payment methods only and exposes only `code`, `fee` (`type` and `value`), `min_amount`, and `max_amount`. The `TRANSFER_TF` configuration row is excluded.

Platforms can preview the payable amount without creating a transaction using `POST /api/v1/payments/quote` with the merchant `X-API-Key`:

```json
{
  "payment_method": "QRIS",
  "amount": 100000,
  "amount_platform_fee": 5000,
  "amount_bundling_fee": 35000,
  "bundling_details": [
    { "type": "LOGISTICS", "amount": 25000 },
    { "type": "INSURANCE", "amount": 10000 }
  ],
  "amount_discount": 5000
}
```

The response includes `amount_admin_provider`, `amount_platform_fee`, `amount_bundling_fee`, `bundling_details`, `amount_discount`, and `amount_total` in IDR. `amount_admin_provider` is calculated using the active method's fee in the database. The bundling amount must equal the sum of the supplied detail amounts. This endpoint does not submit a payment to the provider.

For the example above, QRIS fee `0.007` produces `amount_admin_provider: 700`; the quote returns `amount_total: 135700` after adding the platform and bundling fees and subtracting the `5000` discount.

Create payment requests accept the same `amount_platform_fee`, `amount_bundling_fee`, and `bundling_details` fields. The gateway stores the fees separately and sends Pay2U their combined value in Pay2U's `amount_admin` field. The merchant response and webhook use `amount_admin_provider` for the provider fee.

An importable Postman collection for these platform endpoints is available at [MS Gateway Pay2U Postman collection](../docs/ms/MS%20Gateway%20Pay2U.postman_collection.json). Set its `baseUrl` and `merchantApiKey` collection variables after importing.

Examples:

```sql
UPDATE payment_method_masters
SET fee_type = 'FIXED', fee_value = 3500, max_amount = 200000000, updated_at = NOW()
WHERE code = 'VA_BRI';

-- Example only: configure a Rp10.000 minimum for VA_BRI.
UPDATE payment_method_masters
SET min_amount = 10000, updated_at = NOW()
WHERE code = 'VA_BRI';

UPDATE payment_method_masters
SET fee_type = 'FIXED', fee_value = 4000, max_amount = 150000000, updated_at = NOW()
WHERE code = 'VA_BNI';

UPDATE payment_method_masters
SET fee_type = 'FIXED', fee_value = 2500, updated_at = NOW()
WHERE code = 'TRANSFER_TF';

UPDATE payment_method_masters
SET fee_type = 'RATE', fee_value = 0.007, max_amount = 50000000, updated_at = NOW()
WHERE code = 'QRIS';

-- Disable just VA_BRI; set is_active = TRUE to re-enable it.
UPDATE payment_method_masters
SET is_active = FALSE, updated_at = NOW()
WHERE code = 'VA_BRI';

-- Disable transfer inquiries; set is_active = TRUE to re-enable them.
UPDATE payment_method_masters
SET is_active = FALSE, updated_at = NOW()
WHERE code = 'TRANSFER_TF';

UPDATE payment_method_masters
SET provider_method_code = 'VA-BRI', updated_at = NOW()
WHERE code = 'VA_BRI';
```

Apply migrations `000011_create_payment_master_tables`, `000012_split_transaction_fees`, and `000013_remove_unused_disbursement_retry_lock_columns` with `go run ./cmd/migrate up` before starting the updated service.

## Disbursement API

Disbursements are linked to one successful payment transaction owned by the authenticated merchant. The `transaction_id` is required because the existing schema records the source payment on each disbursement. The transfer principal (`amount`) must exactly match the source payment's `amount`. The gateway calculates the disbursement `amount_total = amount + amount_admin - amount_discount` separately.

Payment and disbursement endpoints require the merchant's `X-API-Key`. Merchant administration endpoints require the per-user dashboard key stored on the dashboard user record. The Pay2U callback endpoint is public and is correlated using the provider token and `merchant_reff`.

### 1. Account name inquiry

`POST /api/v1/disbursements/account-inquiry` checks a beneficiary account before the platform creates a disbursement. It requires only the receiver account number and bank code; it does not create or persist a disbursement record.

```json
{
  "receiver_account_number": "1234567890",
  "receiver_bank": "014"
}
```

The gateway sends Pay2U the configured `TRANSFER_TF` provider channel with default values `amount: 100000`, `amount_admin: 0`, `amount_discount: 0`, `amount_total: 100001`, and `expired_minutes: 30`. The generated provider reference and response token are not stored. On success, the response returns the account number, account holder name, bank code, and bank name when supplied by Pay2U.

### 2. Submit bank transfer

`POST /api/v1/disbursements/transfer`

```json
{
  "transaction_id": "3f88f847-7237-42d7-9d52-4383a9558701",
  "merchant_reff": "payout-2026-0001",
  "url_redirect_merchant": "https://merchant.example.com/payouts/return",
  "receiver_account_number": "1234567890",
  "receiver_name": "Recipient Name",
  "receiver_bank": "014",
  "amount": 100000,
  "amount_discount": 0,
  "note": "Payout order 2026-0001",
  "expired_minutes": 30
}
```

This single request replaces the former separate disbursement inquiry and transfer calls. Before calling the provider, the gateway checks that `transaction_id` belongs to the authenticated merchant and its payment status is `SUCCESS` (paid). If it is still pending or failed, the request is rejected and no provider inquiry or transfer is sent. The transfer amount must exactly match the source transaction amount.

The gateway calculates `amount_admin` from `payment_method_masters.code = 'TRANSFER_TF'` and calculates `amount_total = amount + amount_admin - amount_discount`; caller-supplied `amount_admin` and `amount_total` are optional and ignored. `channel_code` defaults to the `provider_method_code` on the `TRANSFER_TF` row (seeded as `TF-MITRA`), so omit it to use the database configuration. `expired_minutes` defaults to 30. After the payment check, the gateway performs the provider account inquiry and submits the transfer in this request. It returns `PROCESSING` while it waits for the provider's transfer notification. Repeating the same request will not submit a second transfer.

The gateway always sends Pay2U the static callback URL `{pay2u.callback_base_url}/api/v1/providers/pay2u/disbursements/callback`; callers do not choose this URL. The legacy `url_listener_merchant` input is ignored. After validating a provider callback, the gateway sends the final notification to the merchant's configured `webhook_url`.

Each transfer attempt is saved to `disbursements.provider_response` with a generic `status` and `message`, plus the raw response when available. Explicit provider rejections mark the disbursement `FAILED`. If the result leaves acceptance uncertain, the disbursement stays `PROCESSING` to avoid a duplicate transfer, while the response body or transport error is still saved for investigation.

### 3. Check status

`GET /api/v1/disbursements/{merchant_reff}`

Returns the latest disbursement status and provider reference number when available.

### 4. Dashboard disbursement monitoring

The Dashboard uses the signed-in user's `X-API-Key` with these read-only endpoints. Admins see disbursements for their own merchants; Super Admins can see all merchants. The list omits beneficiary account numbers, while the detail response includes the account number.

`GET /api/v1/admin/disbursements/?page=1&per_page=10&search=recipient&status=SUCCESS&month=11&year=2026&merchant_id={merchant_id}`

Supported statuses are `WAITING_SETTLEMENT`, `PROCESSING`, `SUCCESS`, `FAILED`, and `CANCELLED`. `month` must be supplied with `year`; `year` alone returns all months in that year. Search matches request and merchant references, beneficiary name/account, bank name, and provider reference.

`GET /api/v1/admin/disbursements/{id}` returns the full dashboard detail for one disbursement UUID.

### Pay2U transfer callback

Pay2U calls `POST /api/v1/providers/pay2u/disbursements/callback`. The gateway validates the token/reference pair and checks callback details such as channel, beneficiary, and any supplied amount fields against the saved inquiry. For success notifications, it also checks `amount_paid` against the saved `amount_total`. It stores the callback payload and updates the status, transfer date, and provider reference, then sends the final notification to the merchant's configured `webhook_url`, with `X-Paygate-Signature` when the merchant has a webhook secret. The previous `/api/v1/disbursements/callback/pay2u` URL remains available as an alias.

Every inbound payment or disbursement callback is also recorded in `inbound_requests`: `created_at` is the request receive time, `headers` and `request_payload` contain the incoming request, and `response_status` and `response_payload` contain the final HTTP response returned to the provider. These rows are saved synchronously before the callback response is sent. `webhook_dispatches` and `webhook_dispatch_logs` are for the separate outbound notifications sent to merchants.

Configure the Pay2U paths in `config.yml` under `pay2u.transfer_bank_inquiry_url` and `pay2u.transfer_bank_url`, and set `pay2u.callback_base_url` to a public base URL for this service. Apply the new `000009_create_disbursements_table` migration before starting the new endpoints:

```sh
go run ./cmd/migrate up
```

## Response Format

All API responses follow a uniform JSON structure.

### Success Response

```json
{
  "status": "success",
  "status_code": 200,
  "response_data": {},
  "request_id": "a90ef59a-5f33-4df4-8d48-3162788c93a0"
}
```

### Paginated Response

```json
{
  "status": "success",
  "status_code": 200,
  "response_data": {
    "data": [],
    "paging": {
      "page": 1,
      "per_page": 10,
      "total_data": 0,
      "total_page": 0
    }
  },
  "request_id": "0d6199fc-8b29-4d6d-88b9-e16e451b54bb"
}
```

### Error Response

```json
{
  "status": "error",
  "status_code": 400,
  "error": {
    "code": "BAD_REQUEST",
    "message": "validation error",
    "details": null,
    "path": "/api/v1/payments",
    "timestamp": "2026-09-23T02:46:20Z"
  },
  "request_id": "c7117180-b2be-4972-882d-450f383e20ec"
}
```

### Error Codes

| HTTP Status | Error Code | Description |
| --- | --- | --- |
| 400 | `BAD_REQUEST` | Validation error, malformed JSON body, or missing required parameter |
| 401 | `UNAUTHORIZED` | Missing or invalid `X-API-Key` |
| 403 | `FORBIDDEN` | The merchant account is deactivated or lacks permissions |
| 404 | `NOT_FOUND` | The requested route, merchant, or transaction ID does not exist |
| 409 | `CONFLICT` | Resource uniqueness collision |
| 413 | `TOO_LARGE` | Request payload exceeds `web.body_limit` |
| 429 | `RATE_LIMITED` | The client exceeded the allowed request quota |
| 499 | `BAD_REQUEST` | Client closed the connection before the server finished processing |
| 500 | `INTERNAL` | Unexpected server failure |
| 503 | `UNAVAILABLE` | Database or downstream dependency is unreachable |
| 504 | `TIMEOUT` | Request deadline expired before completing |
