# Asynchronous ingestion

## Context

Future observation traffic can exceed what a synchronous management API should handle.

## Decision

Plan separate ingestion and workers with durable JetStream publication and idempotent processing.

## Alternatives and consequences

Direct database writes are simpler initially but couple submission latency to storage. This decision is a target and the processing path remains future work.
