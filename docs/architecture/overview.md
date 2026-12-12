# Architecture

Open Tag is the centralized service for owners, administrators and independently maintained clients. The owner dashboard and administration console use the management API. External clients will submit observations through the ingestion API. Mobile apps, gateways, firmware and public SDKs have separate repositories.

```mermaid
flowchart LR
    Owner[Owner dashboard] --> API[Management API]
    Admin[Admin console] --> API
    Client[External client] --> Ingest[Ingestion API]
    API --> PG[(PostgreSQL)]
    API --> Redis[(Redis)]
    Ingest --> Queue[NATS JetStream]
    Queue --> Worker[Processing worker]
    Worker --> PG
    Worker --> History[(Historical storage)]
```

The current foundation starts application and service shells, checks dependencies and establishes shared conventions. The future flow will acknowledge accepted submissions after durable queue publication, process reports asynchronously and support idempotent retries. These are design intentions and need implementation and load verification.

Go services are separated into management API, ingestion API, worker and notification processes. Shared platform packages contain configuration, connection handling, HTTP conventions, logging, health and lifecycle support. Future business modules should own their rules and data access. Next.js apps share UI and API tooling.

PostgreSQL is the transactional store. Redis supports transient cache and rate limit data. JetStream supports asynchronous processing. ClickHouse is an optional future history store and Keycloak is an optional identity provider. Their presence in development infrastructure does not imply completed product integration.

## Capacity target

The design target is one million active tags, each producing one accepted observation every five minutes. This corresponds to approximately 3,333 accepted reports per second and 288 million per day. Incoming traffic may be higher because multiple clients can observe a tag. A 300-byte stored report would require approximately 2.59 TB over 30 days before indexes, replicas and backups. Capacity, latency and storage estimates require workload tests and are not current guarantees.

## Roadmap

After the developer foundation, build identity and authorization, tag ownership, relay registration, report ingestion and processing, owner views, administration, notifications, external integration contracts, then production scaling and security validation. Validate encryption and unwanted-tracking safeguards before accepting public location data.
