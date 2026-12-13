# Non-Functional Requirements
## 1. Security

| ID | Requirement |
|---|---|
| NFR-001 | Passwords shall be stored using a secure, salted, adaptive hashing algorithm. |
| NFR-002 | All network communications containing sensitive data shall be encrypted in transit. |
| NFR-003 | Database queries shall be protected against SQL injection. |
| NFR-004 | The system shall protect against cross-site scripting attacks. |
| NFR-005 | Authentication endpoints shall enforce rate limiting to mitigate brute-force attacks. |
| NFR-006 | The system shall enforce access control on the server side for all protected resources and operations. |
| NFR-007 | The system shall invalidate authentication sessions upon logout and account suspension. |
| NFR-009 | The system shall not be released with known, exploitable critical or high-severity security vulnerabilities. |

## 2. Performance 

| ID | Requirement |
|---|---|
| NFR-010 | The system shall respond to at least 95% of standard API requests within 500 milliseconds under defined normal operating conditions. |
| NFR-011 | The system shall load its primary pages within 3 seconds under defined normal operating conditions. |

## 3. Scalability 

| ID | Requirement |
|---|---|
| NFR-012 | The system shall support at least 100 concurrent active users whilst maintaining its defined performance requirements. |
| NFR-013 | The system shall support at least 100,000 stored tickets whilst maintaining its defined ticket retrieval performance requirements. |

## 4. Reliability 

| ID | Requirement |
|---|---|
| NFR-014 | The system shall preserve successfully submitted tickets when external email delivery services are unavailable. |
| NFR-015 | The system shall maintain the integrity of committed data during unexpected application shutdowns. |
| NFR-016 | The system shall handle unexpected errors without exposing internal system information to users. |
| NFR-017 | The system shall record application errors to assist administrators with troubleshooting. |

## 5. Accessibility 

| ID | Requirement |
|---|---|
| NFR-018 | The system shall conform to WCAG 2.2 Level AA accessibility standards. |
| NFR-019 | The system shall support text resizing up to 200% without loss of content or functionality. |
| NFR-020 | The system shall not rely solely on colour to communicate information, actions or status. |
| NFR-021 | All interactive functionality shall be accessible through keyboard navigation. |

## 6. Maintainability 

| ID | Requirement |
|---|---|
| NFR-022 | All changes merged into the main branch shall pass automated tests, linting and type-checking checks. |
| NFR-023 | The system shall maintain a minimum automated unit test line coverage of 80% for core business logic. |
| NFR-024 | The project shall maintain up-to-date installation, configuration and developer documentation. |
| NFR-025 | The project shall follow consistent, documented coding standards and naming conventions. |

## 7. Compatibility 

| ID | Requirement |
|---|---|
| NFR-026 | The system shall support viewport widths from 320 pixels upwards without unintended horizontal scrolling. |
| NFR-027 | The system shall support the two most recent major versions of Google Chrome, Mozilla Firefox, Microsoft Edge and Safari at the time of release. |
| NFR-028 | The system shall support deployment on Linux-based server environments through a documented installation process. |

## 8. Privacy

| ID | Requirement |
|---|---|
| NFR-029 | The system shall only collect personal information necessary for its documented functionality. |
| NFR-030 | Stored credentials, authentication secrets and other recoverable sensitive secrets shall be encrypted at rest, excluding passwords which shall be hashed. |
| NFR-031 | Application logs shall not contain passwords, authentication tokens or unencrypted credentials. | 
| NFR-032 | Personal information shall only be accessible to users with the appropriate permissions. |
| NFR-033 | The system shall allow a documented manual retention procedure and optionally support configurable retention periods for IP addresses and application logs. |

## 9. Recoverability 

| ID | Requirement |
|---|---|
| NFR-034 | The system shall support a Recovery Point Objective (RPO) of 24 hours when scheduled backups are correctly configured. |
| NFR-035 | The system shall support a Recovery Time Objective (RTO) of 2 hours within a defined reference deployment environment. |
| NFR-036 | Database backups shall be restorable without compromising data integrity with a restoration test before release. |
| NFR-037 | The project shall provide documented procedures for performing backups and recovering from data loss. |
