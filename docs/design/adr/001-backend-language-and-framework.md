# ADR-001: Backend language and framework

## Status
Accepted

## Date
2026-12-14

## Context
OpenDesk requires secure, maintainable, affordable self-hosting. See [technology stack](../technology-stack.md) for detailed criteria and comparisons.

## Alternatives Considered
TypeScript/Node.js, Rust, C#/.NET; standard net/http alone and Gin.

## Decision
Go with net/http and Chi.

## Rationale
I/O-oriented service, simple deployment, standard HTTP interfaces, manageable complexity.

## Consequences
Explicit errors, separate client types, validate concurrency and runtime resource use.

## Validation
Confirm supported versions and licences; validate through implementation and relevant tests before release.
