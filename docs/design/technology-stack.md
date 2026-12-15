# Technology Stack
## 1. Overview
This document evaluates technologies for OpenDesk, an AGPL-3.0-or-later self-hosted support ticket system for small businesses. The recommendation prioritises the application's requirements rather than the current developer's language familiarity. The MVP requires secure authentication, TOTP, revocable sessions, role and department access control, transactional ticket assignment, SMTP password recovery, audit logging, privacy controls, accessibility and documented backup restoration.

The full requirements target 100 concurrent active users, 100,000 stored tickets, 95% of standard API requests within 500 ms and primary page loads within three seconds. The approved MVP scope classifies these performance targets as optional, as well as 80% core unit coverage; they remain design targets, not claims of achieved performance. Mandatory security, accessibility and reliability requirements take precedence.

## 2. Technology Selection Criteria

| ID | Criterion | Evaluation standard |
|---|---|---|
| SC-001 | Security | Active maintenance, timely security fixes and support for secure development. |
| SC-002 | Performance | Capable of meeting NFR-010–011 under a defined workload. |
| SC-003 | Self-Hosting | Must run on Linux without mandatory subscriptions or proprietary cloud services. |
| SC-004 | Operational Costs | Reasonable CPU, memory and storage requirements without sacrificing reliability. |
| SC-005 | Longevity | Sustainable maintenance, predictable upgrades and LTS where available. |
| SC-006 | Documentation | Accurate documentation for supported versions. |
| SC-007 | Scalability | Accommodate growth in users, tickets and data; target NFR-012–013. |
| SC-008 | Accessibility | Frontend technologies must support WCAG 2.2 AA (NFR-018), keyboard use and assistive technology. |
| SC-009 | Licensing | Must permit intended distribution and deployment under the project's AGPL-3.0-or-later model. |
| SC-010 | Maintainability | Readable, modular, testable code and effective debugging and refactoring. |
| SC-011 | Compatibility | Must interoperate with selected components and deployment environment. |
| SC-012 | Testability | Support automated tests and CI, targeting 80% core unit line coverage (NFR-023). |

Mandatory criteria are gates, not compensable scores. Comparisons are qualitative engineering assessments; no workload benchmark or dependency audit has yet been performed.

## 3. Backend
### 3.1 Programming Language and Runtime
The backend needs typed business logic, concurrent HTTP and database I/O, secure cryptography libraries, transaction support, Linux deployment and reliable testing. The following candidates are assessed as language/runtime combinations, not languages in isolation.

| Criterion | TypeScript / Node.js | Rust | Go | C# / .NET |
|---|---|---|---|---|
| Type system | Static checking; types erased at runtime | Static, ownership-aware | Static, structural interfaces | Static, nullable reference analysis available |
| Memory management | Garbage collection | Ownership and borrowing; no tracing GC required | Garbage collection | Garbage collection |
| Memory safety | Managed runtime; native addons can introduce risks | Safe Rust prevents many memory errors; unsafe code requires care | Managed memory; unsafe and cgo require care | Managed code; unsafe and native interop require care |
| Error handling | Exceptions and rejected promises | Result and Option, explicit propagation | Explicit error returns | Exceptions and Task-based errors |
| Execution performance | JIT; good I/O workloads; CPU work can block event loop | Native compilation, low overhead potential | Native compilation, efficient network services | JIT or optional AOT, strong server performance |
| Resource consumption | Runtime and dependency overhead | Potentially low; workload dependent | Often modest; GC and workload dependent | Runtime and GC overhead; workload dependent |
| Concurrency | Event loop, async I/O, workers | Async runtimes and threads | Goroutines, channels, context cancellation | async/await, thread pool |
| Security | Mature libraries; runtime validation required | Strong memory guarantees; application security still required | Standard crypto and HTTP libraries | Mature crypto, middleware and security tooling |
| Learning curve | Moderate; JS semantics and async pitfalls | Higher ownership and lifetime complexity | Relatively small language; explicit errors | Moderate; broad framework ecosystem |
| Maintainability | Shared contracts possible; dependency churn | Strong invariants; more complex types | Simple conventions; explicit code | Strong tooling and established patterns |
| Backend ecosystem | Express, Fastify, NestJS | Axum, Actix Web | net/http, Chi, Gin | ASP.NET Core |
| Documentation/community | Extensive | Strong official book and ecosystem docs | Strong official docs and tooling | Extensive Microsoft documentation |
| Support | Node LTS; TypeScript separate release cadence | Stable release train; no universal LTS | Supported release window; regular upgrades | Published LTS/STS lifecycle |
| Linux | Supported | Supported | Supported | Supported |
| Licensing baseline | TypeScript Apache-2.0; Node MIT plus notices | MIT/Apache-2.0 baseline | BSD-3-Clause baseline | .NET runtime MIT baseline |
| Testing | Vitest/Jest and HTTP tools | Cargo test and framework tools | Built-in testing and httptest | xUnit/NUnit and ASP.NET integration tools |

**Decision: Go.** Go offers a strong balance of concurrency, deployment simplicity, modest operational overhead, explicit error handling and a relatively small language surface. Rust is compelling for CPU-intensive or memory-constrained systems, but OpenDesk is primarily a database-backed I/O application; there is no demonstrated requirement for Rust's extra complexity. Node is viable but introduces a larger runtime/dependency surface and event-loop constraints for CPU work. C# is a strong alternative, especially for teams benefiting from its integrated framework, but Go's compact deployment and simpler service model are preferable here. Developer familiarity is not used as a scoring factor.

Trade-offs: Go requires explicit error handling, separate frontend types, careful context propagation and disciplined application structure. GC and database latency still require measurement. Rust remains a valid alternative if profiling demonstrates a material need.

### 3.2 Backend Framework

| Candidate | Strengths | Trade-offs |
|---|---|---|
| Standard net/http | Minimal dependencies; modern routing and middleware primitives | More application conventions to establish |
| Chi | Lightweight, net/http-compatible routing and middleware | Additional dependency; fewer integrated features |
| Gin | Convenient routing, binding and middleware ecosystem | Framework-specific context and conventions |

**Decision: net/http with Chi.** Standard HTTP interfaces preserve portability and testability; Chi provides route grouping and middleware composition for authenticated and administrative endpoints. Use explicit request DTOs, strict JSON decoding, validation, request size limits, timeouts and central error mapping. Keep business logic independent of HTTP handlers. Framework middleware does not replace resource-level authorisation.

## 4. Frontend
### 4.1 Programming Language

| Candidate | Strengths | Trade-offs |
|---|---|---|
| JavaScript | Native browser ecosystem | No required static type checking |
| TypeScript | Static checking, refactoring, typed API clients | Build step; runtime input still needs validation |
| Rust/Wasm | Useful for specialised computation | Unnecessary UI interop and ecosystem complexity for this application |

**Decision: TypeScript in strict mode.** Browser-native JavaScript output and static checking support maintainability. Generated API types reduce contract drift, but are not a substitute for runtime validation.

### 4.2 Framework and Build Tool

| Candidate | Strengths | Trade-offs |
|---|---|---|
| React + Vite | Static deployment, broad ecosystem, flexible client UI | Routing and data fetching selected separately |
| Next.js | Integrated routing, SSR and server features | Additional server complexity if SSR is used; static export has limitations |
| Vue + Vite | Cohesive component model, static deployment | Different ecosystem and conventions |
| Angular | Integrated routing, forms and tooling | More framework structure than needed for this MVP |

**Decision: React + Vite, React Router and TanStack Query.** OpenDesk is principally an authenticated application, not a public SEO-oriented site. A static SPA avoids a second production application runtime. React Router handles navigation; TanStack Query handles server state, invalidation and loading/error states. The Go API remains authoritative. Configure history fallback only for frontend routes, not API routes. Avoid caching sensitive responses in persistent browser storage.

### 4.3 Styling and UI Components

| Area | Alternatives | Decision and rationale |
|---|---|---|
| Styling | CSS Modules, Bootstrap, Tailwind CSS | Tailwind CSS: consistent tokens and responsive utilities; manage utility complexity with reusable components. |
| Components | Material UI, Radix primitives, shadcn/ui | shadcn/ui with Radix-based primitives where appropriate: source-owned components, flexible branding and accessible interaction foundations; copied code must be maintained. |
| Forms | Native forms, React Hook Form | Native semantics plus React Hook Form for complex forms; server validation remains authoritative. |

WCAG 2.2 AA is not guaranteed by any component library. Verify keyboard focus, labels, error announcements, contrast, 200% resizing and 320px layouts. Design tokens and visual choices belong to issue #11. Theme switching is outside MVP scope.

## 5. Database
### 5.1 Database Technology

| Candidate | Strengths | Trade-offs |
|---|---|---|
| PostgreSQL | Transactions, constraints, relational joins, indexing, mature backup tooling | Requires database service and maintenance |
| MySQL/MariaDB | Mature relational ecosystem and transactional engines | Different SQL features and operational conventions; evaluate specific engine/version |
| SQLite | Minimal deployment, transactional local storage | Single-writer concurrency and deployment/backup constraints for growing multi-user workloads |
| MongoDB | Flexible documents and indexing | Relational integrity and cross-entity workflows require more application design; server SSPL licensing requires separate assessment |

**Decision: PostgreSQL.** Users, roles, departments, memberships, tickets and replies have explicit relationships. Foreign keys, unique constraints and transactions support integrity and atomic assignment. PostgreSQL offers a permissive licence and established pg_dump/pg_restore tooling. Use indexes based on actual query patterns, pagination and bounded connection pools. The ERD and exact constraints are deferred to #14. Do not assume database selection alone guarantees the capacity targets.

### 5.2 Database Access and Migrations

| Candidate | Strengths | Trade-offs |
|---|---|---|
| pgx + handwritten SQL | Direct control, PostgreSQL-specific support | Manual result mapping and query maintenance |
| sqlc + pgx | Generates typed Go methods from SQL; transparent queries | SQL-first workflow; generation must stay synchronised |
| GORM | ORM convenience and associations | Abstraction can obscure queries and introduce unexpected behaviour |

**Decision: sqlc + pgx, with Goose SQL migrations.** SQL-first access gives explicit control over transactions, joins and authorisation queries while reducing manual mapping. Parameterise values; allowlist dynamic identifiers. Use versioned migrations, test clean installation and upgrades, and run migrations as an explicit deployment step with backup and failure handling. Generated code must be reproducible. Use transaction-aware queries for first-agent assignment and ticket replies. Do not rely on automatic ORM schema mutation in production.

## 6. Supporting Technologies and Security

| Concern | Proposed approach |
|---|---|
| API contract | REST/JSON, OpenAPI specification and generated TypeScript types; compare with GraphQL (unneeded query flexibility) and RPC (tighter client coupling). |
| Sessions | Opaque cryptographically random session tokens, hashed server-side in PostgreSQL, Secure/HttpOnly/SameSite cookies; preferable to stateless JWTs for immediate revocation. Rotate on authentication and privilege changes; enforce expiry and CSRF protection. |
| Password hashing | Argon2id using golang.org/x/crypto/argon2; unique salts, calibrated parameters and versioned hashes. |
| TOTP | Maintained RFC 6238-compatible library such as pquerna/otp, subject to dependency review; encrypted secrets, replay protection and rate limits. |
| Recoverable secrets | Authenticated encryption using Go standard crypto (AES-GCM), unique nonces and a separately managed deployment key; document rotation and recovery. |
| SMTP | Evaluate maintained Go SMTP client such as go-mail/mail or wneessen/go-mail; select after maintenance and TLS validation. Use authenticated TLS, timeouts and no credential logging. |
| Background work | PostgreSQL-backed outbox/job table and bounded worker in the Go service; no Redis or external broker initially. Commit tickets independently of email delivery; bounded retries and expiry for recovery messages. |
| Logging | Go log/slog structured logs with redaction; separate persistent administrative audit records. |
| Rate limiting | Application-level limits backed by PostgreSQL for security-sensitive counters where persistence/shared enforcement is needed; trusted proxy configuration and bounded request sizes. |
| Recovery | Restricted server-side CLI for Super Administrator recovery; audit events and revoke affected sessions. |

These are design directions, not completed security controls. Detailed threat model, session lifetimes, CSRF mechanism, key management, audit retention, recovery safeguards and worker semantics are to be specified in #13. Never store raw reset tokens in logs or plaintext durable job payloads. Avoid rich HTML ticket content in MVP; render text safely. Test negative authorisation cases and concurrency races.

## 7. Automated Testing and Quality Assurance

| Layer | Alternatives | Selection |
|---|---|---|
| Backend unit | Go testing, Testify | Go testing; optional Testify only where useful |
| Backend HTTP | httptest, external API clients | httptest for handler and middleware tests |
| Database integration | Mocks, real PostgreSQL containers | Testcontainers for Go or CI PostgreSQL service; real database for constraints and transactions |
| Frontend unit/component | Jest, Vitest | Vitest + Testing Library |
| End-to-end | Cypress, Playwright | Playwright for Chromium, Firefox and WebKit coverage |
| Accessibility | Manual only, automated plus manual | axe-core integration plus keyboard, screen reader and resizing checks |
| Load testing | k6, Locust | k6 for repeatable API workloads |
| Static checks | Ad hoc checks, standard tools | gofmt, go vet, staticcheck, govulncheck; ESLint, Prettier, tsc --noEmit |
| CI | GitHub Actions, self-hosted CI | GitHub Actions for repository integration; local equivalents remain available |

Playwright browser engines are not proof of compatibility with the two latest actual releases of Chrome, Edge, Firefox and Safari. Perform release-specific browser checks, including real Safari. Test session revocation, cross-department access, privilege escalation, first-reply assignment races, SMTP failure, restore integrity and setup/recovery. Measure core business logic coverage separately from generated code; target 80%. CI must fail on required tests, lint and type checks. Add dependency scanning, secret scanning and container scanning; triage exploitable high/critical findings before release. Pin CI actions to reviewed commit SHAs and minimise workflow permissions.

## 8. Package Management and Repository Organisation

| Area | Alternatives | Decision |
|---|---|---|
| Go | Go modules, vendoring | Go modules with committed go.mod/go.sum; vendor only if deployment policy requires it. |
| Frontend | npm, pnpm, Yarn | pnpm with committed lockfile and frozen installs; npm is a reasonable fallback. |
| Repository | Separate repositories, monorepo | Single repository with backend/ and frontend/; atomic API changes and simpler contributor onboarding. |

Use supported stable versions at implementation time; pin toolchains and dependency versions in #16–17. No exact versions are approved here because compatibility and current support must be verified at setup. Keep generated contracts reproducible and document update procedures.

## 9. Deployment and Containerisation

| Candidate | Strengths | Trade-offs |
|---|---|---|
| Native Linux/systemd | Low abstraction and direct control | More manual dependency and upgrade management |
| Docker Compose | Reproducible single-host deployment, isolated services | Requires container tooling and volume management |
| Kubernetes | Orchestration and horizontal scaling | Excessive operational complexity for MVP |

**Decision: Docker Compose on Linux.** Multi-stage builds compile Go and build static frontend assets; serve the frontend and API through a same-origin HTTPS reverse proxy (Caddy). Compare Caddy's automatic HTTPS with Nginx plus certificate management; select Caddy for simpler supported public-domain setup. For private installations document trusted certificates and DNS requirements. PostgreSQL is a private service with persistent storage, not exposed publicly. Only the reverse proxy publishes public ports. Use non-root containers where supported, health checks, explicit restart policy, secrets mounted as restricted files, least privilege and pinned image versions. Avoid exposing Docker socket or embedding secrets in images. Provide pg_dump/pg_restore procedures, encrypted off-host backups and tested restoration including required encryption keys. A volume is not a backup.

Proposed reference environment for validation: Linux x86-64, 2 vCPU, 4 GiB RAM, SSD storage. This is an initial test configuration, not a verified minimum. Benchmark representative authenticated reads/writes against 100,000 seeded tickets and 100 concurrent active users with realistic think time. Record p95 latency, error rates, CPU, memory and database utilisation. Define page-load measurement and test network/browser conditions before claiming NFR compliance. Adjust sizing based on results.

## 10. Selected Technology Stack Summary

| Layer | Selection |
|---|---|
| Backend | Go, net/http, Chi |
| Frontend | TypeScript, React, Vite, React Router, TanStack Query |
| UI | Tailwind CSS, shadcn/ui (Radix-based components), React Hook Form |
| Database | PostgreSQL |
| Database access | sqlc, pgx, Goose |
| API | REST/JSON, OpenAPI |
| Authentication | Server-side sessions, Argon2id, TOTP |
| Background jobs | PostgreSQL-backed worker/outbox |
| Testing | Go testing, httptest, real PostgreSQL, Vitest, Testing Library, Playwright, axe-core, k6 |
| Package management | Go modules, pnpm |
| Deployment | Docker Compose, Caddy, Linux |
| CI | GitHub Actions |

This stack deliberately avoids mandatory Redis, Kubernetes, proprietary cloud services and a separate frontend production runtime. It is a proposed modular monolith, not a microservice system. Final architecture belongs to #13. A short Go/Chi/sqlc proof of concept should verify build, database connectivity, transaction handling, API generation and tests before committing to implementation. This is a proposed additional validation step, not an existing acceptance criterion.

## 11. Licensing and Release Verification
The principal selections have commonly used permissive upstream licences (Go BSD-3-Clause, Chi MIT, React MIT, TypeScript Apache-2.0, PostgreSQL PostgreSQL License, Vite MIT, sqlc MIT, pgx MIT, Goose MIT, Caddy Apache-2.0). These are preliminary upstream licence identifications, not a legal opinion or a version-specific audit. Verify exact licences, notices, transitive dependencies, container base images, fonts, copied UI source and distributed tooling before adoption. Docker Engine/Compose on Linux is the deployment target; Docker Desktop terms are separate. k6 uses AGPL licensing; evaluate its role as separate testing tooling rather than assuming its licence applies to application code. Maintain a dependency inventory/SBOM and preserve required notices. Do not adopt a dependency with unresolved distribution incompatibility.

## 12. References and Research Basis
Project baseline: [MVP scope](../mvp-scope.md), [non-functional requirements](../non-functional-requirements.md), [functional requirements](../functional-requirements.md), [roles and permissions](../roles-and-permissions.md), [licensing](../licensing.md).

Official documentation and upstream repositories for verification (links supplied as research starting points; live versions and licences have not been independently checked for this revision):

- Languages: [Go](https://go.dev/doc/), [Go release policy](https://go.dev/doc/devel/release), [Rust Book](https://doc.rust-lang.org/book/), [Node.js](https://nodejs.org/en/about/previous-releases), [TypeScript](https://www.typescriptlang.org/docs/), [.NET support policy](https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core).
- Backend: [net/http](https://pkg.go.dev/net/http), [Chi](https://github.com/go-chi/chi), [Gin](https://gin-gonic.com/), [OpenAPI](https://spec.openapis.org/oas/latest.html).
- Frontend: [React](https://react.dev/), [Vite](https://vite.dev/), [Next.js](https://nextjs.org/docs), [Vue](https://vuejs.org/), [Angular](https://angular.dev/), [React Router](https://reactrouter.com/), [TanStack Query](https://tanstack.com/query/latest), [Tailwind](https://tailwindcss.com/docs), [shadcn/ui](https://ui.shadcn.com/), [Radix](https://www.radix-ui.com/), [React Hook Form](https://react-hook-form.com/).
- Database: [PostgreSQL](https://www.postgresql.org/docs/), [MySQL](https://dev.mysql.com/doc/), [SQLite](https://www.sqlite.org/whentouse.html), [MongoDB licensing](https://www.mongodb.com/legal/licensing/server-side-public-license), [sqlc](https://docs.sqlc.dev/), [pgx](https://github.com/jackc/pgx), [GORM](https://gorm.io/), [Goose](https://github.com/pressly/goose).
- Security: [OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/), [Argon2 Go package](https://pkg.go.dev/golang.org/x/crypto/argon2), [RFC 6238](https://www.rfc-editor.org/rfc/rfc6238), [OTP library](https://github.com/pquerna/otp), [go-mail](https://github.com/wneessen/go-mail), [Go vulnerability management](https://go.dev/security/vuln/).
- Testing: [Go testing](https://pkg.go.dev/testing), [httptest](https://pkg.go.dev/net/http/httptest), [Testcontainers Go](https://golang.testcontainers.org/), [Vitest](https://vitest.dev/), [Testing Library](https://testing-library.com/), [Playwright](https://playwright.dev/), [axe-core](https://github.com/dequelabs/axe-core), [k6](https://grafana.com/docs/k6/latest/), [WCAG 2.2](https://www.w3.org/TR/WCAG22/).
- Operations: [Go modules](https://go.dev/ref/mod), [pnpm](https://pnpm.io/), [Docker Compose](https://docs.docker.com/compose/), [Caddy](https://caddyserver.com/docs/), [GitHub Actions](https://docs.github.com/en/actions), [GNU AGPL](https://www.gnu.org/licenses/agpl-3.0.html).
