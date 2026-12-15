# ADR-003: Database and access

## Status
Accepted

## Date
2026-12-14

## Context
OpenDesk requires secure, maintainable, affordable self-hosting. See [technology stack](../technology-stack.md) for detailed criteria and comparisons.

## Alternatives Considered
MySQL/MariaDB, SQLite, MongoDB; handwritten SQL and GORM.

## Decision
PostgreSQL, sqlc, pgx and Goose.

## Rationale
Relational integrity, transactional workflows, typed SQL and versioned migrations.

## Consequences
Requires database administration, SQL knowledge and migration discipline.

## Validation
Confirm supported versions and licences; validate through implementation and relevant tests before release.
