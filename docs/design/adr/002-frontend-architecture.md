# ADR-002: Frontend architecture

## Status
Accepted

## Date
2026-12-14

## Context
OpenDesk requires secure, maintainable, affordable self-hosting. See [technology stack](../technology-stack.md) for detailed criteria and comparisons.

## Alternatives Considered
Next.js, Vue, Angular.

## Decision
TypeScript, React and Vite SPA.

## Rationale
Authenticated UI does not require SSR; static deployment reduces production services.

## Consequences
Client routing and server-state tooling required; verify accessibility and browser support.

## Validation
Confirm supported versions and licences; validate through implementation and relevant tests before release.
