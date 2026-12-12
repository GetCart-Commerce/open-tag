# Open Tag

Open Tag is the central platform for managing tags and receiving observations from independently developed clients. This repository contains the web applications, service foundations, infrastructure, API contracts and development tooling. Mobile apps, gateways, firmware and external SDKs have their own repositories.

The current milestone is the developer foundation. The applications expose health information and provide a place for teams to build features. Authentication flows, tag management and sighting processing are planned work.

## Get started

Install Git, Docker Engine with Docker Compose and Buildx, and Make. Start the development environment from a checkout.

```sh
git clone https://github.com/GetCart-Commerce/open-tag.git
cd open-tag
make doctor
make setup
make dev
make status
```

`make setup` prepares local configuration. Review `.env.example` and keep the resulting local credentials private. Use `make stop` to stop services. The compose configuration uses named volumes for development data. See the [development guide](docs/development/local.md) for commands and troubleshooting.

| Application | Default address |
| --- | --- |
| Owner dashboard | http://localhost:3000 |
| Administration | http://localhost:3001 |
| Documentation | http://localhost:3002 |
| Management API | http://localhost:8080 |
| Ingestion API | http://localhost:8081 |

Ports are configurable through local environment settings. The Go and Node toolchains are available through the development containers.

## Work in the repository

- [Architecture](docs/architecture/overview.md) describes the service boundaries and future data flow.
- [Contributing](CONTRIBUTING.md) covers branches, checks and review.
- [Backend](docs/development/backend.md), [frontend](docs/development/frontend.md), [database](docs/development/database.md), and [testing](docs/development/testing.md) guides explain common tasks.
- [API conventions](docs/api/conventions.md) and the versioned contracts in `packages/contracts` guide integrations.
- [Architecture decisions](docs/decisions) record the main choices and their consequences.

See [SECURITY.md](SECURITY.md) for responsible reporting, [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) for community standards, and [deployment](docs/deployment/README.md) for deployment guidance.

## License

Open Tag is licensed under the [Apache License, Version 2.0](LICENSE). See [NOTICE](NOTICE) for attribution details.
