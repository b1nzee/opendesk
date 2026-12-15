# ADR-004: Deployment model

## Status
Accepted

## Date
2026-12-14

## Context
OpenDesk requires secure, maintainable, affordable self-hosting. See [technology stack](../technology-stack.md) for detailed criteria and comparisons.

## Alternatives Considered
Native systemd, Kubernetes, Nginx.

## Decision
Docker Compose on Linux with Caddy.

## Rationale
Reproducible single-host deployment and simpler HTTPS operations.

## Consequences
Single-host failure domain; backup, certificate and upgrade procedures required.

## Validation
Confirm supported versions and licences; validate through implementation and relevant tests before release.
