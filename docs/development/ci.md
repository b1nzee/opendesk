# OpenDesk — Continuous Integration

## Overview

OpenDesk uses GitHub Actions to automatically verify code quality, application functionality and dependency security.

Continuous integration helps identify regressions before changes are merged into the main branch.

The CI pipeline is defined in:

```text
.github/workflows/ci.yml
```

---

## 1. Workflow Triggers

The continuous integration workflow runs when:

- A pull request is opened or updated against the configured target branch.
- Changes are pushed to the `main` branch.

Ordinary pushes to development branches without an associated pull request do not necessarily trigger the workflow.

All required CI checks should pass before a pull request is merged.

---

## 2. Pipeline Structure

The CI pipeline consists of four primary jobs.

| Job | Responsibility |
|---|---|
| Backend Checks | Go formatting, dependencies, security, static analysis, unit tests and compilation |
| Frontend Checks | Dependency installation, security, linting, type checking, component tests and compilation |
| PostgreSQL Integration | Database migrations, permissions and backend integration tests |
| Browser & Accessibility | Browser functionality and automated accessibility testing |

Separating these responsibilities allows failures to be identified more easily and jobs to execute independently where possible.

---

## 3. Backend Checks

The backend checks job verifies Go application code without requiring a running PostgreSQL database.

### Responsibilities

1. Check out the repository.
2. Configure Go using the version specified in `backend/go.mod`.
3. Download module dependencies.
4. Verify module dependencies.
5. Check dependencies for known vulnerabilities.
6. Verify code formatting.
7. Run static analysis.
8. Execute backend unit tests.
9. Generate a coverage report.
10. Verify that the backend compiles.

### Unit Test Execution

Backend unit tests are executed using:

```bash
go test ./... -count=1 -coverprofile=coverage.out
```

Database-dependent tests use the `integration` build tag and are excluded from this job.

This allows new unit tests to be discovered automatically without manually maintaining a list of backend packages.

### Static Analysis

```bash
go vet ./...
```

### Formatting

```bash
gofmt -l .
```

The formatting check fails when Go files require formatting.

### Dependency Verification

```bash
go mod download
go mod verify
```

### Vulnerability Scanning

The backend uses `govulncheck` to identify known vulnerabilities affecting Go dependencies and application code.

```bash
govulncheck ./...
```

Vulnerability findings should be investigated and resolved where possible before changes are merged.

### Compilation

```bash
go build ./...
```

A successful compilation ensures that the backend can be built, but does not replace automated testing.

---

## 4. Frontend Checks

The frontend checks job verifies the React and TypeScript application.

CI uses Node.js 24 and pnpm 10 as configured in the workflow.

### Responsibilities

1. Check out the repository.
2. Configure Node.js and pnpm.
3. Restore dependency caches where available.
4. Install dependencies using the committed lockfile.
5. Audit dependencies.
6. Run ESLint.
7. Run TypeScript type checking.
8. Execute frontend unit and component tests.
9. Generate coverage reports.
10. Build the production frontend.

### Dependency Installation

```bash
pnpm install --frozen-lockfile
```

The frozen lockfile ensures that CI installs dependencies according to the committed dependency resolution.

### Dependency Security

```bash
pnpm audit --audit-level high
```

High-severity and critical dependency vulnerabilities should be investigated.

### Linting

```bash
pnpm lint
```

### Type Checking

```bash
pnpm exec tsc -b --pretty false
```

### Automated Testing

```bash
pnpm test:coverage
```

### Compilation

```bash
pnpm build
```

---

## 5. PostgreSQL Integration

The PostgreSQL integration job verifies backend behaviour against a real PostgreSQL database.

### Database Configuration

| Property | Value |
|---|---|
| PostgreSQL version | 18 |
| Database | `opendesk_test` |
| Database user | `opendesk_test` |
| Host | `localhost` |
| Host port | `5433` |
| Environment marker | `opendesk.test_environment = true` |

The CI database is disposable and must not contain development or production data.

Credentials configured specifically for the disposable CI database must never be reused in other environments.

### Responsibilities

1. Start the PostgreSQL service container.
2. Wait for PostgreSQL to become available.
3. Configure the OpenDesk test environment marker.
4. Create the required PostgreSQL roles.
5. Configure the Go environment.
6. Install Goose.
7. Apply all pending database migrations.
8. Apply database permissions.
9. Run static analysis for integration-tagged code.
10. Execute backend unit and integration tests with race detection.

### Database Roles

The following restricted database roles are provisioned:

| Role | Purpose |
|---|---|
| `opendesk_app` | Normal application database operations |
| `opendesk_setup` | First-run installation operations |

Role definitions and grants are maintained in:

```text
deploy/development/postgres/roles.sql
deploy/development/postgres/grants.sql
```

The grants must be applied after the database schema has been created.

Integration tests verify that normal application privileges cannot be used to complete privileged installation operations.

### Integration Test Execution

All integration-tagged tests are executed using:

```bash
go test -tags=integration -race ./... -v -count=1
```

CGO must be enabled for race detection.

The integration job also verifies integration-tagged Go code using:

```bash
go vet -tags=integration ./...
```

### Integration Test Coverage

The PostgreSQL integration job covers:

- Database queries.
- Database constraints.
- Reserved roles and permissions.
- Restricted application privileges.
- Transaction rollback.
- Installation state locking.
- Concurrent installation requests.
- Setup token issuance and replacement.
- Installation service behaviour.
- Complete HTTP installation request flows.
- Database state following successful and unsuccessful requests.
- Registration service, registration guards and duplicate-account concurrency.
- Complete HTTP registration request flows.
- Instance status before and after installation and changes to registration availability.

### Temporary Test Databases

Tests that require committed transactions or complete installation flows create isolated databases using the shared test utilities.

Each isolated database receives:

- A unique generated database name.
- The required test environment marker.
- All current database migrations.
- The appropriate database grants.

Temporary databases are removed after their associated tests finish.

The entire CI PostgreSQL environment is discarded when the job completes.

---

## 6. Browser and Accessibility Checks

Browser tests use Playwright and Chromium.

### Responsibilities

1. Configure Node.js and pnpm.
2. Install frontend dependencies.
3. Install Chromium and its required dependencies.
4. Start the configured frontend test server.
5. Execute browser tests.
6. Execute automated accessibility checks.

The browser installation command is:

```bash
pnpm exec playwright install --with-deps chromium
```

Browser tests are executed using:

```bash
pnpm test:e2e
```

The current Playwright suite mocks the versioned API, including instance status, installation and registration. Browser and accessibility jobs do not need a running Go server or PostgreSQL. Vite starts automatically through Playwright's web server configuration.

Coverage includes account-flow success and failure states, root redirects, registration availability, connection recovery, keyboard navigation and responsive reflow at 320 CSS pixels. Real database-backed API behaviour is verified separately by the PostgreSQL integration job.

Accessibility tests use axe-core to detect common accessibility violations.

Passing automated accessibility checks does not establish full accessibility compliance.

---

## 7. Coverage Reports and Artifacts

CI retains generated coverage reports to support code review and regression analysis.

| Artifact | Source |
|---|---|
| Backend coverage | `backend/coverage.out` |
| Frontend coverage | `frontend/coverage/` |

Coverage artifacts are retained according to the workflow configuration, currently seven days.

Where configured, artifact upload is attempted even if a preceding test step fails.

A coverage report may be unavailable if tests fail before generating the report.

Coverage should be interpreted alongside the quality and relevance of automated tests.

OpenDesk does not treat a high coverage percentage as proof of correctness or security.

---

## 8. Dependency Management

The repository maintains committed dependency definitions and lockfiles.

### Backend

- `backend/go.mod`
- `backend/go.sum`

### Frontend

- `frontend/package.json`
- `frontend/pnpm-lock.yaml`

Dependency changes should be deliberate and reviewed.

CI must not silently modify committed dependency definitions or lockfiles.

Dependency caches may be used to reduce workflow execution time.

---

## 9. CI Security

Continuous integration must operate with the minimum permissions required.

The CI workflow uses read-only repository permissions where appropriate.

### Security Guidelines

- Never commit production credentials.
- Never connect CI tests to a production database.
- Never reuse disposable CI passwords elsewhere.
- Never log passwords, setup tokens or other credentials.
- Review dependency vulnerability findings.
- Review changes to database permissions carefully.
- Restrict workflow permissions to required operations.

GitHub Actions and externally installed tools are also dependencies of the CI environment.

Their versions should be reviewed periodically. Pinning third-party actions to reviewed commit SHAs and tools to specific versions can improve reproducibility and supply-chain security.

---

## 10. Running CI Checks Locally

Developers should run relevant checks before submitting a pull request.

### Backend Unit Checks

From the `backend` directory:

```bash
go mod download
go mod verify
go mod tidy
gofmt -l .
go vet ./...
go test ./... -count=1
go build ./...
```

If `govulncheck` is installed:

```bash
govulncheck ./...
```

### Backend Integration Checks

Ensure the PostgreSQL test environment is running and has been provisioned.

```bash
go vet -tags=integration ./...
go test -tags=integration ./... -count=1
```

Where race detection is supported:

```bash
go test -tags=integration -race ./... -v -count=1
```

See [Automated Testing](testing.md) for test database configuration.

### Frontend Checks

From the `frontend` directory:

```bash
pnpm install --frozen-lockfile
pnpm audit --audit-level high
pnpm lint
pnpm exec tsc -b --pretty false
pnpm test:coverage
pnpm build
```

### Browser Checks

```bash
pnpm exec playwright install chromium
pnpm test:e2e
```

### Git Checks

From anywhere within the repository:

```bash
git diff --check
git status
```

---

## 11. Performance Testing and CI

Performance tests are currently executed separately from the required CI pipeline.

The initial performance testing script is located at:

```text
tests/performance/health.js
```

Run the script against an authorised local environment:

```bash
k6 run tests/performance/health.js
```

Performance testing may be incorporated into dedicated CI workflows as the application develops.

---

## 12. Branch Protection

The `main` branch should be protected against unreviewed or failing changes.

Branch protection and repository rules should support:

- Pull requests before merging.
- Required CI status checks.
- Prevention of accidental direct changes.
- Review requirements where appropriate.

A passing CI workflow is necessary for changes subject to required checks, but is not a replacement for code review.

See the project's branch protection and branching strategy documentation for additional information.

---

## 13. Troubleshooting

| Failure | Recommended Action |
|---|---|
| Go formatting check fails | Run `go fmt ./...` and commit the formatting changes |
| Go module verification fails | Investigate dependency integrity and module changes |
| Go vulnerability scan fails | Review the reported vulnerability and affected code |
| Backend unit tests fail | Run the failing package or test locally |
| Integration tests are missing | Verify the build tags and CI test command |
| PostgreSQL connection fails | Check service health, credentials and port configuration |
| Test environment validation fails | Verify the test database marker and connection target |
| Database migration fails | Review the failing Goose migration |
| Database permission test fails | Review role definitions and grants |
| Race detector fails | Investigate the reported conflicting memory accesses |
| Frozen lockfile installation fails | Review and update the frontend lockfile intentionally |
| Frontend tests fail | Reproduce the failure using Vitest locally |
| Playwright cannot start | Verify browser installation and development server configuration |
| Accessibility tests fail | Review the reported accessibility violations |
| Coverage artifact is missing | Check whether the associated tests generated a coverage report |

---

## Related Documentation

- [Getting Started](getting-started.md)
- [Automated Testing](testing.md)
