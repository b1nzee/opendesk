# OpenDesk — Getting Started

## Overview

This guide explains how to configure and run OpenDesk in a local development environment.

OpenDesk currently consists of:

- A Go backend.
- A React and TypeScript frontend.
- A PostgreSQL database.
- Goose database migrations.
- SQLC-generated database access code.
- Docker Compose development infrastructure.
- Mailpit for local email testing.

During development, PostgreSQL and Mailpit run inside Docker containers while the backend and frontend run locally.

OpenDesk is currently under active development and is not ready for production deployment.

---

## 1. Prerequisites

Install the following development tools before configuring the project.

| Tool | Previously Tested Development Version | Purpose |
|---|---|---|
| Go | 1.27.5 | Backend development |
| Node.js | 26.15.0 | Frontend development |
| pnpm | 12.29.0 | Frontend package management |
| Docker | 29.10.2 | Development containers |
| Docker Compose | 5.8.1 | Development infrastructure |
| Goose | 3.30.2 | Database migrations |
| SQLC | 1.31.1 | Generated database access code |
| Air | 1.67.7 | Optional backend hot reloading |

The repository's dependency definitions and CI configuration should be consulted when selecting compatible versions.

Git must also be installed.

Windows developers using Docker Desktop should ensure that Docker is configured to run Linux containers.

### Checking Installed Tools

```bash
git --version
go version
node --version
pnpm --version
docker --version
docker compose version
goose -version
sqlc version
air -v
```

Air is optional and is not required to build or run the backend.

---

## 2. Clone the Repository

```bash
git clone https://github.com/b1nzee/opendesk.git
cd opendesk
```

The repository root contains the backend, frontend, documentation and development infrastructure.

```text
opendesk/
├── .github/
├── backend/
├── deploy/
├── docs/
├── frontend/
└── tests/
```

---

## 3. Configure Development Infrastructure

The development infrastructure configuration is located in:

```text
deploy/development/
```

Create a local environment file from the supplied example.

### Windows Command Prompt

```cmd
copy deploy\development\.env.example deploy\development\.env
```

### Linux or macOS

```bash
cp deploy/development/.env.example deploy/development/.env
```

Configure the database passwords.

```dotenv
POSTGRES_PASSWORD=REPLACE_WITH_DEVELOPMENT_PASSWORD
POSTGRES_TEST_PASSWORD=REPLACE_WITH_TEST_PASSWORD
```

Use separate passwords for the development and test databases.

Do not commit the generated `.env` file.

---

## 4. Start Development Infrastructure

From the repository root:

```bash
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml up -d
```

Verify that the containers are running:

```bash
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml ps
```

### Development Services

| Service | Address | Purpose |
|---|---|---|
| PostgreSQL | `127.0.0.1:5432` | Development database |
| PostgreSQL Test | `127.0.0.1:5433` | Automated integration testing |
| Mailpit Web Interface | `http://localhost:8025` | View captured development emails |
| Mailpit SMTP | `127.0.0.1:1025` | Local email delivery testing |

The development PostgreSQL database uses a persistent Docker volume.

Stopping the containers does not normally remove stored development data.

### Stopping Infrastructure

```bash
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml down
```

Do not use `down -v` unless you intentionally want to remove the associated persistent volumes.

---

## 5. Database Roles

OpenDesk separates database privileges between normal application operations and first-run installation.

| Database Role | Responsibility |
|---|---|
| `opendesk` | Local database administration and migrations |
| `opendesk_app` | Normal runtime application operations |
| `opendesk_setup` | Privileged first-run installation operations |

The application must not connect using the administrative database account during normal execution.

The setup database role is required only while the instance is uninstalled or when performing authorised setup operations.

Database role definitions are maintained in:

```text
deploy/development/postgres/roles.sql
```

Database permissions are maintained in:

```text
deploy/development/postgres/grants.sql
```

The application and setup connections must target the same PostgreSQL database.

---

## 6. Configure the Backend Environment

From the `backend` directory, create the local environment file.

### Windows Command Prompt

```cmd
copy .env.example .env
```

### Linux or macOS

```bash
cp .env.example .env
```

Configure the environment variables.

```dotenv
DATABASE_URL=postgres://opendesk_app:REPLACE_WITH_APP_PASSWORD@localhost:5432/opendesk?sslmode=disable

SETUP_DATABASE_URL=postgres://opendesk_setup:REPLACE_WITH_SETUP_PASSWORD@localhost:5432/opendesk?sslmode=disable

APP_ORIGIN=http://localhost:5173

GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://opendesk:REPLACE_WITH_DEVELOPMENT_PASSWORD@localhost:5432/opendesk?sslmode=disable
GOOSE_MIGRATION_DIR=db/migrations
```

### Environment Variables

| Variable | Purpose |
|---|---|
| `DATABASE_URL` | Restricted normal application database connection |
| `SETUP_DATABASE_URL` | Restricted installation database connection |
| `APP_ORIGIN` | Required trusted browser origin for installation and registration requests |
| `GOOSE_DRIVER` | Database migration driver |
| `GOOSE_DBSTRING` | Database administration connection used by Goose |
| `GOOSE_MIGRATION_DIR` | Database migration directory |

Use separate credentials for the application, setup and administrative database roles.

Passwords containing reserved URL characters must be URL-encoded.

Never commit the local backend `.env` file.

The example uses `sslmode=disable` for local development only. Production database connections must use an appropriate secure configuration.

### Application Origin

The application origin must match the browser origin used to submit installation and registration requests.

`APP_ORIGIN` is required whenever the HTTP server starts, even after installation completes. The `setup-token` CLI command does not require an application origin.

For the Vite development server:

```dotenv
APP_ORIGIN=http://localhost:5173
```

For direct local backend testing:

```dotenv
APP_ORIGIN=http://localhost:8080
```

An origin consists of a scheme, hostname and optional port.

Valid examples:

```text
http://localhost:5173
http://127.0.0.1:8080
https://support.example.com
```

Invalid examples:

```text
https://support.example.com/
https://support.example.com/setup
https://support.example.com?example=true
https://support.example.com#setup
```

The configured origin must not contain:

- A trailing slash or path.
- Query parameters.
- Credentials.
- A fragment.

The origin must use HTTP or HTTPS.

Use the exact browser-serialised origin, including the correct hostname and port.

---

## 7. Apply Database Migrations

OpenDesk uses Goose to manage database schema changes.

### Installing Goose

If Goose is not installed:

```bash
go install github.com/pressly/goose/v3/cmd/goose@v3.30.2
```

Ensure the Go binary installation directory is available through `PATH`.

### Applying Migrations

From the `backend` directory:

```bash
goose status
```

Confirm that Goose targets the intended development database.

Apply all pending migrations:

```bash
goose up
```

Verify the resulting migration state:

```bash
goose status
```

Migrations are located in:

```text
backend/db/migrations/
```

Database migrations must be applied before starting the backend.

### Creating a Migration

```bash
goose create descriptive_migration_name sql
```

New migration files should contain the appropriate Goose migration annotations.

```sql
-- +goose Up

-- Apply schema changes.

-- +goose Down

-- Reverse schema changes.
```

Migration rollback operations should be reviewed before execution.

Do not modify migrations that have already been shared and applied unless there is a deliberate, coordinated reason to do so.

---

## 8. Provision Database Permissions

After applying database migrations, provision the restricted database roles and their permissions.

### Windows

From the repository root:

```cmd
cd deploy\development
provision-db.cmd development
```

### Linux or macOS

From the repository root:

```bash
docker exec -i opendesk-postgres psql -v ON_ERROR_STOP=1 -U opendesk -d opendesk < deploy/development/postgres/roles.sql
```

```bash
docker exec -i opendesk-postgres psql -v ON_ERROR_STOP=1 -U opendesk -d opendesk < deploy/development/postgres/grants.sql
```

Reapply database grants whenever the permission definitions or relevant database objects change.

### Setting Database Role Passwords

Connect to PostgreSQL as the local database administrator:

```bash
docker exec -it opendesk-postgres psql -U opendesk -d opendesk
```

Set the application role password:

```sql
\password opendesk_app
```

Set the setup role password:

```sql
\password opendesk_setup
```

Exit PostgreSQL:

```sql
\q
```

Enter passwords that correspond to the configured backend database connection URLs.

Using PostgreSQL's interactive password command avoids placing plaintext passwords directly in SQL scripts.

These passwords must not be committed to source control.

---

## 9. Start the Backend

From the `backend` directory:

```bash
go mod download
go run ./cmd/opendesk
```

The backend listens on port `8080`.

### Health Endpoints

The following endpoints can be used to verify that the backend is running:

```text
http://localhost:8080/health
http://localhost:8080/api/v1/health
```

Expected response:

```json
{
  "status": "ok"
}
```

The health response indicates that the HTTP server is responding. It is not a comprehensive service readiness or database health check.

### Instance Status Endpoint

`GET /api/v1/instance/status` returns the current installation and effective public registration state. For a new instance:

```json
{
  "installed": false,
  "registration_enabled": false
}
```

For an installed instance, `installed` is `true`; `registration_enabled` reflects whether public registration is permitted. The endpoint is read-only, uses the application database connection and requires no account or setup token. Responses use `Cache-Control: no-store`; unavailable state produces a generic `500 internal_error` JSON response rather than assuming the instance is uninstalled. Health checks remain separate.

### Startup Validation

During startup, the backend:

1. Loads its environment configuration.
2. Connects to PostgreSQL.
3. Verifies that the application database role is `opendesk_app`.
4. Retrieves the installation state.
5. Requires a valid `APP_ORIGIN`.
6. Determines whether first-run installation is required.
7. Configures the registration and instance status services using the restricted application database connection.
8. Registers the HTTP routes through the modular route registry.

If the instance is uninstalled, the backend additionally:

1. Requires `SETUP_DATABASE_URL`.
2. Establishes the installation database connection.
3. Verifies that both connections target the same configured database.
4. Verifies that the installation database role is `opendesk_setup`.
5. Enables the installation API.

If installation was already completed before startup, the installation API is not registered and the setup database connection is not required.

The registration route remains available at the HTTP layer regardless of instance state. Its service checks installation and registration availability on each request. Changing registration settings does not require a backend restart.

The development backend must not be exposed to untrusted networks.

### Optional Hot Reloading

Install Air:

```bash
go install github.com/air-verse/air@v1.67.7
```

From the `backend` directory:

```bash
air
```

Air uses the backend's `.air.toml` configuration to rebuild and restart the application when source files change.

---

## 10. First-Run Installation

A newly created OpenDesk instance must be installed before normal application functionality can be used.

First-run installation creates the initial Super Administrator account and records installation ownership.

Installation is authorised using a temporary, one-time setup token.

### Generating a Setup Token

From the `backend` directory:

```bash
go run ./cmd/opendesk setup-token
```

The command connects using the restricted setup database role.

Example output:

```text
Setup token generated successfully.

Setup token: <generated-token>
Expires at: <expiration-timestamp>

Keep this token private.
Generating another token will invalidate this one.
```

Setup tokens:

- Are generated using cryptographically secure randomness.
- Contain 32 random bytes encoded as URL-safe Base64.
- Are stored in PostgreSQL as SHA-256 hashes.
- Expire after one hour.
- Are replaced when another token is issued.
- Are invalidated when installation completes successfully.

Token generation is rejected after the instance has been installed.

The original token is displayed when issued and must be kept private.

Do not commit tokens, include them in URLs or share them through logs or screenshots.

### Installing Through the Browser

1. Set `APP_ORIGIN=http://localhost:5173` in `backend/.env`.
2. Start the backend with `go run ./cmd/opendesk` and the frontend with `pnpm dev` in separate terminals.
3. Generate a setup token using the command above in another backend terminal.
4. Open `http://localhost:5173` (or `/setup` directly). An uninstalled instance redirects to the setup page.
5. Enter the setup token, username, display name, email address, password and password confirmation.
6. Select **Complete installation**. The frontend validates fields, submits the request and refreshes instance status. A successful installation leads to the installation confirmation on the sign-in page.
7. Follow the restart procedure below. Sign-in functionality is not yet implemented.

The setup token and password are masked in the form. Use development-only credentials; this operation writes to the actual development database.

### Installation API

The installation API is available at:

```text
POST /api/v1/setup
```

The request must include:

```text
Content-Type: application/json
Origin: <configured-application-origin>
```

Example request body:

```json
{
  "setup_token": "REPLACE_WITH_GENERATED_TOKEN",
  "username": "instanceowner",
  "email": "owner@example.com",
  "display_name": "Instance Owner",
  "password": "REPLACE_WITH_A_STRONG_PASSWORD"
}
```

The installation API can also be exercised directly using a local HTTP client.

Use the configured application origin and do not place real setup tokens or passwords in committed request files.

### Successful Response

HTTP status:

```text
201 Created
```

Response:

```json
{
  "installed": true
}
```

Successful installation:

1. Validates the submitted account information.
2. Validates the setup token and its expiration.
3. Hashes the supplied password using Argon2id.
4. Locks installation state inside a transaction.
5. Revalidates installation state and setup credentials.
6. Creates the initial Super Administrator.
7. Records the instance owner and completion timestamp.
8. Clears the stored setup credentials.
9. Commits the transaction.

If the operation fails before commitment, the transaction is rolled back.

Concurrent requests must not create multiple initial administrators.

### Installation Error Responses

Installation errors use a consistent JSON structure.

```json
{
  "code": "invalid_setup_token",
  "message": "Your setup token is invalid, incorrect or expired."
}
```

| HTTP Status | Error Code | Meaning |
|---|---|---|
| 400 | `invalid_request` | Invalid JSON or request structure |
| 403 | `invalid_origin` | Request origin is not permitted |
| 403 | `invalid_setup_token` | Setup token is invalid or expired |
| 409 | `already_installed` | Installation has already completed |
| 413 | `request_too_large` | Request body exceeds the permitted size |
| 415 | `unsupported_media_type` | Unsupported request content type |
| 422 | `validation_failed` | Account information failed validation |
| 429 | `rate_limit_exceeded` | Too many installation requests |
| 500 | `internal_error` | Unexpected installation failure |

Installation requests are limited to an 8 KiB request body.

The installation route uses a shared, in-process rate limiter with a burst capacity of five requests and a refill rate of one request every twelve seconds.

Internal error details are not returned to clients.

Installation responses use `Cache-Control: no-store`.

### After Installation

Once installation completes:

1. Stop the backend.
2. Remove `SETUP_DATABASE_URL` from the backend's runtime configuration if it is no longer required.
3. Restart the backend.
4. Verify that the normal health endpoint remains available.

After restarting an installed instance, the setup endpoint is not registered.

If the backend has not been restarted since installation, subsequent otherwise valid installation attempts are rejected by the installation service.

Restarting removes the installation route and avoids retaining the privileged setup connection pool in normal runtime operation.

Do not attempt to reset installation by modifying database state directly.

### Customer Registration

The backend supports customer registration after installation has completed and public registration has been enabled. Registration is disabled by default following installation. The registration endpoint does not require a setup token and uses the restricted application database connection.

#### Enabling Registration for Local Development

The administrative settings interface is not implemented yet. To enable public registration in the **local development database only**, use the administrative PostgreSQL connection:

```bash
docker exec opendesk-postgres psql -U opendesk -d opendesk -c "UPDATE instance_state SET registration_enabled = TRUE WHERE id = 1 AND completed_at IS NOT NULL;"
```

Disable it again when finished:

```bash
docker exec opendesk-postgres psql -U opendesk -d opendesk -c "UPDATE instance_state SET registration_enabled = FALSE WHERE id = 1;"
```

These development commands are not a substitute for the future authorised administrative settings interface. Changes to registration availability do not require a backend restart.

#### Registering Through the Browser

After enabling registration, open `http://localhost:5173/register`. Refresh the page if it still reflects a previous registration setting.

Complete the username, display name, email address, password and confirmation fields. Selecting **Create account** submits a registration request. The success screen confirms account creation and offers a link to sign in. No setup token, role or session is supplied by the registration form.

If registration is disabled, the application displays a registration-unavailable message and a link back to sign in. If installation is incomplete, the instance guard redirects to `/setup`. The backend independently enforces both conditions, even when the browser has cached older status information.

#### Registration API

```http
POST /api/v1/auth/register
Content-Type: application/json
Origin: http://localhost:8080
```

The Origin header must exactly match the configured `APP_ORIGIN`. For local testing with a different origin, set the header accordingly.

Example request body:

```json
{
  "username": "testcustomer",
  "email": "customer@example.com",
  "display_name": "Test Customer",
  "password": "SecurePassword123"
}
```

Use development-only credentials. Do not commit real passwords or request files containing them.

The current password policy requires 8–128 Unicode code points, including at least one uppercase letter, one lowercase letter and one number. Usernames, email addresses and display names must also pass the shared account validation rules.

#### Successful Registration Response

```http
201 Created
```

```json
{
  "registered": true
}
```

Successful registration:

1. Validates submitted account information.
2. Checks whether installation is complete and public registration is enabled.
3. Hashes the password using Argon2id.
4. Generates a unique user identifier.
5. Rechecks installation and registration availability in the customer insertion statement.
6. Creates the customer using the database-enforced default Customer role.

New customers have an active account state and an unset verification timestamp. Registration does not authenticate the customer, create a session or issue authentication cookies. The registration UI is implemented; email verification, login and session management remain separate deliverables.

#### Registration Error Responses

Registration errors use the shared JSON response structure:

```json
{
  "code": "account_conflict",
  "message": "An account with the submitted information already exists."
}
```

| HTTP Status | Error Code | Meaning |
|---|---|---|
| 400 | `invalid_request` | Invalid JSON, unexpected fields or invalid request structure |
| 403 | `invalid_origin` | Request origin is not permitted |
| 403 | `registration_disabled` | Public registration is disabled |
| 409 | `installation_incomplete` | OpenDesk has not been installed |
| 409 | `account_conflict` | Submitted username or email already exists |
| 413 | `request_too_large` | Request body exceeds the permitted size |
| 415 | `unsupported_media_type` | Unsupported request content type |
| 422 | `validation_failed` | Account information failed validation |
| 429 | `rate_limit_exceeded` | Too many registration requests |
| 500 | `internal_error` | Unexpected registration failure |

Username and email conflicts share the same public error. Internal database errors are not returned to clients.

Registration requests are limited to 8 KiB. The registration route has an independent, process-local rate limiter with a burst capacity of five requests and a refill rate of one request every twelve seconds. This is shared by all registration clients within the backend process, not a per-client limit.

Registration responses use `Cache-Control: no-store`.

---

## 11. Start the Frontend

From the `frontend` directory:

```bash
pnpm install
pnpm dev
```

The frontend development server is available at:

```text
http://localhost:5173
```

The frontend development configuration proxies API requests to the local Go backend.

The backend must be running for API-dependent functionality to work.

The frontend uses the shared instance status query to determine whether installation or registration is permitted. Pending requests show a loading state; failures display a retry action. The login page is currently a placeholder rather than a functioning authentication form.

### Development-only Installation Reset

A successful manual installation persists in PostgreSQL. Automated browser tests mock the API and do not create real users, while database integration tests use isolated databases.

The installation reset protection intentionally prevents clearing a completed installation through an UPDATE. Do not disable its trigger or modify migration history to repeat a setup test.

If a fresh manual installation is required, back up or preserve the old **development** database and create a new one. Stop the backend and any other connections to that database first. The following example assumes the local Docker development configuration, not a production database:

```cmd
docker exec -it opendesk-postgres psql -X -U opendesk -d postgres
```

In psql, choose an unused archive name and run:

```sql
ALTER DATABASE opendesk RENAME TO opendesk_before_setup_reset;
CREATE DATABASE opendesk OWNER opendesk;
\q
```

From `backend`, verify that the administrative Goose connection in `.env` targets the new `opendesk` development database, and apply migrations:

```cmd
goose -env .env up
```

From `deploy/development`, provision the grants again:

```cmd
provision-db.cmd development
```

Confirm that both runtime connection URLs target the new database, restore the development setup connection configuration if needed, and verify the singleton and user count:

```cmd
docker exec opendesk-postgres psql -U opendesk -d opendesk -c "SELECT id, owner_id, completed_at, registration_enabled FROM instance_state; SELECT COUNT(*) FROM users;"
```

Expect a singleton with no owner or completion timestamp, registration disabled and zero users. Restart the backend and confirm the browser redirects to `/setup`. Keep the archived database until the replacement is verified and any needed data has been recovered. Never apply this procedure to production or to a database containing data that must not be replaced.

### Local Development Addresses

| Component | Address |
|---|---|
| Frontend | `http://localhost:5173` |
| Backend | `http://localhost:8080` |
| Development database | `localhost:5432` |
| Test database | `localhost:5433` |
| Mailpit | `http://localhost:8025` |

---

## 12. SQLC Code Generation

OpenDesk uses SQLC to generate type-safe Go database access code from SQL queries.

### Installing SQLC

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
```

### SQLC Structure

```text
backend/db/
├── generated/
├── migrations/
└── queries/
```

SQLC configuration is located at:

```text
backend/sqlc.yaml
```

### Generating Database Access Code

From the `backend` directory:

```bash
sqlc generate
```

Run this command after changing supported database schema definitions or SQL queries.

SQLC generation does not apply migrations to a running database.

Generated files should not be manually edited. Modify the source SQL or configuration and regenerate the code.

Commit generated code when it changes as a result of intentional source changes.

---

## 13. Configure the Integration Test Environment

OpenDesk uses a separate PostgreSQL database for automated integration testing.

The test database runs on port `5433`.

From the `backend` directory, create the test environment file.

Windows:

```cmd
copy .env.test.example .env.test
```

Linux or macOS:

```bash
cp .env.test.example .env.test
```

Configure the test connection:

```dotenv
TEST_DATABASE_URL=postgres://opendesk_test:REPLACE_WITH_TEST_PASSWORD@localhost:5433/opendesk_test?sslmode=disable

GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://opendesk_test:REPLACE_WITH_TEST_PASSWORD@localhost:5433/opendesk_test?sslmode=disable
GOOSE_MIGRATION_DIR=db/migrations
```

Apply migrations:

```bash
goose -env .env.test -dir db/migrations up
```

Provision the test database roles and grants.

From `deploy/development` on Windows:

```cmd
provision-db.cmd test
```

On Linux or macOS, from the repository root:

```bash
docker exec -i opendesk-postgres-test psql -v ON_ERROR_STOP=1 -U opendesk_test -d opendesk_test < deploy/development/postgres/roles.sql
```

```bash
docker exec -i opendesk-postgres-test psql -v ON_ERROR_STOP=1 -U opendesk_test -d opendesk_test < deploy/development/postgres/grants.sql
```

For further details, see [Automated Testing](testing.md).

---

## 14. Running Tests

### Backend Unit Tests

From the `backend` directory:

```bash
go test ./... -count=1
```

Unit tests do not require a running PostgreSQL database.

### Backend Integration Tests

Ensure the dedicated PostgreSQL test environment is running.

```bash
go test -tags=integration ./... -count=1
```

This executes unit tests and integration tests.

### Backend Static Analysis

```bash
go vet ./...
go vet -tags=integration ./...
```

### Frontend Tests

From the `frontend` directory:

```bash
pnpm test
```

### Browser Tests

```bash
pnpm exec playwright install chromium
pnpm test:e2e
```

Refer to [Automated Testing](testing.md) for more information about test organisation, isolated databases, code coverage and performance testing.

---

## 15. Building the Application

### Backend

From the `backend` directory:

```bash
go build ./...
```

To create the OpenDesk executable:

```bash
go build -o opendesk ./cmd/opendesk
```

On Windows, use:

```cmd
go build -o opendesk.exe ./cmd/opendesk
```

### Frontend

From the `frontend` directory:

```bash
pnpm lint
pnpm build
```

A successful build does not mean OpenDesk is ready for production deployment.

---

## 16. Recommended Development Workflow

For each development session:

1. Update the local development branch where appropriate.
2. Start the required Docker infrastructure.
3. Apply pending database migrations.
4. Reapply grants if database permissions have changed.
5. Start the backend.
6. Start the frontend if required.
7. Implement the planned functionality.
8. Add or update automated tests.
9. Run relevant testing and static analysis.
10. Review changes before committing.
11. Submit a pull request.
12. Verify that required CI checks pass.

---

## 17. Troubleshooting

| Problem | Recommended Action |
|---|---|
| Docker is unavailable | Start Docker Desktop or the local Docker service |
| PostgreSQL connection refused | Verify the container is running and the configured port is correct |
| Database authentication fails | Verify the database username and password |
| Application database user is rejected | Configure `DATABASE_URL` to use `opendesk_app` |
| Setup database user is rejected | Configure `SETUP_DATABASE_URL` to use `opendesk_setup` |
| Missing database tables | Apply all pending migrations |
| Database permission denied | Reapply the appropriate database grants |
| Database connections do not match | Verify that application and setup URLs target the same database |
| Setup database configuration is missing | Configure `SETUP_DATABASE_URL` for an uninstalled instance |
| Application origin configuration is missing | Configure a valid `APP_ORIGIN` before starting the HTTP server |
| Registration returns `registration_disabled` | Verify that public registration is enabled |
| Registration returns `installation_incomplete` | Complete first-run installation |
| Registration returns `account_conflict` | Use a different username or email address |
| Registration returns `invalid_origin` | Match the request Origin to `APP_ORIGIN` exactly |
| Installation request returns `403` | Verify the request origin and setup token |
| Installation request returns `409` | Verify whether installation has already completed |
| Installation route returns `404` | Verify whether the instance was already installed at startup |
| Installation request returns `429` | Wait for the rate limiter to replenish before retrying |
| Goose cannot be found | Verify that the Go binary directory is available through `PATH` |
| Goose cannot determine its database | Verify `GOOSE_DRIVER` and `GOOSE_DBSTRING` |
| SQLC code is outdated | Run `sqlc generate` |
| Air cannot be found | Install Air or run the backend directly |
| Frontend cannot access the backend | Verify port `8080` and the Vite proxy configuration |
| Integration tests fail to connect | Verify the dedicated PostgreSQL test configuration |
| A port is already occupied | Stop the conflicting service or update the relevant configuration |

---

## Related Documentation

- [Automated Testing](testing.md)
- [Continuous Integration](ci.md)
