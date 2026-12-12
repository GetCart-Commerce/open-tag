# PostgreSQL as the primary store

## Context

Accounts, ownership and configuration need transactional integrity.

## Decision

Use PostgreSQL and versioned migrations for transactional data.

## Alternatives and consequences

A document database is viable for some workloads. High-volume observation history may require separate storage after benchmarking.
