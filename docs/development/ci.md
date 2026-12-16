# OpenDesk — Continuous Integration Guide

OpenDesk uses GitHub Actions to check pull requests and changes to `main`. The workflow is defined in [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml). For testing conventions and local setup, see [Automated Testing](testing.md).

## Triggers and execution

The CI workflow runs on pull requests targeting `main` and pushes to `main`. It does not run on feature-branch pushes until a pull request is opened. Four independent jobs run on GitHub-hosted Ubuntu runners and can execute concurrently. A failed required command fails its job.

## Jobs

| Job | Purpose | Checks |
| --- | --- | --- |
| Backend Checks | Go quality, security, tests, compilation | `go mod download`, `go mod verify`, `govulncheck`, `gofmt`, `go vet`, unit/HTTP tests, coverage, Go build |
| Frontend Checks | React and TypeScript validation | Frozen pnpm install, `pnpm audit --audit-level high`, Oxlint, TypeScript check, Vitest coverage, production build |
| PostgreSQL Integration Tests | Isolated database tests | PostgreSQL 18 service and test-environment marker, Go integration tests |
| Browser & Accessibility Tests | Browser functionality and accessibility | Chromium, Playwright E2E and axe-core smoke tests |

The Go version comes from `backend/go.mod`. Frontend jobs use Node.js 24 and pnpm 10, using the committed `frontend/pnpm-lock.yaml`. Go and pnpm dependency caching reduces repeated installation costs. The performance-testing k6 foundation is currently local-only and is not part of CI.

## PostgreSQL service isolation

The integration job starts a disposable `postgres:18` service configured with database and user `opendesk_test`, mapped to port `5433` on the runner. It supplies `TEST_DATABASE_URL` as an environment variable. Before tests start, `psql` configures `opendesk.test_environment = 'true'`. The Go test helper validates database identity, local connection details and marker before allowing the tests to proceed. The fixed CI test password is only for the disposable service; never reuse it for deployed systems. The GitHub service container is separate from the local development database.

## Security

The workflow grants the GitHub token `contents: read`, following least privilege for its current operations. Do not place actual secrets in workflow files or echo them into logs. `govulncheck` checks known vulnerabilities affecting Go code; pnpm audit fails for known high- or critical-severity advisories. `go mod verify` verifies downloaded Go module contents, but does not replace security auditing.

The initial workflow uses action version tags and `govulncheck@latest`. To improve reproducibility and resistance to supply-chain tampering, pin reviewed action commits to full SHAs and use a reviewed govulncheck version in a future hardening change.

## Coverage artifacts

The backend job produces `backend/coverage.out` and the frontend job produces `frontend/coverage/`. Both are uploaded as workflow artifacts retained for seven days. To download them, open **GitHub → Actions → CI**, choose a run, and find its **Artifacts** section. Upload steps attempt to run even after test failures, but no artifact can be uploaded if the report was never generated.

Coverage metrics describe tested code paths; they do not guarantee correct behavior or broad application coverage.

## Local equivalents

From `backend/`, with the isolated PostgreSQL test service available for integration tests:

```sh
go mod download
go mod verify
go vet ./...
go test ./internal/validation ./cmd/opendesk -count=1 -coverprofile=coverage.out
go test ./internal/database -v -count=1
go build ./cmd/opendesk
```

Also check `gofmt -l .` (it should print no filenames). Install govulncheck separately when reproducing its CI step.

From `frontend/`:

```sh
pnpm install --frozen-lockfile
pnpm audit --audit-level high
pnpm lint
pnpm exec tsc -b --pretty false
pnpm test:coverage
pnpm build
pnpm exec playwright install chromium
pnpm test:e2e
```

Playwright manages Vite on port `5173`. Stop any existing local process on that port when the Playwright configuration disallows reusing a server.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| Formatting step fails | Run `gofmt` on affected Go files. |
| Frozen pnpm installation fails | Ensure `package.json` and `pnpm-lock.yaml` agree. |
| Vulnerability scan fails | Review affected advisories and safe dependency upgrade options. |
| Vitest attempts to load Playwright tests | Keep Vitest's file discovery restricted to `src/` unit/component tests. |
| PostgreSQL integration tests fail | Check service health, port `5433`, URL and database marker. |
| Browser tests fail | Inspect Chromium installation, Vite startup and Playwright test logs. |
| Coverage artifact absent | Confirm the test runner actually generated the report. |

For failures, open the PR's **Checks** tab or the relevant run under **Actions → CI** and inspect the *first failing step*; subsequent skipped steps are often a consequence of the first failure.

## Review and verification

PR [#25](https://github.com/b1nzee/opendesk/pull/25) introduced the CI workflow. Its initial run detected a genuine issue: Vitest incorrectly discovered Playwright specs. The test discovery pattern was corrected and the next workflow run completed successfully with all four jobs green.

After merging, verify the workflow also runs successfully on a push to `main`, as required by issue #19. Issue [#20](https://github.com/b1nzee/opendesk/issues/20) will establish branch protection using the exact successful job names. Update this guide as the CI workflow evolves.
