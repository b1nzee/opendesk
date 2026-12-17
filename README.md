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
  <a href="#contributing">Contributing</a>
</p>

## Overview
OpenDesk is a support ticket system intended to be self-hosted by small businesses where customers can open support tickets in various departments and support agents can respond to them. OpenDesk aims to provide an accessible and cost-effective support ticket solution for small businesses without the expense of commercial alternatives.

## Project Status

> [!IMPORTANT]
> OpenDesk is currently in **pre-alpha development** and is not yet ready for production use.

Development is underway, with the initial project architecture, development environment, database schema and automated testing infrastructure established.

Core functionality, including authentication, ticket management and the administrative interface, is still under development.

## Planned Features

| Category | Planned functionality |
|---|---|
| Ticket Management | Ticket creation, escalation and assignment |
| User Management | User profiles, data exports and account management |
| Security | Two-factor authentication and role-based access control |
| Administration | Custom roles and department management |
| Communication | Email notifications and custom email templates |
| Customisation | Custom branding and accessibility features |
| Maintenance | Database backup and recovery |

> [!NOTE]
> These features represent the long-term vision for OpenDesk.
> The initial release scope is defined in the [MVP documentation](docs/mvp-scope.md).

## Project Objectives
The primary objectives behind this project are:

- Provide a free support ticket system to small businesses.
- Follow established secure development practices and maintain the software through regular updates.
- Ensure the software contains accessibility features for users with disabilities.

## Documentation

| Document | Description |
|---|---|
| [Project Objectives](docs/objectives.md) | Project purpose, goals and success criteria. |
| [Functional Requirements](docs/functional-requirements.md) | Planned system functionality. |
| [Non-Functional Requirements](docs/non-functional-requirements.md) | Security, performance and quality requirements. |
| [Roles and Permissions](docs/roles-and-permissions.md) | Access control and permission model. |
| [MVP Scope](docs/mvp-scope.md) | Initial release requirements and priorities. |
| [Open-Source Licensing](docs/licensing.md) | Licensing decisions and obligations. |

## Roadmap

- [x] Project planning and requirements
- [x] Initial development environment setup
- [x] Backend and frontend project foundations
- [x] Initial database schema and migrations
- [ ] System and UI design
- [ ] Authentication and initial setup
- [ ] Core ticket management
- [ ] Administrative features
- [ ] MVP testing and quality assurance
- [ ] Initial public release

Progress is tracked through [GitHub Issues](https://github.com/b1nzee/opendesk/issues) and the project's development milestones.

## Installation
OpenDesk is not yet available for installation. Installation and configuration instructions will be provided once the initial release is available.

## Development

OpenDesk is under active development. The repository contains the backend, frontend, database migrations, and local development infrastructure.

### Technology Stack

| Component | Technology |
|---|---|
| Backend | Go |
| Frontend | Next.js and TypeScript |
| Database | PostgreSQL 18 |
| Database migrations | Goose |
| SQL code generation | sqlc |
| Local infrastructure | Docker Compose |
| Email testing | Mailpit |
| Continuous integration | GitHub Actions |

### Local Development

The development environment is configured in `deploy/development/`.

Database setup requires:

1. Starting the PostgreSQL containers.
2. Applying Goose migrations.
3. Running the database provisioning script to configure restricted database roles and permissions.

Database provisioning on Windows:

```cmd
cd deploy\development
provision-db.cmd development
```

The provisioning script must be executed after the database migrations have been applied.

### Testing

Run the backend test suite from the `backend` directory:

```bash
go test ./...
```

PostgreSQL integration tests require the dedicated test database to be running and correctly initialised.

> [!NOTE]
> The development environment is intended for contributors. OpenDesk is not yet ready for production deployment.

## Contributing
Contributions, feedback and suggestions are welcome!

There are several ways to contribute to OpenDesk:

- Suggest new features or improvements.
- Report bugs and unexpected behaviour.
- Identify improvements to the project documentation.
- Participate in discussions regarding the project's design and development.
- Submit pull requests for proposed changes.

Please use [GitHub Issues](https://github.com/b1nzee/opendesk/issues) to report bugs or suggest improvements. For significant changes, please open an issue for discussion before submitting a pull request. 

As OpenDesk is currently in its early stages, formal contribution guidelines will be introduced as the project progresses. 

All contributions must comply with the project's AGPL-3.0-or-later license. 

## License
OpenDesk is licensed under the GNU Affero General Public License v3.0 or later (AGPL-3.0-or-later).

See the [LICENSE](LICENSE), [COPYRIGHT](COPYRIGHT) and [licensing documentation](docs/licensing.md) for more information.

## AI Usage
OpenDesk uses AI-assisted planning, documentation, technical research and development guidance.

For further information, see our [AI Usage Disclosure](AI-DISCLOSURE.md).
