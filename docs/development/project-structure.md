# OpenDesk — Project Structure

**Status:** Accepted  
**Related issue:** #16

## 1. Overview

OpenDesk uses a monorepo containing a Go backend, a React frontend, API specifications, deployment configuration and project documentation.

The backend follows a modular monolith architecture. The frontend is a single-page application built with React, TypeScript and Vite.

This structure follows the approved system architecture documented in `docs/design/system-architecture.md`.

## 2. Repository structure

```text
opendesk/
├── backend/
│   ├── cmd/
│   │   └── opendesk/
│   │       └── main.go
│   ├── go.mod
│   ├── go.sum
│   └── .gitignore
├── frontend/
│   ├── public/
│   ├── src/
│   │   ├── app/
│   │   │   └── App.tsx
│   │   ├── components/
│   │   │   └── ui/
│   │   ├── index.css
│   │   └── main.tsx
│   ├── package.json
│   ├── pnpm-lock.yaml
│   └── vite.config.ts
├── docs/
│   ├── design/
│   └── development/
├── .github/
└── README.md
```

Additional directories will be created as their respective features are implemented.

## 3. Backend

**Language:** Go  
**HTTP router:** Chi  
**Module:** `github.com/b1nzee/opendesk/backend`

The backend entry point is located at `backend/cmd/opendesk/main.go`.

The current implementation provides a basic HTTP server and a `/health` endpoint returning a JSON response.

### Development

From `backend/`:

```bash
go run ./cmd/opendesk
```

### Production build

```bash
go build -o opendesk ./cmd/opendesk
```

On Windows, the executable may be named `opendesk.exe`.

## 4. Frontend

**Language:** TypeScript  
**Framework:** React  
**Build tool:** Vite  
**Package manager:** pnpm

Additional frontend technologies:

- React Router for navigation.
- TanStack Query for server-state management.
- Tailwind CSS for styling.
- shadcn/ui with Radix UI primitives for interface components.
- Oxlint for linting.

The frontend uses the approved OpenDesk visual design system and a locally bundled Inter font.

### Development

From `frontend/`:

```bash
pnpm install
pnpm dev
```

### Production build

```bash
pnpm build
```

## 5. Development toolchain

The initial project setup was validated using:

| Tool | Version |
|---|---|
| Go | 1.27.5 |
| Node.js | 26.15.0 |
| pnpm | 12.29.0 |
| Vite | 8.4.2 |

These versions record the initial development environment. Supported minimum versions and upgrade policies will be documented separately.

## 6. Dependency management

The Go backend uses Go modules with dependencies recorded in `go.mod` and `go.sum`.

The React frontend uses pnpm with dependencies recorded in `package.json` and `pnpm-lock.yaml`.

Dependency directories, build outputs, generated executables and local secrets must not be committed to Git.

## 7. Future structure

The following components will be introduced during later development stages:

- Backend business modules under `backend/internal/`.
- PostgreSQL migrations and SQL queries.
- API specifications under `api/`.
- Docker Compose and deployment configuration under `deploy/`.
- Automated testing infrastructure.
- Continuous integration workflows.

The detailed development environment will be established under issue #17.

## 8. References

- [System architecture](../design/system-architecture.md)
- [Technology stack](../design/technology-stack.md)
- [Visual design system](../design/design-system.md)
