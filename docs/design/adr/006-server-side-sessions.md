# ADR-006: Server-side sessions

**Status:** Accepted

**Date:** 2026-12-15

## Context
OpenDesk requires secure, affordable self-hosting and maintainable MVP architecture.

## Alternatives and rationale
Stateless JWT requires additional revocation state; database sessions add lookup cost.

## Decision
Opaque random tokens, hashed in PostgreSQL, revocable on security changes.

## Consequences
See [system architecture](../system-architecture.md) for safeguards, verification and trade-offs. Owner approval recorded on 2026-12-15; implementation validation pending.
