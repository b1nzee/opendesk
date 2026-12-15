# OpenDesk — Frontend

The frontend application for **OpenDesk**, a free, open-source and self-hosted support ticket system.

Built using React, TypeScript and Vite, the frontend provides the user interface for customers, support agents and administrators.

> **Development status:** Pre-alpha. The frontend is currently being initialised, and core application features are not yet implemented.

## Technology Stack

| Technology | Purpose |
|---|---|
| React | User interface |
| TypeScript | Type-safe development |
| Vite | Development server and production builds |
| React Router | Client-side navigation |
| TanStack Query | Server-state management and API requests |
| Tailwind CSS v4 | Styling |
| shadcn/ui | Reusable UI components |
| Radix UI | Accessible component primitives |
| Inter | Application typography |
| Oxlint | Static code analysis |
| pnpm | Package management |

The frontend uses the approved [OpenDesk Visual Design System](../docs/design/design-system.md).

## Prerequisites

The following tools are required:

- Node.js
- pnpm

The initial development environment was validated using Node.js `26.15.0` and pnpm `12.29.0`. These are recorded versions, not established minimum requirements.

## Getting Started

From the repository root, navigate to the frontend directory:

```bash
cd frontend
```

Install the dependencies:

```bash
pnpm install
```

Start the development server:

```bash
pnpm dev
```

Vite will display the local development URL, typically:

`http://localhost:5173`

The frontend currently contains placeholder routes for the homepage and login page.

## Available Commands

Run these commands from the `frontend` directory.

| Command | Description |
|---|---|
| `pnpm dev` | Start the development server |
| `pnpm build` | Type-check and build the application |
| `pnpm preview` | Preview the production build locally |
| `pnpm exec oxlint .` | Run Oxlint |

Additional automated testing commands will be introduced during issue #18.

## Project Structure

```text
frontend/
├── public/                # Public static assets
├── src/
│   ├── app/               # Application entry components and routing
│   ├── components/
│   │   └── ui/            # Reusable shadcn/ui components
│   ├── features/           # Feature-specific components and logic
│   ├── lib/                # Shared utilities
│   ├── index.css           # Tailwind and design system tokens
│   └── main.tsx            # React application entry point
├── components.json         # shadcn/ui configuration
├── index.html
├── package.json
├── pnpm-lock.yaml
├── tsconfig.json
└── vite.config.ts
```

Feature directories will be introduced as functionality is implemented.

## Routing

React Router handles client-side navigation.

The current routes are:

| Route | Purpose |
|---|---|
| `/` | Placeholder homepage |
| `/login` | Placeholder login page |

These routes do not yet provide authentication or production functionality.

As development progresses, routing and pages will be organised into dedicated application and feature modules.

## API Integration

The frontend will communicate with the OpenDesk Go backend through a versioned REST API.

The approved production architecture uses same-origin requests under `/api/v1`, with Caddy serving the frontend and proxying API requests to the backend.

TanStack Query will manage API requests, loading and error states, and server-state caching.

API integration and authentication have not yet been implemented.

## Styling and Components

OpenDesk uses Tailwind CSS and shadcn/ui.

The design system establishes:

- Teal primary actions and slate-neutral surfaces.
- Semantic colour tokens rather than hard-coded component colours.
- Consistent typography, spacing and border radii.
- Accessible interaction and focus states.
- Responsive layouts for desktop, tablet and mobile devices.
- Light and dark colour palettes, with light mode as the initial MVP default.

Reusable components are located in `src/components/ui/`.

For the complete specification, see [Visual Design System](../docs/design/design-system.md).

## Development Guidelines

- Use TypeScript for application code.
- Prefer reusable components over duplicated interface logic.
- Keep feature-specific functionality within its respective feature directory.
- Follow the approved visual design system.
- Use semantic HTML and accessible interaction patterns.
- Do not rely on client-side checks for security or authorisation.
- Do not commit credentials, local environment files or generated build outputs.
- Run the production build before submitting a pull request.

Branch naming, commits and pull requests must follow the [Branching Strategy](../docs/development/branching-strategy.md).

## Testing

Automated testing infrastructure will be configured during issue #18.

The selected testing tools include Vitest, React Testing Library, Playwright and axe-core.

Until then, successful TypeScript compilation, production builds and manual interface verification provide initial validation only.

## Related Documentation

- [Project README](../README.md)
- [Technology Stack](../docs/design/technology-stack.md)
- [System Architecture](../docs/design/system-architecture.md)
- [Visual Design System](../docs/design/design-system.md)
- [Branching Strategy](../docs/development/branching-strategy.md)

## Licence

OpenDesk is licensed under the **GNU Affero General Public License v3.0 or later (AGPL-3.0-or-later)**.

See the repository's [LICENSE](../LICENSE) file for full terms. Third-party dependencies and fonts retain their respective licences.
