# OpenDesk — System Architecture

**Issue:** #13  
**Status:** Accepted  
**Date:** 2026-12-15  
**Last amended:** 2026-12-23 — first-run installation and registration UI, instance status and modular HTTP routing (Issue #31); retains Issue #29 and #30 backend amendments.

## 1. Scope and baseline

This design describes the MVP modular monolith, its boundaries and operational behaviour. It builds on [technology selection](technology-stack.md), [user journeys](user-journeys.md), [functional requirements](../functional-requirements.md), [non-functional requirements](../non-functional-requirements.md), [permissions](../roles-and-permissions.md) and [MVP scope](../mvp-scope.md). Optional features are extension points, not release commitments. Requirement clarifications below require owner approval and corresponding baseline amendments before implementation.

## 2. Deployment and trust boundaries

```mermaid
flowchart LR
 B[Untrusted browser] -->|HTTPS| C[Caddy]
 subgraph Host[Linux host - Docker Compose]
 C -->|Static files| F[React build]
 C -->|API over verified TLS| A[Go modular monolith]
 A -->|Verified TLS| D[(PostgreSQL)]
 A --- W[In-process email worker]
 O[Authorised operator CLI] -->|Verified TLS| D
 end
 W -->|Verified TLS SMTP| M[External mail relay]
 O --> K[Protected backup storage]
```

Only Caddy publishes public ports 80/443; redirect HTTP to HTTPS. Backend and database use private networks, authenticated TLS for sensitive traffic, and no public ports. The frontend is built in CI and served by Caddy, not a production Node server. Configure trusted proxy addresses explicitly; discard untrusted forwarded headers. Restrict database access to backend and authorised maintenance tooling. Use separate migration and runtime database credentials, least privilege, non-root containers where supported, pinned supported image versions, persistent database volumes and restricted secret mounts. TLS certificate provisioning for internal services must be documented and tested; do not disable certificate verification. Host administrator access is a privileged trust boundary, not an application role.

Reference environment: 2 vCPU, 4 GB RAM, SSD Linux host; provisional sizing, not a measured minimum. Single-host deployment has no high availability guarantee.

## 3. Application structure

| Module | Responsibility |
|---|---|
| Setup | One-time initialisation and owner creation |
| Authentication | Registration, credentials, TOTP, sessions, password recovery |
| Authorisation | Central action, hierarchy and resource-scope policies |
| Users | User lifecycle, role assignment, suspension |
| Departments | Department membership and lifecycle |
| Tickets | Creation, messages, assignment, six-state lifecycle transitions |
| Privacy | Export, deletion requests, policy publication |
| Configuration | SMTP, spam controls, instance settings |
| Audit | Append-only administrative events |
| Mail | Durable outbox, retries, SMTP delivery |
| Operations | Health checks, migrations, recovery CLI, backup procedures |

Proposed Go layout:

```text
backend/
  cmd/opendesk/         # server entry point
  cmd/opendesk-admin/   # local maintenance commands
  internal/
    auth/ authz/ users/ departments/ tickets/
    privacy/ settings/ audit/ mail/ setup/
    platform/          # DB, HTTP, crypto, logging infrastructure
  db/migrations/
  db/queries/
frontend/src/
  app/ features/ components/ lib/
api/openapi.yaml
 deploy/               # Compose and Caddy configuration
```

Each module separates HTTP transport, business service and persistence. Handlers parse requests and call services; services enforce business invariants and authorisation; repositories use sqlc/pgx parameterised queries. Services own transaction boundaries. Cross-module calls use explicit interfaces; avoid circular dependencies and direct cross-module table writes. Shared infrastructure must not become a miscellaneous business-logic module. React feature folders own routes, API hooks and feature components; shared UI follows the accepted design system. TanStack Query manages server state; clear cached private data on logout or identity change.

The currently implemented backend includes `internal/auth` for password hashing, registration validation, service and HTTP handling; `internal/httpapi` for shared JSON decoding, response handling, origin checks and rate limiting; `internal/setup` for installation and setup token operations; `internal/database` for PostgreSQL connections; `internal/validation` for reusable account validation; and `internal/testutil` for database test utilities. Shared HTTP infrastructure is independent of authentication and installation business logic. The backend also implements `internal/instance` for instance status and `internal/routes` for modular HTTP route registration. The remaining unimplemented packages in the proposed layout are future work.

### Implemented route composition

Each route module exposes a `RegisterFunc` (`func(chi.Router)`). `routes.All` composes the explicit registry from shared dependencies; `newRouter` in the command package installs common request logging and invokes the supplied route functions. Health, setup, registration and instance status are separate modules. Setup is omitted when no installer is configured. The main entry point supplies dependencies rather than registering individual endpoints. Add new route modules to the explicit registry at compile time; no runtime filesystem scanning or side-effect imports are required. Route unit tests register only the modules under test, while complete HTTP integration tests use the real services.

### Implemented frontend structure

The frontend currently separates application routing (`src/app`), pages (`src/pages`), reusable authentication UI (`src/components/auth`), server-state hooks (`src/hooks`), typed request wrappers (`src/lib/api`) and account validation (`src/lib/validation`). The shared API client uses relative `/api/v1` paths and normalises non-success responses into typed API errors. TanStack Query manages instance state; setup and registration use explicit mutations without automatic retries. Browser routes use React Router. Vite proxies API requests in development; production same-origin hosting remains the intended deployment model.

## 4. API contract

Same-origin JSON REST under `/api/v1`; OpenAPI is the contract. Illustrative routes, not a frozen endpoint inventory:

| Method | Route | Purpose |
|---|---|---|
| GET | /instance/status | Read installation and effective registration availability |
| POST | /setup | Initialise once with setup secret |
| POST | /auth/register | Register customer |
| POST | /auth/login | Authenticate or issue limited TOTP challenge |
| POST | /auth/totp/verify | Complete challenge |
| POST | /auth/logout | Revoke session |
| POST | /auth/password/reset-request | Request recovery |
| POST | /auth/password/reset | Consume reset token |
| GET | /me | Current identity and capabilities |
| GET, POST | /tickets | Scoped listing and creation |
| GET | /tickets/{id} | Scoped conversation |
| POST | /tickets/{id}/messages | Reply |
| POST | /tickets/{id}/close or /reopen | Explicit lifecycle action |
| GET, POST | /admin/users | Authorised user management |
| PATCH | /admin/users/{id} | Permitted changes |
| GET, POST | /admin/departments | Department management |
| PATCH, DELETE | /admin/departments/{id} | Edit or safely delete |
| POST | /privacy/deletion-requests | Request deletion |
| POST | /admin/users/{id}/exports | Authorised export |
| GET, PATCH | /admin/settings/smtp | Owner-only settings |

All paths above are relative to `/api/v1`. Validate JSON types, lengths and allowed fields; reject mass assignment. Use bounded pagination and stable ordering. Return 400 malformed input, 401 unauthenticated, 403 forbidden action, 404 inaccessible or missing ticket without revealing existence, 409 conflict, 422 semantic validation, 429 throttling and generic 500/503 errors. Error body includes stable code, safe message, optional field errors and request ID. Never return SQL, stack traces or secrets. GET must not mutate state. Set private responses `Cache-Control: no-store`. Use request deadlines and bounded body sizes. No permissive CORS; same-origin deployment. OpenAPI details and endpoint tests are later deliverables.

### Implemented instance status contract

`GET /api/v1/instance/status` returns `installed` and `registration_enabled` booleans, using the application database role and the existing installation state query. Installation is determined by the completion timestamp; registration is reported as available only when installation is complete and registration is enabled. The public endpoint is read-only and does not expose the owner identifier, setup token, token hash, expiry or credentials. Responses are JSON with `Cache-Control: no-store`; retrieval failure returns a generic internal error. It does not replace backend authorisation or the health endpoint.

## 5. Authentication and recovery

```mermaid
sequenceDiagram
 participant B as Browser
 participant A as Auth service
 participant D as PostgreSQL
 B->>A: Credentials over HTTPS
 A->>D: Lookup identity and account state
 A->>A: Verify Argon2id password and rate limits
 alt TOTP enabled
 A-->>B: Short-lived restricted challenge
 B->>A: Challenge and TOTP code
 A->>D: Atomically consume challenge and accepted time step
 end
 A->>D: Create session with hashed random token
 A-->>B: Secure HttpOnly SameSite cookie
 B->>A: Protected request with cookie
 A->>D: Validate session and current account state
```

Use cryptographically random opaque session tokens (at least 256 bits), store only hashes, rotate on authentication and revoke on logout, suspension, password reset and privilege changes. Proposed idle expiry 30 minutes, absolute expiry 24 hours; configurable later subject to review. Cookie `__Host-opendesk_session`, Secure, HttpOnly, Path=/, SameSite=Lax, no Domain. Enforce CSRF token validation and trusted Origin checks on unsafe browser requests that use cookie-based authentication, and on login requests; SameSite alone is insufficient. First-run installation is a separate, session-independent operation: it requires an explicitly submitted, cryptographically random, expiring, single-use setup token, an exact trusted Origin and an `application/json` request body. No separate session-based CSRF token is required for installation because the endpoint does not rely on automatically submitted authentication credentials. Reassess this decision if installation introduces cookie-based authentication or other ambient credentials. No session secrets in localStorage. Recheck permissions and suspension for every protected operation; sensitive mutations recheck within their transaction.

Argon2id with per-password random salt and encoded parameters; provisional starting parameters 64 MiB, 3 iterations, parallelism 1, benchmark and bound concurrent hashing before release. The implemented FR-002 policy requires 8–128 Unicode code points, including at least one uppercase letter, one lowercase letter and one number. Installation and registration share the same password validator. The separate proposed policy of minimum 15 characters for password-only accounts, rejecting known compromised/common passwords and removing mandatory composition rules remains subject to explicit approval; the current policy is not automatically replaced. Allow paste/password managers and avoid arbitrary periodic rotation.

TOTP secrets encrypted at rest, enrolment requires password reauthentication and successful code confirmation. Short-lived single-use pre-auth challenges, rate-limited attempts and replay prevention. Proposed ordinary-user recovery via single-use hashed recovery codes generated at enrolment; regenerate only after reauthentication and TOTP, invalidate old codes. Password reset does not bypass TOTP. Owner recovery exclusively via authorised local CLI; no public owner reset bypass. CLI prompts for secrets without echo or shell arguments, revokes sessions, audits recovery and requires TOTP re-enrolment after reset. Proposed owner TOTP mandatory before normal administrative access; setup/recovery sessions restricted until enrolled.

**Implemented customer registration.** `POST /api/v1/auth/register` is registered whenever the registration service is configured. It uses `opendesk_app`, accepts only username, email, display name and password, and rejects unexpected fields including client-supplied role or permission attributes. Installation must be complete and public registration enabled. The service validates the request, checks instance state, hashes the password using Argon2id, generates a user UUID and inserts through a parameterised SQL statement that rechecks installation and registration availability. The database column default assigns the Customer role; the application database role's insert permissions exclude `role_id`. Case-insensitive username and email uniqueness is enforced by PostgreSQL, including concurrent conflicting insert attempts.

Successful registration returns `201 Created` and `{"registered":true}`. New customers have an active state and no verification timestamp. Registration does not create a session or issue cookies. Invalid account information returns `422`; disabled registration returns `403`; incomplete installation and duplicate account information return `409`. Username and email conflicts use the same `account_conflict` response; this avoids explicitly identifying the field, but does not prevent account enumeration.

Registration is session-independent and does not use ambient authentication credentials. It requires an exact trusted Origin and an `application/json` request body, bounded to 8 KiB. Reassess CSRF requirements if ambient credentials are introduced. `APP_ORIGIN` is required whenever serving HTTP, including after installation. The setup-token CLI does not require it. Registration availability is evaluated per request; a setting change does not require restart.

A separate process-local registration rate limiter allows a burst of five requests and replenishes one token every twelve seconds. The limit is shared across registration clients in a process. Trusted client identification, distributed or per-client limits, persisted security counters and bounded concurrent hashing remain production-hardening requirements. The insertion guard evaluates state in its PostgreSQL statement snapshot; stronger ordering against concurrent registration setting changes remains future work. Neither the rate limiter nor the SQL guard is a comprehensive production security guarantee.

**Planned authentication work.** Email verification before normal access remains proposed, using single-use expiring hashed tokens. The existing case-insensitive uniqueness policy and cross-identifier ambiguity prevention must be preserved. Reset requests use generic responses regardless of account existence; reset tokens random, hashed, single-use, proposed 30-minute expiry. Rate limit by account and trusted client IP; persist security-sensitive counters across restarts. Never disclose whether a protected owner account exists through recovery responses.

### Implemented account screens and route guard

The root route checks instance status and directs an uninstalled instance to `/setup`, or an installed instance to `/login`. Before installation, ordinary entry routes redirect to setup. After installation, setup redirects to the sign-in page; public registration is permitted only when the status reports it enabled. A pending status query displays loading feedback, and a failed query displays a retry action instead of permitting normal navigation.

Setup and registration share account form controls and mirror backend validation for user feedback. Username, email, display name and password are submitted to the appropriate API; password confirmation is a client-side check and is not sent. Only setup submits a setup token. Sensitive form values are masked where appropriate, cleared after completed submission attempts and not intentionally persisted in browser storage. Mutation reset and zero-retention settings minimise stale sensitive data; they are not guaranteed memory erasure. Installation refreshes the cached instance status. Account creation displays a confirmation without authenticating the user or issuing a session. Sign-in, email verification and session management remain future work. Browser route guards are usability controls, not security boundaries: all installation, registration and database invariants remain enforced by the backend.

## 6. Authorisation

```mermaid
flowchart TD
 R[Protected request] --> S{Valid active session?}
 S -- No --> U[401]
 S -- Yes --> P{Action permitted?}
 P -- No --> F[403]
 P -- Yes --> Q{Resource in permitted scope?}
 Q -- No --> N[404 or safe denial]
 Q -- Yes --> H{Hierarchy and state valid?}
 H -- No --> X[403 or 409]
 H -- Yes --> E[Execute authorised operation]
```

Deny by default. Own tickets are accessible to their creator regardless of department; department scope requires current membership; all-ticket scope requires explicit permission. Apply scope in SQL listing and detail queries, not merely filtering frontend results. Agent replies require reply permission and ticket scope; support closure/reopening requires assignment to self unless explicit broader authority. Proposed default administrators with all-ticket scope and close/reopen permission have broader authority. Clarify FR-028 to explicitly allow authorised agent replies. Owner-only SMTP follows the approved matrix; clarify FR-040 wording. Sensitive user management (email, password, suspension, role, department membership) cannot target equal/higher roles or owner; self-service changes require appropriate reauthentication and verification. No self-role changes. Role assignment requires permission, lower hierarchy and subset of actor permissions. Exactly one owner after setup; ownership transfer optional and not implemented until eligibility and previous-owner role are approved. Never trust client-supplied role or user ID as actor identity.

## 7. Transactional workflows

### Ticket creation and first reply

```mermaid
sequenceDiagram
 participant C as Client
 participant A as Ticket service
 participant D as PostgreSQL
 C->>A: Submit ticket or reply
 A->>D: Begin transaction and check current scope
 A->>D: Lock existing ticket for reply
 A->>D: Validate open state and insert message
 A->>D: Assign first eligible agent if unassigned
 A->>D: Commit ticket/message and applicable outbox event
 A-->>C: Committed result
```

Creation inserts ticket and initial message atomically. For replies, lock ticket row, recheck scope/state and assign only if unassigned and actor is an eligible support agent replying in support capacity. A customer replying to their own ticket does not trigger assignment. Concurrent replies cannot overwrite first assignment. Close/reopen and reply operations serialise on the ticket row. Closed tickets must reopen before replying. Use client submission identifiers for safe retries of ticket/message creation, scoped to actor and operation; reject conflicting reuse. Return success only after commit. Optional ticket notification delivery never blocks commit.

Department deletion is restricted while tickets reference it; no cascading ticket deletion. Optional department transfer clears assignment if assignee is not eligible in destination, atomically with department change. Membership removal clears affected assignments or blocks change until reassignment; proposed clear-and-audit policy. Define lock ordering and bounded retries for transient deadlocks. Database constraints backstop service invariants; ERD will specify exact keys and indexes.

## 8. SMTP and asynchronous work

Use a PostgreSQL transactional outbox, no Redis or external broker. Required email verification/recovery messages are queued durably with their associated token records; optional ticket emails only if selected. Encrypt sensitive queued payloads (including reset links), minimise retention and purge after delivery or expiry. Worker runs in backend process with bounded concurrency, leases jobs using row locking, retries transient failures with capped exponential backoff and jitter, records terminal failure without message bodies or credentials. Recover expired leases after restart. SMTP delivery is at-least-once; duplicates are possible after ambiguous delivery, so tokens remain single-use. Never send expired recovery links. Provide owner-visible safe delivery diagnostics and test-email action with rate limiting. Require verified SMTP TLS (implicit TLS or mandatory STARTTLS), no plaintext fallback. Restrict outbound network access and document owner-configured private relay exceptions; avoid arbitrary URL fetching. SMTP outage must not lose committed tickets (NFR-014).

## 9. Data, privacy and cryptography

PostgreSQL is authoritative for users, roles, permissions, department memberships, tickets/messages, sessions, recovery tokens, TOTP, settings, audit events, privacy requests and outbox. No attachments or profile uploads required in MVP. Use UTC timestamps and database constraints; migrations versioned with Goose, applied explicitly before serving traffic. Encrypt recoverable secrets using authenticated encryption (proposed AES-256-GCM with unique random nonces and key identifiers). Store master key outside database in restricted secret mount; support documented rotation and backup of key material separately. Passwords and opaque tokens hashed, not encrypted. Avoid logging personal ticket content or secrets. Encrypt backup files and protect exports; TLS in transit. 

Proposed privacy lifecycle: pending, in review, completed or rejected with reason; request does not automatically delete account. Authorised administrator verifies identity and scope, exports structured JSON of personal data with third-party information redacted, and records outcome. Prefer streamed download with no persistent public URL. Deletion removes credentials, sessions and unnecessary profile data; retained ticket/audit records require documented lawful retention justification and pseudonymisation where appropriate. Do not claim anonymisation if reidentification remains possible. Define retention policy with operator before release, including backups, logs and restored deleted accounts. Exact deletion rules and export schema are ERD/privacy-design decisions; legal compliance not established by architecture alone. Privacy policy supports validated external HTTPS URL or safe plain text; proposed URL-only MVP subject to approval.

## 10. Setup, operations and reliability

First-run installation uses a one-time setup token generated by the authorised local `opendesk setup-token` CLI. The token represents 32 cryptographically random bytes, encoded as unpadded URL-safe Base64, and is stored only as a SHA-256 hash. It expires after one hour; issuing a replacement invalidates the previous token. The installation service validates account information and setup credentials before hashing the password, then locks the singleton installation state and revalidates completion and token expiry inside the transaction. Owner creation, recording installation completion and clearing setup credentials are atomic; concurrent setup requests cannot create two owners. The installation endpoint requires the session-independent controls specified in section 5, limits request bodies to 8 KiB and applies a shared in-process rate limiter (burst five requests, one token replenished every twelve seconds). The normal runtime database role (`opendesk_app`) cannot read setup credentials or explicitly assign privileged roles when creating customers; the separate setup role (`opendesk_setup`) performs installation operations. Both connections must target the same configured database. After a successful installation, subsequent otherwise valid requests are rejected with `409 Conflict` until the backend restarts. On restart, an installed instance does not connect using the setup role or register the setup route. Restart the backend after installation and remove setup database credentials from normal runtime configuration. Require HTTPS and restricted setup access for production; never log or expose the setup secret. Owner configures SMTP, spam limits and privacy policy before enabling public registration. No default credentials.

Structured logs with request ID, event type, safe error category and timestamp; redact secrets and personal content. Administrative audit records actor, action, target reference, outcome and time, with successful mutation audit written in same transaction. Audit append-only to application runtime; database operator remains trusted. Record denied sensitive actions separately with bounded logging. Health endpoints expose minimal liveness/readiness information, no secrets; readiness checks database and migration compatibility, not SMTP. Graceful shutdown stops accepting requests, drains bounded in-flight work, stops worker and closes pool. PostgreSQL durable commits and persistent volumes protect committed data; never disable durability for speed.

Manual backup: use supported PostgreSQL logical backup tooling, encrypt output, include configuration and separate key recovery material, document versions and secure storage. Restore into isolated database, validate schema, counts, constraints, owner invariant and ability to decrypt required secrets; test sign-in and ticket access before production recovery. During production restore stop writes, preserve current backup, restore and verify, revoke restored sessions/reset tokens and reconcile privacy deletions before reopening. RPO/RTO targets and scheduled UI backups are deferred. Document upgrade, rollback (including restore for irreversible migrations), and recovery runbooks.

For local manual testing, use a fresh migrated development database when repeating initial installation. Preserve or back up the previous database and reapply role grants rather than disabling the installation reset protection. Automated browser tests use mocked API responses and do not persist accounts.

## 11. Quality and verification

| Requirement area | Verification plan |
|---|---|
| NFR-001–007, 009, 030–032 | Auth/RBAC integration tests, secret redaction, TLS configuration tests, dependency scanning, manual security review |
| NFR-010–013 | Optional performance targets: k6 workload with 100 active users and 100k tickets; record p95 API latency, page load, CPU/RAM, error rate and workload mix |
| NFR-014–017 | SMTP outage, concurrent reply, rollback, restart and error sanitisation tests |
| NFR-018–021, 026–027 | Playwright, axe-core, manual keyboard/screen reader, 200% zoom, 320px viewport and supported browser checks |
| NFR-022–025 | GitHub Actions lint, typecheck, unit/integration/E2E tests; optional 80% core unit line coverage target; documentation review |
| NFR-028, 033, 036–037 | Clean Linux deployment, retention procedure, isolated backup restoration exercise |

Go testing/httptest for services and handlers, real PostgreSQL integration tests for constraints and concurrency, Vitest/Testing Library for React, Playwright for cross-role journeys. CI blocks merge on mandatory checks. No known exploitable high/critical vulnerabilities at release. Define workload, hardware, dataset and measurement methodology before claiming performance. The implemented account-flow verification includes Go service, HTTP and PostgreSQL integration tests; frontend API, validation, hook and component tests; and Playwright smoke, account-flow, keyboard, 320 CSS-pixel reflow and axe-core checks. Browser tests mock the API and are not full-stack integration tests. Automated checks do not establish accessibility conformance or production readiness. No performance benchmarks have been run by this document.

## 12. Architecture decisions and alternatives

| ADR | Decision | Alternatives and trade-offs |
|---|---|---|
| ADR-005 | Modular monolith | Microservices add network failures, distributed consistency and deployment cost; monolith requires disciplined module boundaries and scales as a unit. |
| ADR-006 | Opaque server-side sessions | Stateless JWT simplifies some distributed deployments but immediate revocation requires state; database sessions add lookup cost but simplify revocation. |
| ADR-007 | PostgreSQL outbox | Synchronous SMTP couples ticket availability to relay; external broker adds operations; outbox adds polling and duplicate-delivery handling. |
| ADR-008 | Central action and resource policies | UI-only or scattered handler checks are unsafe; central policy reduces drift but requires consistent service and SQL integration. |

ADR-005–008 accepted by the project owner on 2026-12-15. Requirement amendments and implementation validation remain outstanding. Existing ADR-001–004 remain the technology baseline. No Kubernetes, Redis, mandatory cloud, WebSockets or separate analytics service for MVP. Revisit only with measured need.

## 13. User journey decision register

| ID | Proposed resolution / outstanding work |
|---|---|
| JD-01 | Explicit authorised agent replies; broader administrator close/reopen scope as described; amend FR-028 and permission rules. |
| JD-02 | Owner-only SMTP and CLI owner recovery; reconcile FR-005/040 wording. |
| JD-03 | One-time setup secret, verified registration, TOTP recovery codes and mandatory owner TOTP proposed; amend requirements as needed. |
| JD-04 | Hierarchy restrictions for sensitive user changes; revoke sessions on privilege changes; approve policy. |
| JD-05 | Reopen before reply; restrict department deletion; clear ineligible assignment; confirm in ERD. |
| JD-06 | Privacy request lifecycle and JSON export proposed; exact retention/deletion rules remain open for ERD and privacy review. |
| JD-07 | Ownership transfer eligibility and former-owner role deferred; optional feature blocked until resolved. |
| JD-08 | Modern password policy proposed; FR-002 remains binding until explicitly amended. |

## 14. Review and handoff

- [x] Components, responsibilities, communication and trust boundaries documented.
- [x] Authentication, sessions, authorisation and transactional flows specified.
- [x] SMTP failure handling, logging, backups and deployment documented.
- [x] NFR verification plan and architectural alternatives recorded.
- [x] Owner approval of architecture.
- [ ] Explicit approval and incorporation of requirement amendments.
- [ ] Mermaid rendering, threat model, dependency/licence checks, TLS setup and implementation verification.

Next: issue #14 database ERD, including singleton ownership, role hierarchy, ticket assignment consistency, session/token storage, audit/outbox and privacy retention constraints. This is a design baseline, not a security audit or proof of compliance.

### Six-state ticket lifecycle (mandatory MVP)

Allowed stored values: `open`, `closed`, `on_hold`, `in_progress`, `answered`, `client_reply`. New and reopened tickets become Open. A customer reply sets Client Reply; an eligible support reply in support capacity sets Answered, including when On Hold. Closed tickets must be reopened before replying. Authorised agents may manually change statuses within their permitted scope; customers may only close or reopen their own tickets. Reply insertion and status update are atomic under the ticket row lock. Status changes alone do not alter assignment. Set `closed_at` on closure and clear it on reopening.
