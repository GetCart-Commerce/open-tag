# Frontend development

The owner dashboard, administration application and documentation application live under `apps/`. Shared generic UI belongs in `packages/ui`; feature-specific code belongs with its application. Shared API handling belongs in `packages/api-client`.

Use strict TypeScript, accessible controls, keyboard support and responsive layouts. Include meaningful loading, error and empty states. Connect status displays to actual service responses. Keep server-only configuration and credentials out of browser-exposed variables.

Run the relevant frontend checks through `make check` and `make test-e2e`. Add tests for user-visible behavior and error cases when implementing a feature.
