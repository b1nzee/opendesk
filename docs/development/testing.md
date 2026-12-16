# OpenDesk — Automated Testing Guide

This guide describes the initial testing infrastructure for OpenDesk. It covers Go unit and HTTP tests, PostgreSQL integration tests, React component tests, browser and accessibility tests, and a local performance smoke test. These are representative tests establishing the tooling; they do not constitute comprehensive coverage of OpenDesk functionality.

Run commands from the directory specified in each section. See [Getting Started](getting-started.md) for installation and local environment setup.

## 1. Test strategy

| Layer | Tools | Purpose | External services |
| --- | --- | --- | --- |
| Backend unit | Go `testing` | Verify small units of application logic | None |
| Backend HTTP | Go `testing`, `net/http/httptest` | Exercise Chi routes and response contracts without opening a port | None for current health tests |
| Database integration | Go `testing`, pgx, PostgreSQL 18 | Verify real connections, SQL execution and transaction rollback | Dedicated local test database |
| Frontend component | Vitest, React Testing Library, jsdom | Verify rendered UI, states and interactions | None; mock `fetch` |
| End-to-end | Playwright, Chromium | Verify routing and page behaviour in a real browser | Vite launched by Playwright; API mocked for current smoke tests |
| Accessibility | `@axe-core/playwright` | Detect supported accessibility violations | Same browser test environment |
| Performance smoke | k6 | Check basic API availability, request failures and response times | Running local Go backend |

Tests should be independent, repeatable and safe to run. Never point test scripts at production infrastructure or credentials.

## 2. Backend unit and HTTP tests

From `backend/`:

```sh
go test ./... -count=1
```

To run individual packages verbosely:

```sh
go test ./internal/validation -v -count=1
go test ./cmd/opendesk -v -count=1
```

Unit tests use the `*_test.go` suffix, standard `TestXxx(t *testing.T)` functions, and table-driven subtests where useful. Current representative tests verify username validation and the `/health` and `/api/v1/health` routes.

HTTP tests use `httptest.NewRequest`, `httptest.NewRecorder` and `newRouter().ServeHTTP(...)`; they do not require the Go server or PostgreSQL to be running. Verify status codes, response headers and decoded JSON, not only whether the request returned.

Use `t.Fatalf` when a prerequisite fails and further checks cannot run meaningfully; use `t.Errorf` for independent assertions that can continue.

## 3. PostgreSQL integration tests

Integration tests connect to a **separate local PostgreSQL test service**, not the `opendesk` development database.

Expected local configuration:

| Setting | Test value |
| --- | --- |
| Docker Compose service | `postgres-test` |
| PostgreSQL database | `opendesk_test` |
| PostgreSQL user | `opendesk_test` |
| Local database port | `5433` |
| Connection variable | `TEST_DATABASE_URL` |
| Test marker | `opendesk.test_environment = 'true'` |

Create `backend/.env.test` from `backend/.env.test.example` and set its connection string using your local test password, matching `POSTGRES_TEST_PASSWORD` in `deploy/development/.env`. These files contain local credentials and must never be committed. In automated environments, supply `TEST_DATABASE_URL` as an environment variable; the test helper should not require `.env.test` when that variable is already supplied.

From the repository root, start the test service:

```sh
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml up -d postgres-test
```

The PostgreSQL test service should initialise its marker from `deploy/development/postgres-test/init.sql`, mounted as a read-only file inside `/docker-entrypoint-initdb.d/`. The official PostgreSQL image runs such scripts **only for a newly initialised database cluster**. If the test container has existing storage, simply restarting it does not rerun the script.

To inspect the marker, substitute the actual container name if it differs:

```sh
docker exec opendesk-postgres-test psql -U opendesk_test -d opendesk_test -c "SHOW opendesk.test_environment;"
```

From `backend/`, run:

```sh
go test ./internal/database -v -count=1
```

The `setupTestDatabase(t)` helper must reject missing credentials, unexpected database names, hosts or ports, and a missing or incorrect database marker. These checks reduce accidental misuse but are not a security boundary. Use a dedicated disposable local instance; do not give the test user access to development or production data.

The representative transaction test creates a table, inserts and reads data **inside a transaction**, rolls the transaction back and verifies that the table does not remain afterward. Register rollback cleanup immediately after starting the transaction, so failures do not leave it open. Database writes performed directly through the pool instead of the transaction are **not** undone by that rollback.

**Fresh-clone acceptance check:** Recreate the disposable test container from clean storage and confirm that the marker is created automatically before running the integration tests. Do not delete the normal development PostgreSQL volume. This check must be completed before claiming fully reproducible test infrastructure.

## 4. Backend coverage

From `backend/`:

```sh
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out
```

The HTML command opens an interactive coverage report. Coverage is useful for identifying untested code but is not evidence that every important behaviour or edge case has been checked. Ensure generated coverage files are ignored by Git.

If integration tests require `TEST_DATABASE_URL`, configure the dedicated database before running `go test ./...`. Do not silently fall back to the development database.

## 5. Frontend component tests

From `frontend/`:

```sh
pnpm install
pnpm test
pnpm test:watch
pnpm test:coverage
```

- `pnpm test` runs Vitest once.
- `pnpm test:watch` reruns relevant tests as files change.
- `pnpm test:coverage` produces V8 text and HTML coverage reports.

Place component tests alongside their implementation, using `ComponentName.test.tsx`, such as `src/components/StatusBadge.test.tsx` or `src/app/App.test.tsx`.

React Testing Library encourages querying visible UI via `screen`, using semantic roles where appropriate, and testing behaviour rather than internal React implementation. `getBy*` returns immediately and throws if missing; `queryBy*` is useful for absence checks; `findBy*` waits for asynchronous UI updates.

The `App` tests stub `fetch` and wrap the application in a **fresh** `QueryClientProvider` for each test, with retries disabled. The shared setup cleans up rendered components and restores stubbed globals after tests. Current representative tests cover successful, failed and pending health requests.

Ensure `coverage/` is ignored by Git. Coverage numbers are meaningful only for files included in the report; high coverage does not guarantee correctness.

## 6. Browser and accessibility tests

Playwright configuration is in `frontend/playwright.config.ts`; browser tests live in `frontend/e2e/*.spec.ts`.

From `frontend/`:

```sh
pnpm exec playwright install chromium
pnpm test:e2e
```

Playwright launches Vite on `127.0.0.1:5173` as configured. If `reuseExistingServer` is `false`, stop any manually running Vite instance on that port before testing.

The smoke tests verify the homepage heading and navigation to `/login`. Current tests intercept `/api/v1/health` with `page.route()` so the Go backend is not required. Always `await` Playwright navigation and click operations. Prefer accessible locators such as `getByRole('heading', ...)` or `getByRole('link', ...)`; use `getByText()` for ordinary paragraph content.

Accessibility tests use `AxeBuilder` from `@axe-core/playwright` and assert that the `violations` array is empty. Wait for the desired page state before running a scan. The initial homepage scan caught missing `<main>` landmarks; those were fixed with semantic HTML.

A passing axe scan means no violations were detected by the rules exercised for that page and state. It does **not** replace keyboard navigation, manual checks or screen-reader testing. Keep `playwright-report/` and `test-results/` out of version control.

## 7. Performance smoke tests

Install Grafana k6 separately. The test script is `tests/performance/health.js` at the repository root. Start the Go backend on port `8080`, then run from the repository root:

```sh
k6 run tests/performance/health.js
```

The initial scenario uses one virtual user and five iterations against the local `/api/v1/health` endpoint. It verifies HTTP 200 responses and checks thresholds for request failures, passed checks and the 95th-percentile response time.

Threshold failures cause a nonzero process exit code. The current 500 ms limit is an illustrative smoke-test threshold, **not** a validated service-level objective. Five local requests cannot establish production capacity, throughput or meaningful latency distributions. An unreachable server may show zero request duration; use the failure-rate and check metrics to detect it.

Run performance tests only against environments you control and are authorised to test.

## 8. Before submitting a pull request

Verify, as applicable:

```sh
# backend/ (requires test database for integration tests)
go test ./... -count=1
go vet ./...

# frontend/
pnpm test
pnpm test:coverage
pnpm test:e2e
pnpm lint
pnpm build

# repository root, with Go backend running
k6 run tests/performance/health.js
```

Review the test output, ensure no generated reports or secrets are staged, and confirm the test database can be created from a fresh container without manual database commands. The test infrastructure is intended to grow alongside new application features.

## 9. Troubleshooting

| Problem | What to check |
| --- | --- |
| `TEST_DATABASE_URL must be configured` | Confirm `backend/.env.test` exists or the variable is supplied by the test process. Go does not automatically load `.env.test`. |
| Database connection refused | Verify Docker is running and the test service exposes local port `5433`. |
| Test marker missing | Check the init script mount, then recreate **only the disposable test instance** with fresh storage. |
| Vitest reports no tests | Check for files named `*.test.tsx`, `*.test.ts` or `*.spec.ts(x)`. |
| Vitest tests affect one another | Use a fresh QueryClient per test, clean up React renders and restore mocked globals. |
| Playwright cannot bind port `5173` | Stop another Vite process or review `reuseExistingServer`. |
| Playwright cannot locate paragraph by role/name | Paragraph text is not normally an accessible name; use `getByText()` for that assertion. |
| axe flags missing landmarks | Ensure the page's primary content is contained in a semantic `<main>` element. |
| k6 reports `ECONNREFUSED` | Start the Go backend on `127.0.0.1:8080`. |
