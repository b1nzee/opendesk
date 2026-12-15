# OpenDesk — Development Setup Guide

This guide explains how to configure and run OpenDesk locally for development.

OpenDesk uses a Go backend, React frontend and PostgreSQL database. Docker Compose provides local infrastructure services, while the application processes run directly on the developer's computer.

## 1. Prerequisites

Install the following tools before starting.

| Tool | Tested version | Purpose |
|---|---|---|
| Go | 1.27.5 | Backend development |
| Node.js | 26.15.0 | Frontend runtime and tooling |
| pnpm | 12.29.0 | Frontend dependency management |
| Docker Engine | 29.10.2 | Container runtime |
| Docker Compose | 5.8.1 | Local infrastructure |
| Goose | 3.30.2 | Database migrations |
| sqlc | 1.31.1 | Type-safe SQL code generation |
| Air | 1.67.7 | Go backend live reloading |

These are tested development versions, not guaranteed minimum requirements.

Windows developers should use Docker Desktop with WSL 2 and Linux containers. Linux and macOS developers may use a compatible Docker Engine and Compose installation.

## 2. Clone the repository

```bash
git clone https://github.com/b1nzee/opendesk.git
cd opendesk
```

The repository contains separate backend, frontend and development infrastructure directories.

## 3. Configure environment variables

OpenDesk uses local environment files to store development configuration.

Copy the example environment files.

On Windows Command Prompt:

```cmd
copy deploy\development\.env.example deploy\development\.env
copy backend\.env.example backend\.env
```

On Linux or macOS:

```bash
cp deploy/development/.env.example deploy/development/.env
cp backend/.env.example backend/.env
```

### Infrastructure environment

Edit `deploy/development/.env` and set a development-only PostgreSQL password.

```dotenv
POSTGRES_PASSWORD=your-local-password
```

### Backend environment

Edit `backend/.env` and configure the database connection:

```dotenv
DATABASE_URL=postgres://opendesk:your-local-password@localhost:5432/opendesk?sslmode=disable

GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://opendesk:your-local-password@localhost:5432/opendesk?sslmode=disable
GOOSE_MIGRATION_DIR=db/migrations
```

The password must match the password configured for PostgreSQL in the infrastructure environment file.

URL-encode reserved characters in connection string passwords.

**Never commit real `.env` files or credentials.**

The `sslmode=disable` setting is intended for the local-only development database.

## 4. Start development infrastructure

From the repository root:

```bash
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml up -d
```

Check container status:

```bash
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml ps
```

The development environment provides:

| Service | Local address |
|---|---|
| PostgreSQL | `127.0.0.1:5432` |
| Mailpit web interface | `http://localhost:8025` |
| Mailpit SMTP | `127.0.0.1:1025` |

The PostgreSQL database uses a named Docker volume to preserve data between container restarts.

To stop the services:

```bash
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml down
```

Do not add `-v` unless you intentionally want to delete the database volume and its data.

## 5. Start the backend

Navigate to the backend directory:

```bash
cd backend
```

Download Go dependencies:

```bash
go mod download
```

Run the backend directly:

```bash
go run ./cmd/opendesk
```

Alternatively, install Air for automatic rebuilding:

```bash
go install github.com/air-verse/air@v1.67.7
```

Run:

```bash
air
```

Air monitors Go source files, rebuilds the application and restarts it when changes are detected.

The backend listens on:

`http://localhost:8080`

Verify the health endpoint:

`http://localhost:8080/api/v1/health`

Expected response:

```json
{"status":"ok"}
```

The backend requires an accessible PostgreSQL database during startup.

## 6. Start the frontend

Open a separate terminal.

From the repository root:

```bash
cd frontend
pnpm install
pnpm dev
```

Vite will display the local development URL, typically:

`http://localhost:5173`

The Vite development server forwards requests beginning with `/api/v1` to the Go backend at `127.0.0.1:8080`.

To verify the proxy, visit:

`http://localhost:5173/api/v1/health`

The frontend homepage also displays the backend connection status using TanStack Query.

Vite provides automatic frontend updates during development.

## 7. Database migrations with Goose

Install Goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@v3.30.2
```

From `backend/`, Goose reads its configuration from the environment file and migrations from `db/migrations`.

Create a migration:

```bash
goose create migration_name sql
```

After reviewing the generated migration SQL, apply pending migrations:

```bash
goose up
```

Inspect migration status:

```bash
goose status
```

Roll back the latest migration when appropriate:

```bash
goose down
```

**Note:** The initial development environment may contain no application migration files until the database schema is introduced. Goose may report `no migration files found` in that state.

Review migration SQL before applying or reversing schema changes. Rollbacks may destroy data.

## 8. Generate database code with sqlc

Install sqlc:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
```

The configuration is located at:

`backend/sqlc.yaml`

From `backend/`, generate code using:

```bash
sqlc generate
```

sqlc reads the SQL schema and query files to generate Go code compatible with pgx v5.

Generation requires suitable schema and query definitions. Before these are introduced, the initial configuration can exist without generated application code.

sqlc does not apply migrations or modify the database.

## 9. Build verification

From `backend/`:

```bash
go fmt ./...
go vet ./...
go build ./cmd/opendesk
```

From `frontend/`:

```bash
pnpm lint
pnpm build
```

Both builds should complete successfully before a pull request is submitted.

Automated testing infrastructure will be introduced separately.

## 10. Troubleshooting

### Docker Engine is unavailable

Ensure Docker Desktop or the local Docker Engine is running.

Verify:

```bash
docker info
```

### PostgreSQL connection fails

Check that the PostgreSQL container is running:

```bash
docker ps
```

Verify that the connection string in `backend/.env` contains the correct database name, username, password and port.

### Environment configuration is missing

Ensure both `.env` files have been created from their example files.

Start the Go backend from the `backend/` directory so the local environment file can be discovered.

### A development port is already occupied

Check whether another application is using ports `5432`, `8080`, `5173`, `8025` or `1025`.

Stop the conflicting application or deliberately reconfigure the relevant service.

### Air does not rebuild correctly

Ensure Air is running from the `backend/` directory and that `.air.toml` targets:

`./cmd/opendesk`

On Windows, the configuration must produce a Windows-compatible executable.

### Goose reports no migrations

This can be expected before application migrations are introduced. Check that the configured migration directory exists and contains appropriate SQL files.

## 11. Development workflow

The normal development workflow is:

1. Start Docker Compose infrastructure.
2. Run the Go backend with Air.
3. Start the Vite frontend.
4. Make changes in the relevant application.
5. Verify changes through the browser, logs and build tools.
6. Stop the application processes and Docker services when finished.

For repository conventions, see the [Project Structure](project-structure.md) and [Branching Strategy](branching-strategy.md).

For application architecture, see the [System Architecture](../design/system-architecture.md).
