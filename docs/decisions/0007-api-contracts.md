# Versioned API contracts

## Context

Independent clients need a stable integration boundary.

## Decision

Describe implemented HTTP interfaces in OpenAPI and version breaking business API changes.

## Alternatives and consequences

Informal documentation is easier initially but risks client incompatibility. Contract maintenance and compatibility tests become part of each interface change.
