# Testing

Run `make check` for the standard development checks. Use `make test` for unit tests, `make test-integration` for infrastructure integration, `make test-e2e` for browser smoke tests, and `make load-test` for baseline load checks. Run `make setup` first. Start the platform with `make dev` and apply migrations with `make migrate` before the integration, browser and load suites. These suites require the Docker daemon and running application services. Check command output and report any unavailable prerequisite in your pull request.

Add focused tests for behavior and failure paths. Integration tests should use isolated data and clean up their own fixtures. Contract tests verify public response shapes. Browser tests should cover accessible behavior and real integration points. Load tests in the foundation measure smoke-level behavior and do not establish production capacity.
