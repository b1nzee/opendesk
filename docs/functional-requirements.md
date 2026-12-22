# Functional Requirements
## 1. Authentication

| ID | Requirement |
|---|---|
| FR-001 | The system shall allow registered users to authenticate using their email address OR username and password. |
| FR-002 | The system shall require passwords containing at least one lowercase character, one uppercase character and one number, with a length of at least 8 and at most 128 Unicode code points. |
| FR-003 | The system shall allow two-factor authentication using TOTP. |
| FR-004 | The system shall allow two-factor authentication using security keys. |
| FR-005 | The system shall allow password resets via email verification. |
| FR-006 | The system shall allow users to create an account. |
| FR-007 | The system shall allow users to log out. |

## 2. User Management

| ID | Requirement |
|---|---|
| FR-008 | The system shall contain one Super Administrator which can't be managed by other users. |
| FR-009 | The system shall allow a Super Administrator account recovery to be performed via a command on the server. |
| FR-010 | The system shall allow users name, email and profile picture to be edited by themselves or a user with user management permission. |
| FR-011 | The system shall allow users to upload a profile picture. |
| FR-012 | The system shall allow administrators to export users data for data requests. |
| FR-013 | The system shall allow users to request account deletion. |
| FR-014 | The system shall allow users to update their email preferences. |
| FR-015 | The system shall allow administrators to create, suspend and manage users. |

## 3. Roles and Permissions

| ID | Requirement |
|---|---|
| FR-016 | The system shall allow custom roles to be created with a name and permissions assigned to it. |
| FR-017 | The system shall allow roles to be assigned to target users. |
| FR-018 | The system shall allow existing roles to be edited and deleted. |
| FR-019 | The system shall contain read-only and edit permissions for configuration, user management, ticket management and analytics. |
| FR-020 | The system shall ensure any set permissions are enforced. |

## 4. Ticket Management

| ID | Requirement |
|---|---|
| FR-021 | The system shall support ticket escalation to specific support users. |
| FR-022 | The system shall allow ratings to be selected by a customer user when a ticket is closed between 1 and 5 stars. |
| FR-023 | The system shall allow authorised support users to change ticket statuses and shall support Open, Closed, On Hold, In Progress, Answered and Client Reply. |
| FR-024 | The system shall allow support users to change the priority of a ticket. |
| FR-025 | The system shall allow support users to change the department of a ticket. |
| FR-026 | The system shall allow users to create tickets. |
| FR-027 | The system shall allow users to view their own tickets and support users to view tickets in their own assigned departments. |
| FR-028 | The system shall allow users to reply to their own tickets. |
| FR-029 | The system shall assign a ticket to a support user on the first support reply if the ticket currently has no assigned user. |
| FR-030 | The system shall allow users to close and re-open their own tickets. Support users can close and re-open their own assigned tickets. |
| FR-031 | The system shall allow support users to search and filter tickets in their own departments. |
| FR-032 | The system shall allow support users to transfer a ticket to someone else in their department or unassign themselves from the ticket. |
| FR-033 | The system shall only allow support users to access tickets they have permission to view. |

## 5. Department Management

| ID | Requirement |
|---|---|
| FR-034 | The system shall allow administrators to create departments with a name, description, and assign it to support users. |
| FR-035 | The system shall allow administrators to edit and delete existing departments. |

## 6. Notifications

| ID | Requirement |
|---|---|
| FR-036 | The system shall send email notifications to users when they receive a ticket reply. |
| FR-037 | The system shall send email notifications to users who open a ticket as an automated acknowledgement. |
| FR-038 | The system shall send email notifications to support users in the relevant department when a new ticket is open. |
| FR-039 | The system shall send email notifications to support users when a ticket has had no activity for a configurable amount of hours. |

## 7. Email Integration

| ID | Requirement |
|---|---|
| FR-040 | The system shall allow administrators to configure SMTP settings for automated email sending. 
| FR-041 | The system shall allow administrators to configure email templates. 

## 8. Analytics

| ID | Requirement |
|---|---|
| FR-042 | The system shall include a dashboard with support analytics using charts and numbers including support user performance and ticket performance. |
| FR-043 | The system shall monitor support performance including ratings and average response times. |
| FR-044 | The system shall monitor ticket performance including ticket department load and busiest hours of the day. |

## 9. System Administration

| ID | Requirement |
|---|---| 
| FR-045 | The system shall allow administrators to update the branding of the system. |
| FR-046 | The system shall allow administrators to enable a captcha system of their choice including Google ReCAPTCHA, Cloudflare Turnstile and hCaptcha. |
| FR-047 | The system shall allow administrators to configure spam protection including rate limits and message lengths. |
| FR-048 | The system shall allow administrators to block specific email domains and IP addresses. |
| FR-049 | The system shall allow the super administrator to perform an initial setup of the product including creating their own account. |
| FR-052 | The system shall allow administrators to configure scheduled database backups. |
| FR-053 | The system shall allow authorised administrators to restore database backups. |
| FR-054 | The system shall allow administrators to publish a customised privacy policy. |
| FR-055 | The system shall log any administrative actions in an audit log. |
| FR-056 | The system shall allow Super Administrator ownership transfer. |
| FR-057 | The system shall allow Super Administrator 2FA recovery. |

## 10. Accessibility

| ID | Requirement |
|---|---|
| FR-050 | The system shall allow users to switch between light and dark themes. |
| FR-051 | The system shall allow users to adjust their preferred text size. |
