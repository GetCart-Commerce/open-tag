# Centralized platform scope

## Context

The project needs a central management service for many independently developed clients.

## Decision

Keep owner and admin web applications, APIs, data infrastructure and operations in this repository. Mobile apps, gateways, firmware and external SDKs use separate repositories.

## Alternatives and consequences

Combining every client in one repository increases coordination and couples releases. Separate repositories need explicit versioned contracts.
