# OpenDesk — Automated Testing Guide

## Overview

OpenDesk uses automated testing to verify application behaviour, maintain code quality and prevent regressions throughout development.

Tests are divided into multiple layers so that application logic can be tested independently from external infrastructure, while integration tests verify that components work together correctly.

## Testing Strategy

| Test Type | Technology | Purpose |
|---|---|---|
| Backend unit tests | Go testing | Verify functions, validation and business logic |
| HTTP handler tests | Go httptest | Verify HTTP requests, responses and middleware |
| Database integration tests | PostgreSQL and pgx | Verify queries, constraints, transactions and permissions |
| Service integration tests | Go and PostgreSQL | Verify business operations against a real database |
| HTTP integration tests | Go httptest and PostgreSQL | Verify complete backend request flows |
| Frontend unit and component tests | Vitest and React Testing Library | Verify frontend behaviour and components |
| Browser tests | Playwright | Verify application behaviour in a real browser |
| Accessibility tests | axe-core and Playwright | Detect common accessibility violations |
| Performance tests | k6 | Measure application performance under defined workloads |

Tests should be independent, repeatable and safe to execute.

Production databases and production credentials must never be used for automated testing.

---

## 1. Backend Testing

The backend uses Go's built-in `testing` package.

Test files must use the `_test.go` suffix.

### Running Unit Tests

From the `backend` directory:

```bash
go test ./... -count=1
```

The `-count=1` option disables cached test results, ensuring that tests are executed again.

To run tests with verbose output:

```bash
go test ./... -v -count=1
```

### Testing Individual Packages

```bash
go test ./internal/auth -v -count=1
```

```bash
go test ./internal/validation -v -count=1
```

```bash
go test ./internal/config -v -count=1
```

```bash
go test ./internal/setup -v -count=1
```

```bash
go test ./cmd/opendesk -v -count=1
```

### Running Individual Tests

Use the `-run` option to select a specific test.

```bash
go test ./internal/auth -run "^TestVerifyPasswordKnownHash$" -v -count=1
```

The regular expression anchors ensure that only the named test is selected.

### Table-Driven Tests

Table-driven tests are preferred when multiple inputs must be checked against the same behaviour.

```go
func TestIsValidUsername(t *testing.T) {
    testCases := []struct {
        name     string
        username string
        expected bool
    }{
        {
            name:     "Valid username",
            username: "testuser",
            expected: true,
        },
        {
            name:     "Username too short",
            username: "ab",
            expected: false,
        },
    }

    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            result := IsValidUsername(tc.username)

            if result != tc.expected {
                t.Fatalf(
                    "Expected %t, got %t",
                    tc.expected,
                    result,
                )
            }
        })
    }
}
```

### Test Assertions

Use `t.Fatal` or `t.Fatalf` when continuing the test would be unsafe or meaningless.

Use `t.Error` or `t.Errorf` when additional assertions can still be performed.

Use `t.Helper()` inside reusable test helper functions so that failures report the relevant calling location.

Use `errors.Is` and `errors.As` when checking sentinel errors and wrapped errors.

---

## 2. HTTP Handler and Middleware Testing

HTTP handlers and middleware can be tested without starting an HTTP server.

OpenDesk uses the standard library's `net/http/httptest` package for this purpose.

```go
router := newRouter(routes.Health())

request := httptest.NewRequest(
    http.MethodGet,
    "/api/v1/health",
    nil,
)

recorder := httptest.NewRecorder()

router.ServeHTTP(recorder, request)
```

Route modules live in `internal/routes` and can be registered independently in tests. The example above is for the command package; route package tests can instead use a fresh Chi router and apply `Health()(router)`. The router constructor accepts variadic route registration functions rather than a growing list of service parameters.

Dependencies should be replaced with fake implementations when testing HTTP behaviour independently from business logic.

For example, the installation handler depends on an `Installer` interface rather than a concrete database-backed service.

This allows tests to control the result of an installation request without connecting to PostgreSQL.

HTTP tests should verify:

- HTTP status codes.
- Response content types.
- JSON response structures.
- Error codes and messages.
- Request validation.
- Middleware behaviour.
- Dependency invocation.
- Correct forwarding of request information.
- Appropriate cache-control headers.
- Prevention of sensitive information disclosure.

Installation handler tests additionally cover:

- Unsupported or missing content types.
- Oversized request bodies.
- Malformed JSON.
- Unexpected JSON fields.
- Multiple JSON objects.
- Invalid setup tokens.
- Invalid account information.
- Previously completed installations.
- Unexpected service errors.
- Origin validation.
- Rate limiting.
- Disabled installation routes.
- Unsupported HTTP methods.

---

## 3. Integration Testing

Integration tests verify behaviour that requires real infrastructure.

Unlike unit tests, backend integration tests require a running PostgreSQL test instance.

### Build Tags

Integration test files are identified using the following Go build constraint:

```go
//go:build integration

package setup_test
```

The build constraint must appear at the beginning of the file, followed by a blank line.

Database-dependent tests are excluded from ordinary test runs.

To execute unit tests only:

```bash
go test ./... -count=1
```

To execute both unit and integration tests:

```bash
go test -tags=integration ./... -count=1
```

To execute all tests with verbose output:

```bash
go test -tags=integration ./... -v -count=1
```

### Integration Test Organisation

Integration tests are located in the relevant backend packages.

| Location | Responsibility |
|---|---|
| `internal/database` | Database queries, constraints, transactions and permissions |
| `internal/setup/service_integration_test.go` | Installation service behaviour |
| `internal/setup/token_integration_test.go` | Setup token issuance and replacement |
| `cmd/opendesk/setup_integration_test.go` | Complete HTTP installation flows |
| `internal/auth/registration_integration_test.go` | Registration service, database state enforcement and customer creation |
| `cmd/opendesk/registration_integration_test.go` | Complete HTTP registration flows |
| `internal/instance` and instance HTTP integration tests | Instance status and registration availability |
| `internal/testutil` | Shared database and HTTP testing utilities |

New tests that require an external database must use the `integration` build tag.

---

## 4. PostgreSQL Test Environment

OpenDesk uses a dedicated PostgreSQL test instance that is separate from the development database.

### Environment Configuration

| Property | Required Value |
|---|---|
| PostgreSQL version | 18 |
| Container | `opendesk-postgres-test` |
| Database | `opendesk_test` |
| Database user | `opendesk_test` |
| Host | Localhost |
| Host port | `5433` |
| Test environment marker | `opendesk.test_environment = true` |

The test database must not contain development or production data.

### Starting the Test Database

From the repository root:

```bash
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml up -d postgres-test
```

The `POSTGRES_TEST_PASSWORD` environment variable must be configured in:

```text
deploy/development/.env
```

### Backend Test Environment Variables

From the `backend` directory, copy the example environment file.

Windows Command Prompt:

```cmd
copy .env.test.example .env.test
```

Linux or macOS:

```bash
cp .env.test.example .env.test
```

Configure the test environment:

```dotenv
TEST_DATABASE_URL=postgres://opendesk_test:YOUR_TEST_PASSWORD@localhost:5433/opendesk_test?sslmode=disable

GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://opendesk_test:YOUR_TEST_PASSWORD@localhost:5433/opendesk_test?sslmode=disable
GOOSE_MIGRATION_DIR=db/migrations
```

Replace the password with the value configured for the test PostgreSQL container.

Passwords containing reserved URL characters must be URL-encoded.

The `.env.test` file must not be committed to source control.

An existing `TEST_DATABASE_URL` environment variable takes precedence over the value loaded from `.env.test`.

### Applying Test Database Migrations

From the `backend` directory:

```bash
goose -env .env.test -dir db/migrations status
```

Confirm that the configuration targets the dedicated test database before applying migrations.

```bash
goose -env .env.test -dir db/migrations up
```

### Provisioning Database Roles

The database roles and permissions must be provisioned after migrations have been applied.

On Windows, from `deploy/development`:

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

### Verifying the Test Environment

```bash
docker exec opendesk-postgres-test psql -U opendesk_test -d opendesk_test -c "SHOW opendesk.test_environment;"
```

The expected value is:

```text
true
```

The test environment marker is configured automatically by the PostgreSQL initialisation script when the test database is first created.

Initialisation scripts are not automatically reapplied to existing PostgreSQL data directories.

---

## 5. Database Test Isolation

OpenDesk supports two database testing strategies.

### Transaction-Based Isolation

Individual database query tests can execute within a transaction that is rolled back when the test finishes.

```go
tx, err := pool.Begin(ctx)

if err != nil {
    t.Fatalf("Failed to begin transaction: %v", err)
}

t.Cleanup(func() {
    _ = tx.Rollback(context.Background())
})

queries := db.New(pool).WithTx(tx)
```

This prevents ordinary test changes from persisting in the shared test database.

All operations that require rollback isolation must use the same transaction.

Operations performed directly through the connection pool are not part of that transaction.

### Isolated Database Testing

Some tests need to verify committed transactions, concurrent requests or complete service operations.

These tests cannot rely exclusively on rolling back an outer transaction.

The shared `SetupIsolatedTestDatabase` helper creates a dedicated database for each test that requests one.

```go
pool := testutil.SetupIsolatedTestDatabase(
    t,
    database.Connect,
)
```

The helper:

1. Connects to and validates the dedicated PostgreSQL test environment.
2. Generates a unique database name prefixed with `opendesk_test_`.
3. Creates the isolated database.
4. Configures the test environment marker.
5. Establishes and verifies a connection to the isolated database.
6. Applies all pending Goose migrations.
7. Applies database permissions.
8. Registers cleanup functions.
9. Returns the isolated connection pool.

When the test finishes, connections are closed and the temporary database is dropped.

This allows tests to:

- Commit transactions safely.
- Modify database constraints to simulate failures.
- Test concurrent database operations.
- Verify transaction rollback behaviour.
- Complete installation without affecting other tests.
- Test restricted database roles.
- Start from a freshly migrated database.

### Safety Checks

The shared test database helper verifies:

- The configured database is named `opendesk_test`.
- The configured port is `5433`.
- The configured host is a permitted local address.
- The connected database matches the expected database.
- The database has the OpenDesk test environment marker.

The isolated database helper additionally verifies the generated database name and its environment marker.

These checks reduce the risk of accidental execution against inappropriate databases. They do not replace proper credential isolation or infrastructure access controls.

### Checking for Leftover Databases

After integration tests finish, run:

```bash
docker exec opendesk-postgres-test psql -U opendesk_test -d opendesk_test -c "SELECT datname FROM pg_database WHERE starts_with(datname, 'opendesk_test_');"
```

When no isolated tests are running, the expected result is:

```text
(0 rows)
```

An interrupted test process may prevent registered cleanup functions from running.

Investigate leftover databases before removing them.

---

## 6. Installation and Authentication Testing

First-run installation is a security-sensitive operation and is covered at multiple levels.

### Password Testing

Password tests verify:

- Successful Argon2id password hashing.
- Successful password verification.
- Incorrect password rejection.
- Unique salts.
- Known valid password hashes.
- Malformed password hash rejection.
- Invalid algorithm and version rejection.
- Invalid hashing parameter rejection.
- Numeric overflow handling.
- Invalid salt and derived-key lengths.
- Invalid Base64 encoding.
- Minimum and maximum password length boundaries.
- Unicode password length handling.
- Required password character validation.

### Setup Token Testing

Setup token tests verify:

- Cryptographically random token generation.
- Token encoding and expected decoded length.
- Token hashing.
- Successful token validation.
- Expired and invalid token rejection.
- Replacement of previously issued tokens.
- Prevention of token issuance after installation.
- Rollback when token storage fails.

### Installation Service Testing

Installation service integration tests verify:

- Successful installation.
- Creation of the initial Super Administrator.
- Password hashing and verification.
- Correct installation ownership.
- Setup token invalidation after installation.
- Invalid or expired setup token rejection.
- Invalid account information rejection.
- Prevention of repeat installation.
- Transaction rollback when installation fails.
- Concurrent installation attempts.
- Successful installation using `opendesk_setup`.
- Rejection of installation using `opendesk_app`.

### HTTP Integration Testing

HTTP integration tests exercise the installation and registration APIs through the router, middleware, handler, service and PostgreSQL database.

They verify that HTTP responses correspond to the expected persisted database state.

These tests use `httptest` and do not require a separately running backend server.

### Running Installation Integration Tests

```bash
go test -tags=integration ./internal/setup -v -count=1
```

```bash
go test -tags=integration ./cmd/opendesk -run "^TestSetupHTTPIntegration" -v -count=1
```

### Registration Request Validation

Registration validation tests cover valid account information, invalid and empty usernames, usernames containing spaces, invalid and empty email addresses, invalid and empty display names, invalid and empty passwords and passwords exceeding the maximum length.

### Registration Service Testing

Registration service integration tests verify:

- Successful registration using the restricted `opendesk_app` database role.
- Rejection before installation and while public registration is disabled.
- Invalid account information rejection without creating users.
- Database-enforced Customer role assignment, active account state and an unset verification timestamp.
- Password hashing and verification.
- Case-insensitive duplicate username and email rejection.
- Concurrent conflicting registration requests.
- Preservation of installation state and ownership.
- Direct customer insertion statement checks for installation completion and registration availability.

### Shared HTTP Infrastructure Testing

Shared JSON request decoding and response handling are exercised by the installation and registration handler tests. Middleware unit tests are located in `internal/httpapi/middleware_test.go`.

Tests cover supported content types, bounded body sizes and exact size boundaries, malformed JSON, null and non-object bodies, unknown fields, additional JSON values, trusted Origin checks, rate limiting, JSON response headers and `Cache-Control: no-store`.

### Registration HTTP Handler Testing

The registration handler uses a fake registrar in unit tests to verify request forwarding and HTTP behaviour independently of PostgreSQL. Tests cover success, malformed requests, rejection of client-supplied roles and permissions, service error mapping, identical conflict responses and non-disclosure of submitted credentials or internal errors.

### Registration Router Testing

Router tests verify endpoint availability, valid and invalid origins, supported HTTP methods, rate limiting, and protection of the registration allowance from requests rejected by origin checks. Installation and registration use independent limiters, and registration throttling does not affect health endpoints.

### Registration HTTP Integration Testing

HTTP integration tests use a real registration service operating as `opendesk_app`. An administrative connection is used to prepare fixtures and inspect persisted state. These tests exercise successful registration, disabled registration, incomplete installation, invalid input, duplicate accounts, unexpected privileged fields, changes to registration availability without restarting the router, and concurrent requests. Successful registrations are verified against PostgreSQL, including the default Customer role, unverified state and password hash. Unsuccessful requests must not create unnecessary users or modify installation ownership.

These tests use `httptest` and do not require a separately running backend server.

### Running Registration Tests

Run from the `backend` directory:

```bash
go test ./internal/auth -v -count=1
go test ./internal/auth -run "^TestRegistrationHandler" -v -count=1
go test ./internal/httpapi -v -count=1
go test ./internal/routes -run "^TestRegistrationRoute" -v -count=1
```

With the PostgreSQL integration test environment configured:

```bash
go test -tags=integration ./internal/auth -run "^TestRegister" -v -count=1
go test -tags=integration ./cmd/opendesk -run "^TestRegistrationHTTPIntegration" -v -count=1
```

---

## 7. Concurrency and Race Detection

Concurrency tests verify behaviour when multiple requests attempt to modify shared application state.

For example, concurrent installation requests must result in exactly one successful installation.

The unsuccessful request must not create an additional administrator or modify the completed installation.

To run the installation concurrency test repeatedly:

```bash
go test -tags=integration ./internal/setup -run "^TestInstallConcurrency$" -v -count=10
```

Concurrent registration requests with conflicting usernames or emails must produce exactly one successful customer creation and one conflict, leaving the successful customer's account intact. PostgreSQL uniqueness constraints provide final enforcement.

To repeat the registration service and HTTP concurrency tests:

```bash
go test -tags=integration ./internal/auth -run "^TestRegisterConcurrency$" -v -count=10
go test -tags=integration ./cmd/opendesk -run "^TestRegistrationHTTPIntegrationConcurrency$" -v -count=10
```

To run the Go race detector:

```bash
go test -race ./... -count=1
```

To include integration tests:

```bash
go test -tags=integration -race ./... -count=1
```

The race detector requires a supported platform, CGO and a compatible C compiler.

On Windows, the C compiler must also be available through `PATH`.

The race detector identifies Go memory data races. It does not replace database concurrency tests or transaction correctness assertions.

---

## 8. Backend Code Coverage

Generate a unit test coverage report:

```bash
go test ./... -count=1 -coverprofile=coverage.out
```

Display coverage by function:

```bash
go tool cover -func=coverage.out
```

Open an HTML coverage report:

```bash
go tool cover -html=coverage.out
```

To generate coverage with integration tests included:

```bash
go test -tags=integration ./... -count=1 -coverprofile=coverage-integration.out
```

Coverage is a useful indicator of which code has been exercised, but high coverage alone does not guarantee correctness or security.

Generated coverage files should not be committed.

---

## 9. Frontend Testing

The frontend uses Vitest and React Testing Library for unit and component testing.

From the `frontend` directory:

```bash
pnpm install
pnpm test
```

Run tests in watch mode:

```bash
pnpm test:watch
```

Generate a coverage report:

```bash
pnpm test:coverage
```

### Test Organisation

Frontend component tests should use the following naming convention:

```text
ComponentName.test.tsx
```

Tests should be located close to the components or functionality they verify.

### Account Flow Coverage

- API client: headers, JSON success and error decoding, safe fallback errors and request options.
- Endpoint wrappers: correct paths, methods, request payloads and cancellation where supported.
- Account validation: username, email, display name, password and confirmation boundaries.
- Query and mutation hooks: instance status caching, retries, cancellation, submission and cache invalidation.
- Instance guard: loading, connection failure and retry, redirects for incomplete and completed installations, and registration availability.
- Setup and registration forms/pages: validation, success, errors, sensitive fields and pending submissions.

Run a focused test file, for example:

```bash
pnpm exec vitest run src/hooks/hooks.test.tsx
```

### Testing Guidelines

Frontend tests should:

- Verify user-visible behaviour.
- Prefer accessible queries such as `getByRole`.
- Avoid testing unnecessary implementation details.
- Mock external dependencies where appropriate.
- Restore mocked globals after testing.
- Use independent application state for each test.
- Verify loading, success and error states.

When testing components that use TanStack Query, create an independent query client for each test and disable unnecessary retries.

Generated frontend coverage reports must not be committed.

---

## 10. Browser and Accessibility Testing

Playwright is used for browser-based testing.

Browser tests are located in:

```text
frontend/e2e/
```

Playwright configuration is located at:

```text
frontend/playwright.config.ts
```

### Installing the Browser

From the `frontend` directory:

```bash
pnpm exec playwright install chromium
```

### Running Browser Tests

```bash
pnpm test:e2e
```

Playwright starts the configured frontend development server automatically.

Ensure that the configured development port is available before running tests.

The current account flow, smoke and accessibility browser tests mock API responses using Playwright request interception. The Go backend and PostgreSQL are not required. Intercept `/api/v1/` requests specifically (for example `**/api/v1/**`), not every URL containing `/api/`, which could intercept Vite source modules.

Stop any manually started frontend server before running Playwright; the runner starts Vite on `127.0.0.1:5173`.

Run only the account flow suite when troubleshooting:

```bash
pnpm exec playwright test e2e/account-flows.spec.ts --workers=4
```

The suite covers initial installation, invalid fields and setup tokens, customer registration, password confirmation, account conflicts, disabled registration, keyboard navigation, backend connection recovery, and reflow at a 320 CSS-pixel viewport. Separate smoke tests verify root routing and sign-in navigation.

Mocked tests verify frontend behaviour independently from backend availability. They do not verify the complete deployed application stack. Real HTTP and PostgreSQL integration tests verify the server-side behaviour separately; manual development smoke tests can verify the combined stack.

### Accessibility Testing

OpenDesk uses axe-core within Playwright tests to detect common accessibility violations.

The browser suite scans setup and registration forms, validation errors, success states, disabled registration and connection failure using axe WCAG A/AA tags through WCAG 2.2. These checks complement keyboard navigation and responsive layout tests; a zero-violation result does not establish WCAG conformance.

Accessibility tests should verify representative pages and application states.

Automated accessibility testing does not replace manual testing of:

- Keyboard navigation.
- Focus management.
- Screen reader behaviour.
- Colour contrast in different application states.
- Form usability.
- Responsive layouts.

Generated Playwright reports and test results should not be committed.

---

## 11. Performance Testing

OpenDesk uses k6 for performance testing.

Performance test scripts are located in:

```text
tests/performance/
```

Start the backend before running performance tests.

From the repository root:

```bash
k6 run tests/performance/health.js
```

The initial health endpoint performance test provides a basic performance baseline.

It is not intended to establish production capacity or demonstrate compliance with a production service-level objective.

Performance testing must only be performed against environments where testing has been authorised.

---

## 12. Static Analysis and Formatting

From the `backend` directory:

```bash
go fmt ./...
go vet ./...
go vet -tags=integration ./...
```

To check for files that require formatting:

```bash
gofmt -l .
```

An empty result indicates that all inspected Go files are correctly formatted.

Verify module dependencies:

```bash
go mod tidy
go mod verify
```

Check for whitespace errors before committing:

```bash
git diff --check
```

---

## 13. Editor Configuration

Integration test files may appear inactive in editors because they are excluded by default from the Go build configuration.

For Zed, the Go language server can be configured to recognise integration tests through the project's `.zed/settings.json` file:

```json
{
  "lsp": {
    "gopls": {
      "initialization_options": {
        "buildFlags": ["-tags=integration"]
      }
    }
  }
}
```

This affects editor analysis and does not change the build tags used by terminal commands or CI.

---

## 14. Continuous Integration

GitHub Actions automatically executes the project's configured testing and quality checks.

Backend unit tests and PostgreSQL integration tests are executed in separate CI jobs.

The PostgreSQL integration job uses a disposable database and executes integration-tagged tests.

See [Continuous Integration](ci.md) for further information.

---

## 15. Pre-Pull Request Checklist

Before submitting a pull request, run the relevant checks.

### Backend

- [ ] Go files are formatted.
- [ ] Unit tests pass.
- [ ] Integration tests pass where applicable.
- [ ] Static analysis passes with and without integration tags.
- [ ] Generated SQLC code is up to date.
- [ ] Temporary test databases have been cleaned up.
- [ ] No credentials or sensitive information have been committed.

### Frontend

- [ ] Unit and component tests pass.
- [ ] Browser tests pass.
- [ ] Accessibility checks pass.
- [ ] Linting passes.
- [ ] The production build succeeds.

### General

- [ ] New functionality has appropriate automated tests.
- [ ] Existing tests have not been removed merely to avoid failures.
- [ ] Documentation reflects implementation changes.
- [ ] GitHub Actions checks pass.

---

## 16. Troubleshooting

| Problem | Possible Solution |
|---|---|
| `TEST_DATABASE_URL` is not configured | Create and configure `backend/.env.test` |
| PostgreSQL connection refused | Verify that the test container is running and port `5433` is available |
| Invalid test environment marker | Verify PostgreSQL test initialisation |
| Missing database relations | Apply all pending Goose migrations |
| PostgreSQL permission denied | Verify database roles and reapply the appropriate grants |
| Temporary databases remain | Check whether a test process was interrupted or a connection remains open |
| Integration tests are not discovered | Run Go tests with `-tags=integration` |
| Editor reports no packages for a test file | Configure the Go language server's build flags |
| Race detector requires CGO | Enable CGO and install a compatible C compiler |
| Frontend tests are not discovered | Verify Vitest configuration and test naming |
| Playwright cannot start | Check whether its configured server port is already occupied |
| Accessibility tests fail | Review the reported violation and correct the underlying issue |
| k6 connection refused | Start the backend server before running the test |

---

## Related Documentation

- [Getting Started](getting-started.md)
- [Continuous Integration](ci.md)
