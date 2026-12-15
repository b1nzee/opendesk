# OpenDesk — User Journeys

**Issue:** #9  
**Status:** Accepted  
**Scope:** MVP  
**Date:** 2026-12-15

## 1. Purpose

Define the principal user interactions, successful outcomes, alternative paths and failure states before wireframing. These journeys describe behaviour rather than final page layouts or API contracts.

Sources: [Functional requirements](../functional-requirements.md), [Roles and permissions](../roles-and-permissions.md), [MVP scope](../mvp-scope.md), [Non-functional requirements](../non-functional-requirements.md). The MVP prioritisation determines which features are committed; the permission matrix determines who may perform them.

## 2. Personas

| Persona | Objective | Access boundary |
|---|---|---|
| Customer | Obtain assistance and manage personal support requests | Own tickets only |
| Support Agent | Resolve requests efficiently | Own tickets and assigned departments; closure of support tickets assigned to self unless broader authority is explicitly granted |
| Administrator | Manage users, departments and support operations | All tickets; permitted administrative operations; role hierarchy restrictions |
| Super Administrator | Install, secure and maintain the instance | System ownership; protected account; exactly one owner after setup |
| Server operator | Deploy, recover and maintain the installation | Authorised operating-system access; not an additional application role |

All four application roles may use the personal ticket workflow. Personas are illustrative, not user research findings.

## 3. Shared interaction rules

- Every protected operation requires server-side authentication, action permission and resource scope checks. Hidden navigation is not an access control mechanism.
- Denied requests must not reveal protected data. Expired sessions require authentication; suspended users cannot continue using existing sessions.
- Forms provide accessible labels, keyboard operation, field errors and a clear submission outcome. Preserve non-sensitive input on recoverable errors; never repopulate passwords or recovery secrets.
- Provide loading, empty, error and success states. Prevent accidental duplicate submissions and confirm destructive operations.
- Ticket messages are rendered safely as text; no arbitrary HTML execution. Status is communicated through text, not colour alone.
- Security-sensitive actions are audited without credentials, tokens or secret values. Unexpected errors expose no internal details.
- Support 320px viewports, 200% text resizing and WCAG 2.2 AA; verify manually as well as with automated checks.

## 4. Installation and initial setup (UJ-01)

**Actor:** Server operator / prospective Super Administrator. **Priority:** Must. **Trace:** FR-008, 040, 047, 049, 054, 055; NFR-002, 028, 030.

**Entry:** Clean Linux deployment with database and HTTPS configured. **Outcome:** Exactly one owner, setup locked, instance ready for customer use.

```mermaid
flowchart TD
 A[Deploy instance] --> B{Already initialised?}
 B -- Yes --> C[Normal sign-in]
 B -- No --> D[Verify authorised setup access]
 D --> E{Authorised?}
 E -- No --> F[Deny setup]
 E -- Yes --> G[Create owner and configure instance]
 G --> H[Configure SMTP and privacy information]
 H --> I{Configuration valid?}
 I -- No --> H
 I -- Yes --> J[Complete setup atomically and lock setup]
 J --> C
```

Proposed safeguard: one-time server-provisioned setup secret, never an unrestricted public first-visitor wizard. SMTP failure is reported and configuration can be retried; public readiness requires working password recovery. Owner creation must resist concurrent setup attempts. Do not allow a second owner after initialisation.

## 5. Authentication and account journeys

### UJ-02 — Registration (Must)
**Actor:** Visitor. **Trace:** FR-002, 006, 047, 054; NFR-001, 005, 029.

```mermaid
flowchart TD
 A[Open registration] --> B[Read privacy information and enter account details]
 B --> C{Valid and permitted?}
 C -- No --> D[Show safe validation feedback]
 D --> B
 C -- Yes --> E[Create Customer account]
 E --> F[Proceed to sign-in]
```

Duplicate identifiers, invalid passwords and rate limits produce safe feedback without exposing unnecessary account information. Public registration cannot select a privileged role. Email verification policy remains a design decision, not an approved mandatory requirement.

### UJ-03 — Sign-in and logout (Must)
**Actor:** All roles. **Trace:** FR-001, 003, 007, 055; NFR-005, 007.

```mermaid
flowchart TD
 A[Enter email or username and password] --> B{Credentials valid and account active?}
 B -- No --> C[Generic failure or rate-limit feedback]
 B -- Yes --> D{TOTP enabled?}
 D -- Yes --> E[Enter TOTP code]
 E --> F{Valid challenge?}
 F -- No --> G[Retry within limits or restart sign-in]
 G --> E
 F -- Yes --> H[Create authenticated session]
 D -- No --> H
 H --> I[Open authorised home page]
 I --> J[Logout]
 J --> K[Invalidate session and return to sign-in]
```

No fully authenticated session before required second factor succeeds. Suspension invalidates sessions. A session expiring during a protected action requires reauthentication and safe retry, not automatic replay of destructive actions.

### UJ-04 — TOTP enrolment (Must)
**Actor:** Authenticated user. **Trace:** FR-003, 055; NFR-030, 031.

```mermaid
flowchart TD
 A[Open account security] --> B[Reauthenticate]
 B --> C[Display enrolment secret securely]
 C --> D[Enter authenticator code]
 D --> E{Valid?}
 E -- No --> D
 E -- Yes --> F[Enable TOTP and audit change]
```

Cancellation leaves the previous security configuration unchanged. Proposed: require existing second factor for disabling or replacing TOTP where available. Ordinary-user lost-factor recovery and mandatory owner TOTP policy need separate approval; password reset must not silently bypass TOTP.

### UJ-05 — Password recovery (Must)
**Actor:** Registered user other than protected owner recovery path. **Trace:** FR-002, 005, 055, 040; NFR-001, 005, 007, 031.

```mermaid
flowchart TD
 A[Request password reset] --> B[Return generic acknowledgement]
 B --> C{Eligible account and delivery available?}
 C -- No --> D[No disclosure of account existence]
 C -- Yes --> E[Send expiring single-use reset link]
 E --> F{Token valid and unused?}
 F -- No --> G[Request new link]
 F -- Yes --> H[Enter new password]
 H --> I{Password valid?}
 I -- No --> H
 I -- Yes --> J[Update password and revoke sessions]
 J --> K[Sign in with required factors]
```

Proposed: owner recovery uses the protected server procedure; ordinary reset must not remove TOTP. SMTP failures are logged safely and users can retry later. Reset tokens are never logged.

## 6. Customer journeys

### UJ-06 — Create and view ticket (Must)
**Trace:** FR-026, 027, 033, 034, 047; NFR-014, 015.

```mermaid
flowchart TD
 A[Open My tickets] --> B[Create ticket]
 B --> C[Select available department and enter subject and message]
 C --> D{Valid and authorised?}
 D -- No --> E[Show validation or access error]
 E --> C
 D -- Yes --> F[Commit ticket and initial message]
 F --> G[Show ticket reference and conversation]
 G --> H[Return to My tickets]
```

If no departments are available, show an unavailable state rather than accepting an invalid ticket. If persistence fails, do not show success. Email failure must not undo a committed ticket. Empty ticket lists offer a create action. Attempts to access another customer's ticket are denied.

### UJ-07 — Reply, close and reopen (Must)
**Trace:** FR-027, 028, 030, 033, 047.

```mermaid
flowchart TD
 A[Open own ticket] --> B{Ownership and access valid?}
 B -- No --> C[Deny access]
 B -- Yes --> D{Ticket state}
 D -- Open --> E[Reply or close]
 D -- Closed --> F[Reopen]
 E --> G[Validate action and persist]
 F --> G
 G --> H{Successful?}
 H -- Yes --> I[Refresh conversation and status]
 H -- No --> J[Show error and refresh if stale]
```

Closed tickets are read-only until reopened. Closing requires confirmation. Invalid or stale state changes are rejected; the latest state is shown. Optional reply notifications do not block successful persistence.

### UJ-08 — Request account deletion (Must)
**Trace:** FR-013, 055; NFR-029, 032, 033.

User opens privacy/account settings, reviews the consequences, confirms the request after reauthentication, and receives acknowledgement. Duplicate pending requests are handled without duplication. An authorised administrator reviews the request under the documented retention procedure; submission does not promise immediate deletion. The protected owner cannot request deletion while holding ownership. The precise request lifecycle and retention exceptions require architecture/data-design approval.

## 7. Support Agent journeys

### UJ-09 — Department queue and first reply (Must)
**Trace:** FR-027, 028, 029, 033, 035, 047; NFR-006, 015.

```mermaid
flowchart TD
 A[Open support queue] --> B[Load authorised department tickets]
 B --> C[Select ticket]
 C --> D{Action and scope permitted?}
 D -- No --> E[Deny access]
 D -- Yes --> F[Compose reply]
 F --> G{Valid open ticket and reply?}
 G -- No --> H[Show error or refresh state]
 G -- Yes --> I[Transaction: insert reply and assign if unassigned]
 I --> J{Commit successful?}
 J -- No --> H
 J -- Yes --> K[Show reply and current assignee]
```

No assigned departments produces an empty queue with guidance to contact an administrator. Department membership is rechecked at submission. Concurrent first replies must not overwrite the first successful assignment. Existing assignments remain unchanged. The role matrix permits authorised replies within scope; FR-028 does not explicitly describe agent replies, so clarification is required before implementation.

### UJ-10 — Resolve or reopen assigned ticket (Must)
**Trace:** FR-030, 033.

Agent opens a ticket, chooses close or reopen, confirms where appropriate, and the server checks action permission, department scope and assignment to self (or explicitly granted broader authority). On success, the updated status is shown. If the ticket belongs to another agent without broader authority, deny the operation. A changed assignment or status requires refreshing the ticket.

### UJ-11 — Additional support actions (Optional)
**Trace:** FR-021, 023, 025, 031 (Should); FR-032 (Could).

Search/filter within authorised scope; escalate to eligible support users; change department; transfer to an eligible agent within the department or unassign self. Each action rechecks scope, permissions and target eligibility, records applicable audit events and refreshes the queue. Department changes must not leave an ineligible assignee; exact reassignment policy remains open. Do not expose unfinished optional actions in the MVP.

## 8. Administrator journeys

### UJ-12 — Manage users and assign roles (Must)
**Trace:** FR-015, 017, 019, 020, 055; NFR-006, 007.

```mermaid
flowchart TD
 A[Open user management] --> B[Create or select user]
 B --> C[Choose permitted action]
 C --> D{Permission and hierarchy valid?}
 D -- No --> E[Deny and explain restriction safely]
 D -- Yes --> F[Validate input and confirm sensitive change]
 F --> G[Persist change and audit]
 G --> H[Revoke affected sessions when required]
 H --> I[Show updated user]
```

Role assignment cannot target self, equal/higher roles or users, or grant permissions the actor lacks. Administrator cannot manage the protected owner. Suspension revokes sessions. Proposed: apply hierarchy checks to all sensitive user-management operations, including credential and email changes, to prevent indirect privilege escalation; obtain approval before implementation.

### UJ-13 — Manage departments (Must)
**Trace:** FR-034, 035, 055.

Administrator opens departments, creates or edits name/description and eligible support membership, validates and saves. Deletion requires confirmation and a safe dependency check. Proposed: reject deletion of departments referenced by tickets until an approved migration/archive policy exists. Membership removal immediately affects subsequent protected requests. Invalid or conflicting changes leave existing data intact.

### UJ-14 — Oversee tickets (Must)
**Trace:** FR-019, 020, 027–030, 033, 055.

Administrator opens the all-ticket queue, selects a ticket, and performs only actions permitted by the role and applicable assignment rules. Successful administrative changes are audited. All-ticket visibility alone does not automatically grant every action. Whether default administrators have broader close/reopen authority must be explicitly resolved in the permission specification.

### UJ-15 — Export personal data and handle deletion requests (Must)
**Trace:** FR-012, 013, 055; NFR-029, 032, 033.

```mermaid
flowchart TD
 A[Open authorised privacy workflow] --> B[Select verified request and user]
 B --> C{Permission and request valid?}
 C -- No --> D[Deny or request clarification]
 C -- Yes --> E{Request type}
 E -- Export --> F[Prepare scoped export]
 E -- Deletion --> G[Review retention obligations and protected account rules]
 G --> H[Apply approved manual procedure]
 F --> I[Record audit event and deliver securely]
 H --> J[Record outcome and communicate decision]
```

Exports exclude credentials, authentication secrets and unrelated personal data. Failed exports do not expose partial data. Deletion is subject to retention and legal obligations; no automatic blanket deletion. Exact export format and manual request handling are deferred to architecture.

### UJ-16 — Configure spam protection and privacy information (Must)
**Trace:** FR-047, 054, 055.

Authorised administrator opens configuration, adjusts permitted rate limits/message lengths or privacy information, validates and saves. Reject unsafe or invalid values; preserve previous configuration on failure. Proposed: support an external HTTPS privacy-policy link for MVP, with safe URL validation. CAPTCHA and IP/domain blocking are optional under FR-046 and 048; CAPTCHA configuration is owner-only under the permission matrix.

## 9. Super Administrator journeys

### UJ-17 — Configure SMTP (Must)
**Trace:** FR-040, 005, 055; NFR-002, 014, 030, 031.

```mermaid
flowchart TD
 A[Open owner SMTP settings] --> B[Enter connection and authentication settings]
 B --> C[Validate and test connection]
 C --> D{Test successful?}
 D -- No --> E[Show sanitised error and retain prior settings]
 E --> B
 D -- Yes --> F[Save encrypted credentials and audit]
 F --> G[Show configuration success]
```

SMTP is owner-only under the permission matrix despite broader wording in FR-040. Never return stored passwords to the browser. Proposed: require encrypted SMTP transport and validate certificates. Email delivery failures remain separate from ticket persistence.

### UJ-18 — Owner password or TOTP recovery (Must)
**Actor:** Authorised server operator. **Trace:** FR-008, 009, 057, 055; NFR-007, 031.

```mermaid
flowchart TD
 A[Access authorised server console] --> B[Invoke documented recovery command]
 B --> C{Recovery prerequisites satisfied?}
 C -- No --> D[Abort without changes]
 C -- Yes --> E[Confirm intended recovery operation]
 E --> F[Reset password or recover TOTP securely]
 F --> G[Revoke sessions and audit without secrets]
 G --> H[Owner signs in and completes required security setup]
```

No public owner bypass endpoint. Avoid passing secrets in command arguments or shell history. Exact recovery mechanism and re-enrolment restrictions require security design approval. Recovery cannot create a second owner or alter ownership.

### UJ-19 — Ownership transfer (Should)
**Trace:** FR-056, 003, 008, 055.

Owner selects an eligible target, reauthenticates, completes TOTP challenge, reviews consequences and confirms. A single transaction removes old ownership and grants new ownership; failures roll back completely. Revoke affected sessions and audit the transfer. Exactly one owner remains. Previous owner's replacement role and target eligibility are unresolved; do not implement until approved.

### UJ-20 — Backup and restoration (Manual Must; UI Could)
**Actor:** Authorised server operator; owner for optional UI. **Trace:** FR-052, 053; NFR-036, 037.

Operator follows documented backup procedure, protects backup files and encryption-key recovery material, verifies backup completion and tests restoration in an isolated environment. For production recovery, confirm target, protect current data, restrict application writes, restore and verify integrity before reopening service. Failed verification prevents declaring recovery successful. Scheduled backups and web restoration UI are optional; RPO/RTO guarantees are outside MVP.

## 10. Navigation and wireframe handoff

| Area | Principal screens | Journeys |
|---|---|---|
| Public | Setup, sign-in, registration, reset request, reset form, privacy information | 01–05 |
| Shared account | Account security, privacy/deletion request | 04, 08 |
| Customer | My tickets, new ticket, ticket conversation | 06–07 |
| Support | Department queue, ticket conversation | 09–11 |
| Administration | Users, user detail, departments, all tickets, privacy requests/export, spam and privacy settings | 12–16 |
| Ownership | SMTP settings; optional ownership transfer | 17, 19 |
| Operations | Server documentation and recovery commands, not mandatory web screens | 18, 20 |

Provide responsive desktop/mobile layouts and loading, empty, validation, permission-denied, session-expired, service-unavailable and success states. Role-specific navigation may share components; server checks remain mandatory. No analytics, ratings, priority management or theme switching in MVP.

## 11. Open decisions and requirement clarifications

| ID | Decision required | Resolve before |
|---|---|---|
| JD-01 | Approve explicit agent replies in FR-028 and default administrator close/reopen scope | Architecture and ticket implementation |
| JD-02 | Confirm owner-only SMTP and protected owner recovery versus general password reset wording | Authentication/configuration design |
| JD-03 | Approve one-time setup secret, public registration/email verification policy, TOTP enrolment and ordinary-user recovery policy | Authentication design |
| JD-04 | Confirm hierarchy checks for all sensitive user changes and session revocation on role changes | RBAC design |
| JD-05 | Approve closed-ticket reply policy, department deletion and reassignment rules | Database design |
| JD-06 | Define privacy request lifecycle, export format, retention and deletion handling | Database/privacy design |
| JD-07 | Define ownership transfer eligibility and previous owner role | Optional feature implementation |
| JD-08 | Confirm password policy against current security guidance; do not silently change FR-002 | Authentication design |

These are proposed safeguards or unresolved details, not changes to the approved requirements baseline. Optional profile editing, custom roles, notification preferences, branding and dedicated text-size controls are deferred from detailed MVP wireframes unless explicitly selected. Optional backup UI is likewise deferred.

## 12. Review checklist

- [x] Four predefined roles and server operator distinguished.
- [x] Mandatory MVP journeys and optional scope identified.
- [x] Principal successful and failure paths documented.
- [x] Requirement references and access boundaries recorded.
- [x] Wireframe handoff and accessibility states identified.
- [x] Unresolved decisions explicitly recorded.
- [x] Stakeholder approval obtained.
- [x] Mermaid rendering verified on GitHub.

No implementation, security testing or usability testing has been performed by this document. Approval establishes a design baseline, not proof of compliance.

### Six-state ticket lifecycle (mandatory MVP)

Allowed stored values: `open`, `closed`, `on_hold`, `in_progress`, `answered`, `client_reply`. New and reopened tickets become Open. A customer reply sets Client Reply; an eligible support reply in support capacity sets Answered, including when On Hold. Closed tickets must be reopened before replying. Authorised agents may manually change statuses within their permitted scope; customers may only close or reopen their own tickets. Reply insertion and status update are atomic under the ticket row lock. Status changes alone do not alter assignment. Set `closed_at` on closure and clear it on reopening.
