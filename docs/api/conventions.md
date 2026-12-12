# API conventions

OpenAPI contracts in `packages/contracts` describe implemented interfaces. Business APIs use versioned `/v1` paths. Use JSON, UTC timestamps with RFC 3339 formatting, request correlation IDs, consistent error codes and cursor-based pagination. New entity identifiers use UUIDv7.

Backend services expose `GET /health/live`, `GET /health/ready`, `GET /version` and `GET /metrics`. Liveness indicates that the process is running. Readiness reflects the availability of required dependencies. Restrict detailed operational diagnostics and metrics in production.

Return actionable client errors without stack traces, credentials or database internals. Apply request limits and explicit timeouts. Add contracts and compatibility checks with each public feature. External clients live in separate repositories and should integrate against published versioned contracts.
