# ADR-007: Transactional outbox

**Status:** Accepted

**Date:** 2026-12-15

## Context
OpenDesk requires secure, affordable self-hosting and maintainable MVP architecture.

## Alternatives and rationale
Synchronous SMTP harms availability; broker adds infrastructure. At-least-once delivery can duplicate.

## Decision
PostgreSQL outbox with bounded worker, leases and retries.

## Consequences
See [system architecture](../system-architecture.md) for safeguards, verification and trade-offs. Owner approval recorded on 2026-12-15; implementation validation pending.
