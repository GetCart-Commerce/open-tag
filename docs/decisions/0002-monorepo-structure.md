# Monorepo structure

## Context

Backend services and management applications share infrastructure, contracts and release coordination.

## Decision

Use one monorepo with domain boundaries and independently deployable services.

## Alternatives and consequences

Separate service repositories could offer independent ownership but add coordination overhead at this stage. Shared changes require discipline to avoid coupling.
