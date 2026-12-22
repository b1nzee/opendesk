# OpenDesk — Database design

Issue: #14  
Status: Accepted  
Date: 2026-12-15

## 1. Baseline

PostgreSQL, sqlc, pgx and Goose. See [architecture](../system-architecture.md), [requirements](../../functional-requirements.md), [permissions](../../roles-and-permissions.md) and [MVP scope](../../mvp-scope.md). This is a logical design, not executable migrations. FR-023 is promoted to Must by the accepted ticket status amendment; other optional requirements are not promoted to Must. Architecture requirement amendments remain pending.

## 2. Entity relationship diagram

```mermaid
erDiagram
 ROLES ||--o{ USERS : assigned
 ROLES ||--o{ ROLE_PERMISSIONS : grants
 PERMISSIONS ||--o{ ROLE_PERMISSIONS : defines
 USERS ||--o{ DEPARTMENT_MEMBERS : joins
 DEPARTMENTS ||--o{ DEPARTMENT_MEMBERS : contains
 DEPARTMENTS ||--o{ TICKETS : receives
 USERS o|--o{ TICKETS : creates
 DEPARTMENT_MEMBERS o|--o{ TICKETS : assigned
 TICKETS ||--|{ TICKET_MESSAGES : contains
 USERS o|--o{ TICKET_MESSAGES : authors
 USERS ||--o{ SESSIONS : authenticates
 USERS ||--o{ AUTH_TOKENS : receives
 USERS ||--o| TOTP_CREDENTIALS : enrols
 USERS ||--o{ RECOVERY_CODES : owns
 USERS o|--o{ PRIVACY_REQUESTS : requests
 USERS o|--o{ AUDIT_EVENTS : acts
 AUTH_TOKENS o|--o{ MAIL_OUTBOX : relates
 USERS ||--o{ SUBMISSIONS : retries
 USERS o|--o| INSTANCE_STATE : owns
```

## 3. Data dictionary

Notation: PK primary key, FK foreign key, UQ unique, ? nullable; otherwise NOT NULL. IDs UUID generated securely by application; timestamps timestamptz in UTC; created_at defaults to now(). Text lengths enforced by service and appropriate CHECK constraints. No plaintext passwords or tokens.

| Entity | Columns and types | Constraints / purpose |
|---|---|---|
| roles | id uuid PK; key text UQ; name text; hierarchy integer | hierarchy 0–100; reserved customer/owner keys immutable; fixed default roles seeded |
| permissions | key text PK; description text | stable permission catalogue |
| role_permissions | role_id uuid FK; permission_key text FK | composite PK; cascade only join rows on role removal |
| users | id uuid PK; role_id uuid FK; username text; email text; display_name text; password_hash text; state text; verified_at timestamptz?; created_at timestamptz; updated_at timestamptz | unique lower(username), lower(email); username excludes @; state active/suspended; role FK restrict; role_id defaults to reserved Customer role |
| instance_state | id smallint PK; owner_id uuid? FK users UQ; completed_at timestamptz?; setup_hash bytea?; setup_expires_at timestamptz?; registration_enabled boolean | id=1; completion requires owner and cleared setup secret; singleton seeded |
| departments | id uuid PK; name text; description text; created_at timestamptz; updated_at timestamptz | unique lower(name); restrict deletion with tickets |
| department_members | department_id uuid FK; user_id uuid FK; created_at timestamptz | composite PK; eligibility checked by service |
| tickets | id uuid PK; reference bigint generated identity UQ; creator_id uuid? FK users; department_id uuid FK; assignee_id uuid?; subject text; status text; created_at timestamptz; updated_at timestamptz; closed_at timestamptz? | status NOT NULL DEFAULT open; CHECK status in (open, closed, on_hold, in_progress, answered, client_reply); closed_at iff closed; composite FK (department_id,assignee_id) to membership; nullable assignee; creator null only after approved deletion |
| ticket_messages | id uuid PK; ticket_id uuid FK; author_id uuid? FK users; body text; created_at timestamptz | nonblank body; initial message inserted with ticket; author nullable after deletion |
| sessions | id uuid PK; user_id uuid FK; token_hash bytea UQ; created_at timestamptz; last_seen_at timestamptz; expires_at timestamptz; revoked_at timestamptz?; csrf_hash bytea | 32-byte token hash; expiry after creation; never store cookie value |
| auth_tokens | id uuid PK; user_id uuid FK; purpose text; token_hash bytea UQ; created_at timestamptz; expires_at timestamptz; consumed_at timestamptz?; attempts integer | purpose reset/verification/preauth; single-use atomic consumption; verification conditional on requirement approval |
| totp_credentials | user_id uuid PK FK; ciphertext bytea; nonce bytea; key_id text; confirmed_at timestamptz?; last_accepted_step bigint? | authenticated encryption; unique (key_id,nonce) within table; replay protection |
| recovery_codes | id uuid PK; user_id uuid FK; code_hash text; consumed_at timestamptz?; created_at timestamptz | single-use; proposed ordinary-user recovery only |
| rate_limits | bucket_key bytea PK; window_start timestamptz; count integer; expires_at timestamptz | keyed digest of canonical account/IP and action; atomic increment; nonnegative count |
| settings | id smallint PK; max_message_length integer; rate_limit_config jsonb; privacy_policy_url text?; privacy_policy_text text?; updated_at timestamptz | singleton id=1; validated bounds and JSON schema; URL or plain text, not both |
| smtp_config | id smallint PK; host text; port integer; tls_mode text; username text?; password_ciphertext bytea?; nonce bytea?; key_id text?; sender_email text; updated_at timestamptz | singleton; port 1–65535; mandatory TLS; encryption fields all present or all absent |
| privacy_requests | id uuid PK; subject_user_id uuid? FK users; handled_by uuid? FK users; kind text; status text; reason text?; created_at timestamptz; resolved_at timestamptz? | kind export/deletion; pending/in_review/completed/rejected; terminal state requires resolved_at |
| audit_events | id uuid PK; actor_id uuid? FK users; action text; target_type text; target_id uuid?; outcome text; metadata jsonb; created_at timestamptz | safe allowlisted metadata; no credentials or ticket bodies; append-only runtime |
| mail_outbox | id uuid PK; auth_token_id uuid? FK; ciphertext bytea?; nonce bytea?; key_id text?; status text; attempts integer; available_at timestamptz; lease_until timestamptz?; lease_id uuid?; expires_at timestamptz; created_at timestamptz; sent_at timestamptz?; error_code text? | pending/leased/sent/failed; encrypted payload; erase payload on terminal state; bounded retries |
| submissions | actor_id uuid FK; operation text; client_key uuid; request_hash bytea; resource_id uuid; created_at timestamptz; expires_at timestamptz | composite PK (actor_id,operation,client_key); atomic idempotency record; conflicting payload rejected |

The ERD omits standalone settings, SMTP and rate-limit entities for readability. All 20 entities are listed above. Optional custom roles use existing role tables; optional CAPTCHA, attachments, analytics and scheduled backups need later design. No tenant_id: one installation is one organisation.

## 4. Referential integrity and transactions

- Customer registration (implemented): the `RegisterCustomer` SQLC query inserts only id, username, email, display_name and password_hash. The `users.role_id` column defaults to the reserved Customer role (UUID `44444444-4444-4444-8444-444444444444`). The `opendesk_app` role has column-level user INSERT privileges that exclude role_id, state, verified_at and timestamps. The registration statement selects from the singleton instance state only when installation has completed and registration is enabled. No qualifying state row means no insertion; the service treats that outcome as registration disabled. Case-insensitive username/email unique indexes enforce concurrent conflicts. The guard applies to this public registration query, not all trusted internal user-creation queries, and evaluates the registration setting in the statement snapshot, not strict ordering against concurrent setting updates.
- Owner: partial unique index on users(role_id) for the fixed owner role ID (seeded constant). Deferred constraint trigger checks completed instance has exactly one owner matching instance_state.owner_id, active and holding reserved role; check on changes to users, roles and instance_state. Protect singleton and reserved roles against deletion; runtime cannot bypass triggers. Setup locks instance row and consumes setup secret with owner creation. Optional ownership transfer requires separate approved former-owner policy; not implemented in MVP.
- Role deletion (optional) reassigns users to Customer in same transaction before deleting role; immutable reserved roles and hierarchy checked in service and protected by database triggers. Role assignment checks actor and target hierarchy and permission subset; revoke affected sessions atomically. Sensitive user edits also require hierarchy checks.
- Ticket creation inserts ticket, initial message and submission record atomically. Lock ticket row before reply, close/reopen or assignment changes. First eligible support reply assigns only if unassigned; customer reply never assigns. Scope and membership checked inside transaction. Closed reply rejected until reopened. Composite FK prevents invalid department assignment; membership removal clears assignments before deleting membership, with audit; department transfer clears ineligible assignee before update. Department deletion restricted while tickets exist.
- User deletion: revoke credentials, delete sessions, tokens, TOTP, recovery codes, submissions and memberships; clear assignments. Ticket creator/author references SET NULL only under approved retention policy. Audit actor FK SET NULL requires controlled privacy-maintenance privilege, not ordinary runtime UPDATE. Privacy request references SET NULL; remove identifying metadata separately. No cascade from user or department to ticket history. Owner deletion prohibited. Ticket/message deletion only through explicit retention maintenance, not normal UI.
- Token consumption uses conditional UPDATE with expiry and consumed_at checks; TOTP step monotonic conditional update; password reset revokes sessions in same transaction. Outbox token FK SET NULL on token removal, but worker must cancel token-dependent messages before removal and never deliver expired/invalid tokens. Worker claims using FOR UPDATE SKIP LOCKED and lease ID; completion conditional on lease ID to prevent stale worker updates. SMTP duplicates remain possible.
- Lock order: instance/role policy guard where applicable, users in ID order, departments in ID order, membership, tickets in ID order, dependent records. Recheck permissions under locks; use transaction retries for deadlocks/serialization errors. Define exact locking protocol in implementation, including concurrent role changes.

## 5. Index plan

| Table | Index | Purpose |
|---|---|---|
| users | unique lower(username), unique lower(email); (role_id) | login, role membership |
| department_members | (user_id,department_id) | reverse membership lookup |
| tickets | (creator_id,updated_at DESC,id DESC); (department_id,status,updated_at DESC,id DESC); (assignee_id,status,updated_at DESC,id DESC); (updated_at DESC,id DESC) | scoped queues and keyset pagination |
| ticket_messages | (ticket_id,created_at,id) | stable conversation ordering |
| sessions | unique token_hash; (user_id); (expires_at) | authentication, revocation, cleanup |
| auth_tokens | unique token_hash; (user_id,purpose); (expires_at) | lookup and cleanup |
| recovery_codes | (user_id) | bounded code verification |
| rate_limits | (expires_at) | cleanup |
| privacy_requests | (status,created_at,id); (subject_user_id); (handled_by) | review queue and deletion |
| audit_events | (created_at,id); (actor_id,created_at); (target_type,target_id) | audit review and privacy maintenance |
| mail_outbox | (available_at,id) WHERE status='pending'; (lease_until) WHERE status='leased'; (auth_token_id); (expires_at) | worker polling and recovery |
| submissions | (expires_at) | cleanup |

PK/UQ indexes implicit; do not duplicate them. Add remaining FK indexes where query plans or deletion workloads justify. Optional search may use PostgreSQL full-text search later. Validate with EXPLAIN ANALYZE and realistic datasets; no performance claims yet.

## 6. Normalisation and security

Target third normal form: separate roles, permission catalogue, membership joins and messages; no repeated lists or stored analytics totals. Ticket updated_at and status are deliberate operational fields. JSONB restricted to validated configuration and allowlisted audit metadata. Parameterised sqlc queries; no dynamic SQL from user input. Separate migration/runtime/maintenance privileges. Encrypt recoverable secrets with AES-256-GCM, external key and key ID; nonce uniqueness across all uses of a key must be ensured by key separation per purpose or a global nonce allocation strategy, not just per-table constraints. Hash passwords with Argon2id and random opaque tokens with SHA-256; recovery codes require sufficient entropy and suitable hashing. Backups encrypted, TLS verified. Never log tokens, message content or credentials.

## 7. Retention and privacy proposals

| Data | Proposed handling |
|---|---|
| Sessions | 30-minute idle / 24-hour absolute expiry per architecture; purge expired/revoked within 7 days |
| Reset tokens | 30-minute expiry; purge consumed/expired within 24 hours after cancelling dependent mail |
| Verification/preauth | proposed 24 hours / 5 minutes respectively; purge within 24 hours of expiry |
| Outbox | erase encrypted payload on terminal outcome; retain safe diagnostics 30 days |
| Rate-limit buckets | purge after expiry within 24 hours |
| Submission records | 24-hour retry window; purge expired records |
| Application logs | proposed 30 days, configurable operational policy later |
| Audit, tickets, privacy records | operator-defined justified retention; no indefinite default assumed; release requires documented deletion procedure |
| Backups | proposed 30-day rotation, restricted access; reconcile deletion requests before restored service opens |

These are proposed operational defaults, not legal retention advice. Pseudonymised ticket text may still contain personal information: review/redact or delete when justified. Exports stream scoped JSON with third-party redaction, no public persistent URL. Keep a protected deletion reconciliation record outside restored database for the backup retention window, with minimal identifiers and controlled access; design exact format before release. Manual retention procedure mandatory; automated cleanup of ephemeral authentication/outbox data is operational hygiene, not scheduled backup UI.

## 8. Traceability and verification

| Area | Requirements | Tests |
|---|---|---|
| Identity and recovery | FR-001–003,005–009,057; NFR-001,005,007,030 | duplicate identities, singleton setup race, token replay, expiry, suspension |
| Roles and users | FR-015,017,019,020; NFR-006,032 | hierarchy, permission subset, scope denial, concurrent revocation |
| Tickets and departments | FR-026–030,033–035; NFR-014–015 | atomic creation, simultaneous first replies, cross-department FK, close/reply race |
| Settings and mail | FR-040,047,049,054; NFR-014,030 | SMTP outage, expired mail, lease recovery, encryption |
| Privacy and audit | FR-012,013,055; NFR-029–033 | export redaction, deletion, audit atomicity, no secrets |
| Operations | NFR-003,024,028,036–037 | clean migration, upgrade, restore, parameterised queries |

## 9. Migration sequence and handoff

1. Roles, permissions, users and singleton state; seed fixed role IDs and permission catalogue; install owner invariant.
2. Departments, memberships, tickets and messages.
3. Sessions, tokens, TOTP, recovery codes and rate limits.
4. Settings, SMTP, privacy requests, audit, outbox and submissions.
5. Indexes, privileges, constraints and integration fixtures; test clean install and upgrade.

Goose migrations and sqlc query implementation belong to development. No production DDL executed. Pending approval: password policy, mandatory owner TOTP, registration verification, ordinary recovery codes, agent reply wording, owner-only SMTP reconciliation, broader administrator closure, membership removal policy, retention defaults and deletion reconciliation. Ownership transfer remains optional and blocked on former-owner role decision. Exact permission catalogue, locking implementation, nonce strategy and privacy redaction require implementation review. Mermaid rendering and PostgreSQL constraints have not been tested.

### Six-state ticket lifecycle (mandatory MVP)

Allowed stored values: `open`, `closed`, `on_hold`, `in_progress`, `answered`, `client_reply`. New and reopened tickets become Open. A customer reply sets Client Reply; an eligible support reply in support capacity sets Answered, including when On Hold. Closed tickets must be reopened before replying. Authorised agents may manually change statuses within their permitted scope; customers may only close or reopen their own tickets. Reply insertion and status update are atomic under the ticket row lock. Status changes alone do not alter assignment. Set `closed_at` on closure and clear it on reopening.
