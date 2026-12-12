# Go backend

## Context

The planned ingestion and management services require concurrency, maintainable libraries and straightforward deployment.

## Decision

Use Go for service processes with shared platform packages and explicit dependency injection.

## Alternatives and consequences

Other backend runtimes are viable. The team must maintain a pinned toolchain and Go expertise.
