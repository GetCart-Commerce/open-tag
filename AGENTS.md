# Open Tag contributor instructions

Keep this repository focused on the centralized service. Mobile, firmware, gateway and public SDK implementations belong elsewhere. Phase 0 provides working infrastructure and health checks only. Defer business features.

- Read CONTRIBUTING.md and the relevant architecture decisions before changing a subsystem. Coordinate shared contracts, root dependencies and migrations with the integration owner.
- Keep Go platform packages independent of business modules. Inject dependencies explicitly. Preserve request cancellation, error redaction, timeouts and graceful shutdown.
- Use strict TypeScript and the shared UI and API client. Keep feature code local until reused.
- Include tests with each change. Run make check and relevant integration and browser suites. Report unavailable checks honestly. Never commit secrets, local configuration or build outputs.
- Use short-lived branches and Conventional Commits. Check git var GIT_AUTHOR_IDENT and git var GIT_COMMITTER_IDENT before each commit. Preserve each contributor's own identity.
- For delegated work on this foundation use gpt-6.2-sol or gpt-6.1-terra only. Keep write ownership disjoint and communicate interface changes first. Only the integration owner commits. Return changed areas, commands run, results and limitations.
