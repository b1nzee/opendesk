# OpenDesk — UI wireframes
**Issue:** #10  
**Status:** Approved  
**Scope:** committed MVP

## 1. Basis and layout
Based on [accepted user journeys](../user-journeys.md), especially section 10. These grayscale sketches describe structure, not final styling. Desktop uses a sidebar; mobile uses a collapsible navigation menu. Public pages use a focused form layout. All application roles retain personal ticket and account access. Admin/Owner screens require the relevant permission; the owner inherits administrative navigation. No analytics or priority management in MVP.

## 2. Screen catalogue

| ID | Screen | Audience | Journey |
|---|---|---|---|
| WF-01 | [Initial setup](#01-initial-setup) | Public | UJ-01 |
| WF-02 | [Sign in](#02-sign-in) | Public | UJ-03 |
| WF-03 | [Register](#03-register) | Public | UJ-02 |
| WF-04 | [Two-factor challenge](#04-two-factor-challenge) | Public | UJ-03 |
| WF-05 | [Password reset request](#05-password-reset-request) | Public | UJ-05 |
| WF-06 | [Set new password](#06-set-new-password) | Public | UJ-05 |
| WF-07 | [My tickets](#07-my-tickets) | All roles | UJ-06–07 |
| WF-08 | [New ticket](#08-new-ticket) | All roles | UJ-06 |
| WF-09 | [Ticket conversation](#09-ticket-conversation) | All roles | UJ-07, 09–10, 14 |
| WF-10 | [Department queue](#10-department-queue) | Support | UJ-09–10 |
| WF-11 | [All tickets](#11-all-tickets) | Admin / Owner | UJ-14 |
| WF-12 | [Users](#12-users) | Admin / Owner | UJ-12 |
| WF-13 | [User details](#13-user-details) | Admin / Owner | UJ-12, 15 |
| WF-14 | [Departments](#14-departments) | Admin / Owner | UJ-13 |
| WF-15 | [Department editor](#15-department-editor) | Admin / Owner | UJ-13 |
| WF-16 | [Account security](#16-account-security) | All roles | UJ-04 |
| WF-17 | [Account privacy](#17-account-privacy) | All roles | UJ-08 |
| WF-18 | [Privacy requests](#18-privacy-requests) | Admin / Owner | UJ-15 |
| WF-19 | [Spam and privacy settings](#19-spam-and-privacy-settings) | Admin / Owner | UJ-16 |
| WF-20 | [SMTP settings](#20-smtp-settings) | Owner | UJ-17 |
| WF-21 | [Privacy information](#21-privacy-information) | Public | UJ-02, 16 |

## 3. Screen sketches
### 01 Initial setup
**Audience:** Public. **Journey:** UJ-01.
![Desktop Initial setup](01-desktop.svg)
![Mobile Initial setup](01-mobile.svg)

### 02 Sign in
**Audience:** Public. **Journey:** UJ-03.
![Desktop Sign in](02-desktop.svg)
![Mobile Sign in](02-mobile.svg)

### 03 Register
**Audience:** Public. **Journey:** UJ-02.
![Desktop Register](03-desktop.svg)
![Mobile Register](03-mobile.svg)

### 04 Two-factor challenge
**Audience:** Public. **Journey:** UJ-03.
![Desktop Two-factor challenge](04-desktop.svg)
![Mobile Two-factor challenge](04-mobile.svg)

### 05 Password reset request
**Audience:** Public. **Journey:** UJ-05.
![Desktop Password reset request](05-desktop.svg)
![Mobile Password reset request](05-mobile.svg)

### 06 Set new password
**Audience:** Public. **Journey:** UJ-05.
![Desktop Set new password](06-desktop.svg)
![Mobile Set new password](06-mobile.svg)

### 07 My tickets
**Audience:** All roles. **Journey:** UJ-06–07.
![Desktop My tickets](07-desktop.svg)
![Mobile My tickets](07-mobile.svg)

### 08 New ticket
**Audience:** All roles. **Journey:** UJ-06.
![Desktop New ticket](08-desktop.svg)
![Mobile New ticket](08-mobile.svg)

### 09 Ticket conversation
**Audience:** All roles. **Journey:** UJ-07, 09–10, 14.
![Desktop Ticket conversation](09-desktop.svg)
![Mobile Ticket conversation](09-mobile.svg)

### 10 Department queue
**Audience:** Support. **Journey:** UJ-09–10.
![Desktop Department queue](10-desktop.svg)
![Mobile Department queue](10-mobile.svg)

### 11 All tickets
**Audience:** Admin / Owner. **Journey:** UJ-14.
![Desktop All tickets](11-desktop.svg)
![Mobile All tickets](11-mobile.svg)

### 12 Users
**Audience:** Admin / Owner. **Journey:** UJ-12.
![Desktop Users](12-desktop.svg)
![Mobile Users](12-mobile.svg)

### 13 User details
**Audience:** Admin / Owner. **Journey:** UJ-12, 15.
![Desktop User details](13-desktop.svg)
![Mobile User details](13-mobile.svg)

### 14 Departments
**Audience:** Admin / Owner. **Journey:** UJ-13.
![Desktop Departments](14-desktop.svg)
![Mobile Departments](14-mobile.svg)

### 15 Department editor
**Audience:** Admin / Owner. **Journey:** UJ-13.
![Desktop Department editor](15-desktop.svg)
![Mobile Department editor](15-mobile.svg)

### 16 Account security
**Audience:** All roles. **Journey:** UJ-04.
![Desktop Account security](16-desktop.svg)
![Mobile Account security](16-mobile.svg)

### 17 Account privacy
**Audience:** All roles. **Journey:** UJ-08.
![Desktop Account privacy](17-desktop.svg)
![Mobile Account privacy](17-mobile.svg)

### 18 Privacy requests
**Audience:** Admin / Owner. **Journey:** UJ-15.
![Desktop Privacy requests](18-desktop.svg)
![Mobile Privacy requests](18-mobile.svg)

### 19 Spam and privacy settings
**Audience:** Admin / Owner. **Journey:** UJ-16.
![Desktop Spam and privacy settings](19-desktop.svg)
![Mobile Spam and privacy settings](19-mobile.svg)

### 20 SMTP settings
**Audience:** Owner. **Journey:** UJ-17.
![Desktop SMTP settings](20-desktop.svg)
![Mobile SMTP settings](20-mobile.svg)

### 21 Privacy information
**Audience:** Public. **Journey:** UJ-02, 16.
![Desktop Privacy information](21-desktop.svg)
![Mobile Privacy information](21-mobile.svg)

## 4. Shared states and interaction rules

| State | Layout and behaviour |
|---|---|
| Loading | Keep heading and navigation stable; announce loading; disable duplicate submission. |
| Empty | Explain absence of tickets/users/departments and show permitted next action. |
| Validation | Error summary and field-level errors; focus summary; retain non-sensitive input. |
| Denied | Generic access denied or not found; no protected content. |
| Expired session | Return to sign-in; do not automatically replay mutations. |
| Service unavailable | Explain retry options; preserve non-sensitive draft where safe. |
| Success | Announce result and show reference or updated state. |
| Destructive confirmation | Named target, consequences, cancel and confirm; restore focus on cancel. |

## 5. Screen-specific constraints
- Setup is a staged wizard: verify secret, owner details, SMTP/privacy, completion; lock after successful setup.
- Sign-in links to registration and password reset; TOTP challenge precedes authenticated access. Reset requests return generic feedback.
- Ticket conversation: customer sees own tickets; agent sees permitted department tickets; first eligible reply claims unassigned ticket atomically. Close/reopen only when authorised; closed tickets require reopening before reply (proposed).
- User details: role and sensitive changes respect hierarchy; owner protected. Create user uses same editor with initial credentials handled securely.
- Department deletion is blocked while associated tickets exist (proposed).
- Account privacy requests are not immediate deletion; export and deletion lifecycle remains to be defined.
- SMTP secrets never displayed after saving; owner only.
- Owner recovery and manual backups are server-side documented procedures, not web screens. Optional ownership transfer, backup UI and additional support actions deferred.

## 6. Accessibility and responsive acceptance
- Semantic headings, labelled fields, keyboard navigation, visible focus, accessible dialog focus management and status announcements.
- At 320px and 200% text zoom, content must reflow without unintended horizontal scrolling; lists become stacked cards.
- Status uses text, not colour alone; final contrast and target sizing verified in issue #11 and implementation.
- Mobile menu exposes the same permitted destinations as desktop. Server-side permissions are mandatory regardless of visibility.

## 7. Review limitations
These are low-fidelity layout sketches, not interactive prototypes. Controls are illustrative; combined action labels represent separate controls in implementation. Shared state rules are specified in text rather than separately drawn for every page. No browser, accessibility or usability tests have been conducted. Outstanding JD-01–08 from user journeys remain unresolved; no requirement baseline changes are implied.
