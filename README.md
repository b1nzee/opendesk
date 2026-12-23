<h1 align="center">OpenDesk</h1>

<p align="center">
  A free, open-source, self-hosted support ticket system designed for small businesses with limited budgets.
</p>

<p align="center">
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/license-AGPL--3.0--or--later-blue" alt="License">
  </a>
  <img src="https://img.shields.io/badge/status-pre--alpha-yellow" alt="Project Status">
  <a href="#contributing">
    <img src="https://img.shields.io/badge/PRs-welcome-brightgreen" alt="Pull Requests Welcome">
  </a>
  <a href="https://github.com/b1nzee/opendesk/actions/workflows/ci.yml">
    <img
      src="https://github.com/b1nzee/opendesk/actions/workflows/ci.yml/badge.svg"
      alt="CI Status"
    >
  </a>
</p>

<p align="center">
  <a href="#overview">Overview</a> ·
  <a href="#planned-features">Features</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#roadmap">Roadmap</a> ·
  <a href="#development">Development</a> ·
  <a href="#contributing">Contributing</a>
</p>

## Overview

OpenDesk is a free, open-source, self-hosted support ticket system intended for small businesses.

Customers will be able to open support tickets across different departments, communicate with support agents and manage their support requests through an accessible web interface.

OpenDesk aims to provide an accessible, secure and cost-effective support ticket solution without the ongoing expense of commercial alternatives.

## Project Status

> [!IMPORTANT]
> OpenDesk is currently in **pre-alpha development** and is not yet ready for production use.

The initial project architecture, development environment, database schema and automated testing infrastructure have been established.

Development is currently focused on identity management, authentication, access control and first-run installation.

### Implemented Foundations

- Go backend with versioned HTTP API routes.
- React and TypeScript frontend.
- PostgreSQL database schema and migrations.
- Type-safe database access using SQLC.
- User account validation.
- Argon2id password hashing and verification.
- Initial database roles and permission enforcement.
- Restricted application and installation database connections.
- Cryptographically generated, expiring setup tokens.
- Transactional first-run installation API.
- Protection against repeated and concurrent installation.
- Installation request validation, origin checking and rate limiting.
- Backend Customer registration with installation and registration setting checks.
- Database-enforced default Customer role assignment and case-insensitive account uniqueness.
- Shared JSON request decoding, response handling and HTTP middleware.
- Registration request validation, privileged field rejection, origin checking and independent rate limiting.
- Registration service, HTTP and concurrency tests.
- Public instance status API and modular route registration.
- First-run installation and customer registration screens, with server-state routing and form validation.
- Shared frontend API client, query and mutation hooks, and responsive account forms.
- Browser tests covering account flows, connection recovery, keyboard navigation and automated accessibility checks.
- Automated unit and integration testing.
- Isolated PostgreSQL test databases.
- GitHub Actions continuous integration.

Core functionality, including user authentication, ticket management and the administrative interface, remains under development.

## Planned Features

| Category | Planned Functionality |
|---|---|
| Ticket Management | Ticket creation, escalation, assignment, prioritisation and status management |
| User Management | User profiles, data exports and account management |
| Authentication | Login, password recovery and session management |
| Security | Two-factor authentication and role-based access control |
| Administration | Custom roles, user administration and department management |
| Communication | Email notifications and custom email templates |
| Analytics | Support performance and ticket activity reporting |
| Customisation | Custom branding and accessibility features |
| Maintenance | Database backup and recovery |

> [!NOTE]
> These features represent the long-term vision for OpenDesk.
> The initial release scope is defined in the [MVP documentation](docs/mvp-scope.md).

## Project Objectives

The primary objectives behind this project are:

- Provide a free support ticket system to small businesses.
- Reduce reliance on expensive commercial support ticket solutions.
- Follow established secure development practices.
- Maintain the software through regular updates.
- Provide an accessible experience for users with disabilities.
- Support self-hosted deployments.
- Maintain a testable and maintainable codebase.
- Encourage community contributions and transparent development.

## Documentation

### Project Documentation

| Document | Description |
|---|---|
| [Project Objectives](docs/objectives.md) | Project purpose, goals and success criteria |
| [Functional Requirements](docs/functional-requirements.md) | Planned system functionality |
| [Non-Functional Requirements](docs/non-functional-requirements.md) | Security, performance and quality requirements |
| [Roles and Permissions](docs/roles-and-permissions.md) | Access control and permission model |
| [MVP Scope](docs/mvp-scope.md) | Initial release requirements and priorities |
| [Open-Source Licensing](docs/licensing.md) | Licensing decisions and obligations |

### Developer Documentation

| Document | Description |
|---|---|
| [Getting Started](docs/development/getting-started.md) | Local development environment and application configuration |
| [Automated Testing](docs/development/testing.md) | Unit, integration, browser, accessibility and performance testing |
| [Continuous Integration](docs/development/ci.md) | GitHub Actions workflows and automated quality checks |

## Roadmap

- [x] Project planning and requirements
- [x] Initial development environment setup
- [x] Backend and frontend project foundations
- [x] Initial database schema and migrations
- [x] Automated testing infrastructure
- [x] Initial continuous integration pipeline
- [ ] System and UI design
- [ ] Authentication and initial setup
  - [x] Account input validation
  - [x] Password hashing and verification
  - [x] Setup token generation and validation
  - [x] Setup token issuance command
  - [x] First-run installation service
  - [x] First-run installation HTTP API
  - [x] Installation user interface
  - [x] Instance status API and frontend route guard
  - [x] Customer registration service
  - [x] Customer registration HTTP API
  - [x] Customer registration user interface
  - [ ] User authentication
  - [ ] Session management
  - [ ] Password recovery
  - [ ] Two-factor authentication
- [ ] Core ticket management
- [ ] Administrative features
- [ ] MVP testing and quality assurance
- [ ] Initial public release

Progress is tracked through [GitHub Issues](https://github.com/b1nzee/opendesk/issues) and the project's development milestones.

## Installation

OpenDesk is not yet available as a supported production release.

A first-run installation API is available within the development environment and supports the creation of the initial Super Administrator account using a temporary setup token.

The initial installation can now be completed through the browser. Sign-in, email verification and authenticated administration are not implemented yet.

Production installation and deployment instructions will be provided when the project reaches an appropriate release milestone.

## Development

OpenDesk is under active development. The repository contains the backend, frontend, database migrations, automated tests and local development infrastructure.

### Technology Stack

| Component | Technology |
|---|---|
| Backend | Go |
| HTTP routing | Chi |
| Frontend | React, TypeScript and Vite |
| Database | PostgreSQL 18 |
| Database connectivity | pgx |
| Database migrations | Goose |
| SQL code generation | SQLC |
| Password hashing | Argon2id |
| Local infrastructure | Docker Compose |
| Email testing | Mailpit |
| Backend testing | Go testing and httptest |
| Frontend testing | Vitest and React Testing Library |
| Browser testing | Playwright |
| Accessibility testing | axe-core |
| Performance testing | k6 |
| Continuous integration | GitHub Actions |

### Repository Structure

```text
opendesk/
├── .github/                  GitHub workflows and configuration
├── backend/                  Go backend application
│   ├── cmd/                  Application entry points
│   ├── db/                   Database migrations and queries
│   └── internal/             Internal application packages
├── deploy/                   Deployment and development infrastructure
├── docs/                     Project and developer documentation
├── frontend/                 React frontend application
└── tests/                    Additional testing resources
```

### Local Development

For detailed configuration instructions, see the [Getting Started guide](docs/development/getting-started.md).

The development environment uses separate PostgreSQL instances for normal development and automated integration testing.

Database setup requires:

1. Configuring local environment variables.
2. Starting the PostgreSQL containers.
3. Applying Goose database migrations.
4. Provisioning restricted PostgreSQL roles and permissions.
5. Configuring application and installation database credentials.

Start the development infrastructure from the repository root:

```bash
docker compose --env-file deploy/development/.env -f deploy/development/compose.yaml up -d
```

Apply database migrations from the `backend` directory:

```bash
goose up
```

Provision the development database on Windows from `deploy/development`:

```cmd
provision-db.cmd development
```

The database provisioning script must be executed after migrations have been applied.

### Starting the Backend

From the `backend` directory:

```bash
go mod download
go run ./cmd/opendesk
```

The backend is available at:

```text
http://localhost:8080
```

The health endpoint is available at:

```text
http://localhost:8080/api/v1/health
```

On a newly configured instance, the first-run installation API requires the appropriate setup database credentials and application origin configuration.

### Generating a Setup Token

From the `backend` directory:

```bash
go run ./cmd/opendesk setup-token
```

The setup token authorises the creation of the initial Super Administrator account.

Setup tokens are temporary, single-use credentials and must be kept private.

Generating another token invalidates the previous token.

After successful installation, restart the backend so that the installation API and privileged setup database connection are no longer enabled.

See the [Getting Started guide](docs/development/getting-started.md) for detailed first-run installation instructions.

### Customer Registration

The backend exposes `POST /api/v1/auth/register`. Registration is disabled by default after installation and must be enabled before customers can register. New accounts receive the Customer role, are initially unverified and do not receive a login session.

For local registration configuration, example requests and response codes, see the [Getting Started guide](docs/development/getting-started.md#customer-registration). The registration interface is available at `/register` when registration is enabled. Email verification and login remain under development.

### Starting the Frontend

From the `frontend` directory:

```bash
pnpm install
pnpm dev
```

The frontend development server is available at:

```text
http://localhost:5173
```

Set `APP_ORIGIN=http://localhost:5173` in `backend/.env` when using this frontend. Restart the backend after changing the origin.

The root route checks `GET /api/v1/instance/status` and redirects to `/setup` for an uninstalled instance or `/login` for an installed instance. Generate a setup token before submitting the installation form. Registration is accessible at `/register` when enabled; successful registration does not sign the customer in.

> [!NOTE]
> The local development environment is intended for contributors.
> OpenDesk is not yet ready for production deployment.

## Testing

OpenDesk uses multiple layers of automated testing to verify application functionality, database behaviour, security-sensitive operations and frontend accessibility.

### Backend Unit Tests

From the `backend` directory:

```bash
go test ./... -count=1
```

Unit tests do not require a running PostgreSQL database.

### Backend Integration Tests

Start and configure the dedicated PostgreSQL test environment before executing integration tests.

```bash
go test -tags=integration ./... -count=1
```

Database-dependent tests use the `integration` build tag.

Integration tests verify database queries, permissions, transactions, installation services and complete backend HTTP request flows.

Tests that require committed database changes use temporary isolated PostgreSQL databases.

### Race Detection

On supported systems with CGO and a compatible C compiler:

```bash
go test -tags=integration -race ./... -count=1
```

### Static Analysis

```bash
go vet ./...
go vet -tags=integration ./...
```

### Frontend Tests

From the `frontend` directory:

```bash
pnpm test
```

### Browser and Accessibility Tests

```bash
pnpm exec playwright install chromium
pnpm test:e2e
```

For detailed testing instructions, see the [Automated Testing guide](docs/development/testing.md).

## Continuous Integration

OpenDesk uses GitHub Actions to automatically verify code quality and application behaviour.

The continuous integration pipeline includes:

- Backend formatting and static analysis.
- Backend dependency verification and vulnerability scanning.
- Backend unit testing and coverage.
- Frontend linting and type checking.
- Frontend component testing and coverage.
- Backend and frontend compilation.
- PostgreSQL integration testing.
- Browser and accessibility testing.

CI integration tests use a dedicated disposable PostgreSQL environment.

See the [Continuous Integration guide](docs/development/ci.md) for further information.

## Security

OpenDesk aims to follow established secure development practices throughout its development.

Current security foundations include:

- Argon2id password hashing.
- Cryptographically secure setup token generation.
- Hashed setup token storage.
- Expiring and single-use setup credentials.
- Restricted PostgreSQL roles.
- Database-level permission enforcement.
- Transactional installation operations.
- Password length restrictions and account input validation.
- Database-enforced Customer role assignment and rejection of client-supplied privileged account attributes.
- Case-insensitive username and email uniqueness.
- Origin validation for installation and registration requests.
- Independent process-local installation and registration rate limiters.
- Bounded JSON request bodies and rejection of unexpected fields.
- Consistent public conflict responses for duplicate usernames and email addresses.
- Appropriate handling of internal errors.
- Automated security-related regression testing.

These measures form part of the project's developing security architecture and do not represent a completed security audit.

OpenDesk should not be used to process production data until it reaches an appropriate release milestone.

## Contributing

Contributions, feedback and suggestions are welcome!

There are several ways to contribute to OpenDesk:

- Suggest new features or improvements.
- Report bugs and unexpected behaviour.
- Identify improvements to the project documentation.
- Participate in discussions regarding project design and development.
- Improve automated test coverage.
- Identify accessibility improvements.
- Submit pull requests for proposed changes.

Please use [GitHub Issues](https://github.com/b1nzee/opendesk/issues) to report bugs or suggest improvements.

For significant changes, please open an issue for discussion before submitting a pull request.

Contributors should:

1. Review the relevant project documentation.
2. Create an appropriately scoped development branch.
3. Implement changes and associated tests.
4. Run the relevant automated checks.
5. Update documentation where necessary.
6. Submit a pull request describing the changes.

As OpenDesk is currently in its early stages, formal contribution guidelines will be introduced as the project progresses.

All contributions must comply with the project's AGPL-3.0-or-later license.

## License

OpenDesk is licensed under the GNU Affero General Public License v3.0 or later (AGPL-3.0-or-later).

See the [LICENSE](LICENSE), [COPYRIGHT](COPYRIGHT) and [licensing documentation](docs/licensing.md) for more information.

## AI Usage

OpenDesk uses AI-assisted planning, documentation, technical research and development guidance.

For further information, see our [AI Usage Disclosure](AI-DISCLOSURE.md).
