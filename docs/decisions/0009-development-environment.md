# Reproducible development environment

## Context

Multiple contributors need consistent tools and dependencies.

## Decision

Use Docker Compose and pinned containerized Go, Node and pnpm tooling, with Make entry points.

## Alternatives and consequences

Native-only setup is lighter but varies across machines. Containers require a working Docker daemon and consume local resources.
