# Minimum Viable Product (MVP)
## 1. MVP Overview
The first release of OpenDesk will provide the core functionality of a secure, accessible, open-source and self-hosted support ticket system, including:

- Creating and managing users.
- Creating and managing tickets.
- Creating and managing support departments.
- Assigning predefined roles and enforcing permissions.
- Providing secure authentication and account recovery.

This software is intended for small businesses with a low budget seeking a free support ticket system that can be installed and managed within their own server environment.

## 2. MVP Objectives
- Provide the ability to create and manage users securely.
- Provide the ability to create and manage support tickets throughout their lifecycle.
- Provide the ability to create and manage support departments.
- Provide the ability to assign predefined roles and enforce permissions.
- Provide a secure, reliable and accessible support ticket system.
- Provide a documented installation and configuration process for self-hosted deployments.

## 3. Requirement Prioritisation
Requirements have been prioritised using the MoSCoW prioritisation method:

- **Must Have:** Essential requirements that must be implemented and verified before the MVP can be released.
- **Should Have:** Important requirements that should be implemented if development time and resources permit.
- **Could Have:** Desirable requirements that may be implemented if sufficient development time and resources remain.
- **Won't Have:** Requirements that are explicitly excluded from the MVP and will be considered for future releases.

Must Have requirements form the committed scope of the MVP. Should Have and Could Have requirements are optional and shall not prevent the release of the MVP unless their absence compromises a mandatory requirement.

### 3.1 Functional Requirements

| ID | Requirement Summary | Priority | Justification |
|---|---|---|---|
| FR-001 | User authentication | Must | Users require access to their accounts. |
| FR-002 | Secure password | Must | Security should not be treated as optional. Password hashing alone does not prevent users from choosing easily guessed passwords. |
| FR-003 | 2FA TOTP | Must | 2FA should be available for extra account security, especially for support agents and administrators. |
| FR-004 | 2FA security key | Won't | 2FA will already be an option using TOTP. |
| FR-005 | Password reset | Must | Customers shouldn't permanently lose access to their accounts because they've forgotten their password. |
| FR-006 | Account creation | Must | Users need an account to manage tickets. |
| FR-007 | Logout | Must | Users should be able to log out at any time. |
| FR-008 | One Super Administrator | Must | This is necessary for setting up and managing the software. |
| FR-009 | Super Administrator recovery | Must | If a Super Administrator forgets their password, they need a secure way to reset it. |
| FR-010 | User editing | Should | Users should be able to update their information at any time. |
| FR-011 | Profile pictures | Could | This is a cosmetic enhancement. |
| FR-012 | Data export | Must | This supports compliance with GDPR and enables administrators to respond to personal data requests. |
| FR-013 | Request account deletion | Must | This supports compliance with GDPR and enables users to exercise their data protection rights where applicable. |
| FR-014 | Email preferences | Could | The software can function without this. |
| FR-015 | User management | Must | Administrators need the ability to suspend abusive or compromised accounts. |
| FR-016 | Custom roles | Could | The software has four default roles and can function without custom roles. |
| FR-017 | Role assignment | Must | This is needed for promoting users to staff. |
| FR-018 | Role editing and deleting | Could | The default roles still allow the software to operate normally. |
| FR-019 | Permissions | Must | This is needed to ensure access control is properly defined. |
| FR-020 | Permission enforcement | Must | This is needed to ensure access control is properly enforced. |
| FR-021 | Ticket escalation | Should | This is useful if a support user cannot resolve a ticket. |
| FR-022 | Customer ratings | Won't | This feature isn't needed for the software to operate. |
| FR-023 | Change ticket status | Should | Support users should be able to place tickets on hold. Basic open and closed statuses are mandatory under FR-030. |
| FR-024 | Change ticket priority | Won't | This feature isn't needed for the software to operate. |
| FR-025 | Change ticket department | Should | Support users should be able to change the department of a ticket. |
| FR-026 | Create tickets | Must | This is needed for core functionality. |
| FR-027 | View tickets | Must | This is needed for core functionality. |
| FR-028 | Ticket replies | Must | This is needed for core functionality. |
| FR-029 | Ticket assignment | Must | Assignment is needed for the approved functional requirements and access control rules. |
| FR-030 | Ticket closing and reopening | Must | This is needed for core functionality. |
| FR-031 | Search and filter tickets | Should | This is useful for finding previous support cases. |
| FR-032 | Ticket transfer | Could | Manual ticket transfers and unassignment are not essential for the initial ticket workflow. |
| FR-033 | Ticket access control | Must | Correct access control is needed for data protection and security reasons. |
| FR-034 | Create departments | Must | Departments are required by the approved functional requirements. |
| FR-035 | Manage departments | Must | Departments are required by the approved functional requirements and access control rules. |
| FR-036 | Ticket reply notifications | Could | The software can operate without email notifications, but users should know when to check for a reply. |
| FR-037 | Ticket open notifications | Won't | This is not needed for the software to operate. |
| FR-038 | New ticket notifications | Won't | Support users are expected to regularly check for new tickets and replies. The software can operate without a notification. |
| FR-039 | No activity notification | Won't | Support users are expected to regularly check for new tickets and replies. The software can operate without a notification. |
| FR-040 | SMTP configuration | Must | This is needed for the password reset function to work. |
| FR-041 | Email templates | Won't | The software can run with default templates. |
| FR-042 | Analytics dashboard | Won't | The software can run without analytics. |
| FR-043 | Support performance | Won't | The software can run without analytics. |
| FR-044 | Ticket performance | Won't | The software can run without analytics. |
| FR-045 | Change branding | Could | This is cosmetic and the software can run without it. |
| FR-046 | CAPTCHA | Should | The software can run without this, but CAPTCHA provides additional protection against automated spam. |
| FR-047 | Spam protection | Must | Basic message length restrictions and rate limiting should be mandatory. CAPTCHA and advanced spam prevention can remain optional. |
| FR-048 | Block emails and domains | Should | The software can operate without this, but it provides additional protection against spam and abusive users. |
| FR-049 | Initial setup | Must | This is needed to set up the software. |
| FR-050 | Change theme | Won't | This is cosmetic and the software can run without it. |
| FR-051 | Adjust text size | Could | Accessibility text sizing is covered in the non-functional requirements. |
| FR-052 | Configure backups | Could | The software can operate without automated backups, but it is useful to include disaster recovery options. |
| FR-053 | Restore backups | Could | The software can operate without a dedicated backup restoration interface, but it is useful to include disaster recovery options. Manual restoration procedures are mandatory. |
| FR-054 | Customise privacy policy | Must | Initially allow administrators to configure an external privacy policy link or provide a suitable privacy policy for their deployment. |
| FR-055 | Administrative audit logging | Must | Security-sensitive actions must be logged, including user updates, administrative ticket updates, suspensions, role changes, data exports, authentication attempts, password resets, Super Administrator recovery and ownership transfers where supported. |
| FR-056 | Super Administrator ownership transfer | Should | This does not affect core functionality, but should be available. |
| FR-057 | Super Administrator 2FA recovery | Must | The owner should not be permanently locked out of their account if they lose access to their two-factor authentication method. |

### 3.2 Non-Functional Requirements

| ID | Requirement Summary | Priority | Justification |
|---|---|---|---|
| NFR-001 | Hashed passwords | Must | A security feature required to protect stored user passwords. |
| NFR-002 | TLS encryption | Must | A secure HTTPS deployment must be documented and verified to protect sensitive data in transit. |
| NFR-003 | SQL injection protection | Must | A security feature required to protect the database against malicious queries. |
| NFR-004 | XSS protection | Must | A security feature required to protect users against malicious scripts. |
| NFR-005 | Rate limiting | Must | A security feature required to mitigate brute-force attacks. |
| NFR-006 | Access control | Must | A security feature required to prevent unauthorised access to protected resources and operations. |
| NFR-007 | Invalidate sessions | Must | A security feature required to prevent continued access following logout or account suspension. |
| NFR-009 | No high-severity vulnerabilities | Must | The software must not be released with known, exploitable critical or high-severity security vulnerabilities. |
| NFR-010 | Response time | Should | Performance should be considered during development, but the defined performance target can be refined and optimised later. |
| NFR-011 | Loading time | Should | Page loading performance should be considered during development, but further optimisation can be completed later. |
| NFR-012 | Support 100 concurrent users | Could | This can be scaled later. |
| NFR-013 | Support 100,000 tickets | Could | This can be scaled later. |
| NFR-014 | Preserve tickets | Must | This is needed for the core functionality to work reliably when external email services are unavailable. |
| NFR-015 | Data integrity | Must | This is needed for the core functionality to work reliably. |
| NFR-016 | Error handling | Must | Unexpected errors should be handled appropriately without exposing internal system information to users. |
| NFR-017 | Troubleshooting | Must | It should be easy to troubleshoot problems through application error logging. |
| NFR-018 | Accessibility standards | Must | Doing this from the start will save code refactoring later and ensure the software is accessible to users. |
| NFR-019 | Text sizing | Must | Doing this from the start will save code refactoring later and ensure users can resize text without losing functionality. |
| NFR-020 | Colour reliability | Must | Doing this from the start will save code refactoring later and ensure information is not communicated through colour alone. |
| NFR-021 | Keyboard navigation | Must | Doing this from the start will save code refactoring later and ensure functionality is accessible through keyboard navigation. |
| NFR-022 | Merge and test in main branch | Must | The source should be easy to maintain and changes should pass automated quality checks before being merged. |
| NFR-023 | 80% core business logic coverage | Should | The specific coverage target is not essential for core functionality, but automated testing should provide confidence in its reliability. |
| NFR-024 | Maintain documentation | Must | Users and developers need to know how to install, configure, use and maintain the software. |
| NFR-025 | Naming conventions and standards | Must | This should be done from the start to save refactoring later. |
| NFR-026 | Viewport widths | Must | Doing this from the start will save code refactoring later and ensure the software supports viewport widths from 320 pixels upwards. |
| NFR-027 | Supported browsers | Must | Google Chrome, Mozilla Firefox, Microsoft Edge and Safari should be supported on their two most recent major versions at the time of release. |
| NFR-028 | Linux documented installation process | Must | Users need to know how to install the software. |
| NFR-029 | Collect necessary data | Must | Data minimisation supports compliance with GDPR and the Data Protection Act. |
| NFR-030 | Data encryption | Must | Recoverable sensitive secrets must be protected through encryption at rest, whilst passwords must be securely hashed. |
| NFR-031 | No sensitive logs | Must | Sensitive credentials and authentication secrets must not be exposed through application or audit logs. |
| NFR-032 | Permission safety | Must | A security feature required to prevent unauthorised access to personal information. |
| NFR-033 | Data retention | Must | A manual retention and deletion procedure must be documented. Automated configurable retention periods may be introduced in a future release. |
| NFR-034 | Recovery Point Objective (RPO) | Won't | The specific recovery point objective is not required for the initial release. Manual backup procedures will still be provided. |
| NFR-035 | Recovery Time Objective (RTO) | Won't | The specific recovery time objective is not required for the initial release. Manual recovery procedures will still be provided. |
| NFR-036 | Backup integrity | Must | A dedicated backup management interface is not required immediately. However, backup restoration must be successfully tested before release. |
| NFR-037 | Backup documentation | Must | Documented backup and recovery procedures are important for data integrity and disaster recovery. |

## 4. In Scope
### 4.1 Committed MVP Scope
The following functionality and quality requirements are included within the committed scope of the MVP:

#### User Management
- Creating and managing users.
- User authentication and logout.
- Secure password requirements and password storage.
- TOTP two-factor authentication.
- Password reset and account recovery.
- User suspension and session invalidation.
- Super Administrator password and two-factor authentication recovery.

#### Roles and Permissions
- Providing the four predefined roles: Super Administrator, Administrator, Support Agent and Customer.
- Assignment of predefined roles.
- Enforcement of role-based permissions.
- Server-side access control.
- Department-based ticket access restrictions.
- Protection against unauthorised privilege escalation.

#### Ticket Management
- Creating and viewing tickets.
- Replying to tickets.
- Automatic assignment of tickets to support agents.
- Closing and reopening tickets.
- Creating and managing support departments.
- Assigning support agents to departments.
- Basic spam protection and message length restrictions.

#### Email Configuration
- SMTP configuration.
- Password reset email delivery.
- Default email templates for mandatory email functionality.
- Preservation of successfully submitted tickets when external email delivery services are unavailable.

#### Security and Privacy
- Secure initial software setup.
- Protection against SQL injection and cross-site scripting attacks.
- Authentication rate limiting.
- Encryption of sensitive data in transit.
- Encryption of recoverable sensitive secrets at rest.
- Administrative and security-related audit logging.
- User data export.
- Account deletion requests.
- Configurable privacy policy information.
- Documented manual data retention and deletion procedures.

#### Accessibility and Compatibility
- WCAG 2.2 Level AA accessibility compliance.
- Keyboard navigation.
- Browser text resizing up to 200%.
- Information and status indicators that do not rely solely on colour.
- Responsive layouts supporting viewport widths from 320 pixels upwards.
- Support for the two most recent major versions of Google Chrome, Mozilla Firefox, Microsoft Edge and Safari at the time of release.

#### Reliability and Maintainability
- Application error handling and logging.
- Protection of committed data during unexpected application shutdowns.
- Automated testing, linting and type-checking.
- Continuous integration checks.
- Consistent coding standards and naming conventions.
- Documented manual database backup and recovery procedures.
- Successful verification of database backup restoration.

#### Deployment and Documentation
- Self-hosted deployment within a Linux-based server environment.
- Documented installation and configuration procedures.
- Documented and verified HTTPS deployment.
- User and administrator documentation.
- Developer documentation.

### 4.2 Optional MVP Scope
The following functionality may be included within the MVP if sufficient development time and resources are available after all mandatory requirements have been satisfied:

- User profile editing and profile pictures.
- Email notification preferences.
- Custom role creation, editing and deletion.
- Ticket escalation.
- Additional ticket statuses.
- Changing ticket departments.
- Searching and filtering tickets.
- Manual ticket transfers and unassignment.
- Ticket reply email notifications.
- Custom branding.
- CAPTCHA integration.
- Blocking email addresses, domains and IP addresses.
- Dedicated text-size adjustment settings.
- Automated backup configuration.
- A dedicated backup restoration interface.
- Super Administrator ownership transfer.
- Defined API response time and page loading time targets.
- Support for 100 concurrent active users.
- Support for 100,000 stored tickets.
- A minimum automated unit test line coverage of 80% for core business logic.

Should Have requirements shall be prioritised over Could Have requirements when determining which optional features can be included.

Optional functionality shall not be implemented at the expense of mandatory security, accessibility, reliability or maintainability requirements.

## 5. Out of Scope
The following functionality is explicitly excluded from the MVP and shall be considered for future releases:

- Security key-based two-factor authentication.
- Customer satisfaction ratings.
- Ticket priority management.
- Ticket creation acknowledgement emails.
- New ticket email notifications for support agents.
- Ticket inactivity email notifications.
- Customisable email templates.
- Analytics dashboards.
- Support agent performance analytics.
- Ticket and department performance analytics.
- Light and dark theme switching.
- Guaranteed Recovery Point Objective (RPO) of 24 hours.
- Guaranteed Recovery Time Objective (RTO) of 2 hours.

Automated configurable data retention periods may also be deferred, provided the mandatory manual retention and deletion procedures have been documented.

Requirements classified as Should Have or Could Have that are not implemented within the MVP shall remain within the project backlog for consideration in future releases.

## 6. Dependencies
The following table identifies significant dependencies between requirements. Dependent functionality must not be considered complete until its prerequisite requirements have been implemented and verified.

| Requirement | Depends On | Justification |
|---|---|---|
| FR-001 | FR-006 | Standard users require an existing account before they can authenticate. |
| FR-003 | FR-001 | Two-factor authentication extends the existing authentication process. |
| FR-005 | FR-040 | Password reset emails require a configured SMTP service. |
| FR-008 | FR-049 | The Super Administrator account must be created during the initial software setup. |
| FR-017 | FR-019, FR-020 | Role assignment requires defined permissions and enforcement to prevent unauthorised privilege escalation. |
| FR-026 | FR-001, FR-034 | Users must be authenticated and a support department must exist before a ticket can be created. |
| FR-027 | FR-033 | Ticket visibility must be restricted according to the user's permissions and department membership. |
| FR-028 | FR-026, FR-033 | A ticket must exist and the user must have the appropriate access before submitting a reply. |
| FR-029 | FR-028, FR-035 | Automatic ticket assignment requires an authorised support agent to reply to an unassigned ticket within their permitted department. |
| FR-030 | FR-029, FR-033 | Support agents must satisfy the ticket assignment and access control requirements before closing or reopening tickets. |
| FR-033 | FR-019, FR-020, FR-035 | Ticket access control relies on defined permissions, server-side enforcement and department membership. |
| FR-056 | FR-003, FR-008, FR-055 | Super Administrator ownership transfer requires an existing Super Administrator, two-factor authentication and administrative audit logging. |
| FR-057 | FR-003, FR-008, FR-055 | Super Administrator two-factor authentication recovery requires an existing Super Administrator account and must be recorded in the administrative audit log. |
| NFR-036 | NFR-037 | Backup restoration must be successfully verified using the documented backup and recovery procedures. |

All dependencies associated with mandatory MVP functionality must be satisfied before release.

Optional functionality shall only be included where its dependencies have also been satisfied.

Where an optional requirement introduces additional dependencies, these dependencies must be evaluated before the requirement is included within the MVP.

## 7. Release Criteria
The MVP shall only be considered ready for public release once all of the following criteria have been satisfied:

- [ ] All Must Have functional requirements have been implemented, tested and verified.
- [ ] All Must Have non-functional requirements have been satisfied and verified.
- [ ] All automated tests, linting checks and type-checking checks pass within the continuous integration pipeline.
- [ ] No known, exploitable critical or high-severity security vulnerabilities remain unresolved.
- [ ] Authentication, account recovery, role-based permissions and ticket access controls have been tested against both authorised and unauthorised actions.
- [ ] The complete ticket lifecycle, including creation, replies, assignment, closure and reopening, has been successfully tested.
- [ ] Accessibility requirements have been verified through automated and manual accessibility testing.
- [ ] The application has been successfully installed and configured within a clean Linux-based server environment using the documented installation procedures, including HTTPS and SMTP configuration.
- [ ] Database backup and restoration procedures have been successfully tested without compromising data integrity.
- [ ] All installation, configuration, usage, privacy, data retention and developer documentation is complete and up to date.
- [ ] The application has been tested across the supported browsers and viewport widths defined within the non-functional requirements.
- [ ] Any optional functionality included within the MVP has been implemented, tested and verified against its applicable requirements.
- [ ] Any outstanding Should Have, Could Have and Won't Have requirements have been documented within the project backlog for consideration in future releases.

Failure to satisfy any mandatory release criterion shall prevent the MVP from being approved for public release.

Unimplemented optional requirements shall not prevent release, provided their absence does not compromise mandatory functionality, security, accessibility, reliability or maintainability.
