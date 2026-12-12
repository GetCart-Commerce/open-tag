# Local development

Install Git, Docker Engine, Docker Compose, Docker Buildx and Make. Docker must be running and the current user must be able to access it. Go 1.26, Node 24 and pnpm are supplied through containerized tools. `make doctor` checks the local prerequisites. A command called `go` may be an unrelated program, so native Go users should verify `go version`.

Run `make setup`, `make dev`, and `make status` from the repository root. The first setup builds tool images, downloads dependencies and creates `.env` with generated development passwords. Repeating setup preserves `.env`. The default environment builds and starts the service images. Rerun `make dev` after code changes to rebuild them. Use `make dev-full` for optional infrastructure, `make logs` to inspect logs, and `make stop` to stop the environment. Keep local credentials private and use different credentials in production.

Run `make migrate` to apply database migrations and `make migrate-status` to inspect them. `make seed` applies migrations and loads an idempotent local fixture. Use `make generate` after changing generated interfaces or queries. `make check` runs the standard local checks. See [testing](testing.md) for integration and browser tests.

If a service fails to start, inspect `make status` and `make logs`. Check Docker availability, free disk space, configured credentials and port conflicts. Ports can be overridden in local settings. Readiness can fail while a required dependency is starting. Liveness checks the process independently. Avoid deleting named volumes unless you intend to discard local development data.

## Isolated worktrees

Give each checkout a unique `COMPOSE_PROJECT_NAME` and distinct published ports in its own `.env`. The services use stable internal names, so the database and queue URLs need no changes. Use `DOCS_URL` for the browser-facing documentation link if you forward the apps through another hostname.

## Tooling

The developer images support Linux amd64 and arm64. Docker Compose 2.20 or newer loads the testing tools from `compose.tools.yaml`. Use a Docker engine with a copy-on-write storage driver and enough space for the Go, Node, Playwright and database images. Docker's VFS driver can require many times the size of the downloaded layers.

Run `make dev-api`, `make dev-ingestion`, or `make dev-web` to rebuild and start one area. For local web hot reload, use Node 24 and the pnpm version in the root manifest. With the API available on its default port, run `pnpm --filter @open-tag/dashboard dev`. Set `API_URL` when using a different management endpoint.
