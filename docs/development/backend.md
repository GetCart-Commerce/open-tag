# Backend development

The Go module contains separate entry points in `services/` and shared platform capabilities in `internal/platform/`. The management API, ingestion API and workers run independently. Inject dependencies explicitly and propagate contexts to network and database operations. Keep platform packages independent of business modules.

Place future business code under `internal/modules/<domain>`. Keep HTTP handling, business rules and persistence responsibilities clear. Register routes through the owning service and define public interfaces in the OpenAPI contract. Add tests for behavior and failure cases. Use the shared error mapping, request identifiers, configuration, health registry and lifecycle support.

Each service offers liveness, readiness, version and metrics endpoints. Readiness reflects required dependencies. Preserve timeouts, graceful shutdown and error redaction when extending services. Avoid logging credentials and sensitive request contents.
