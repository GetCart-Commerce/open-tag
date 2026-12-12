# Deploy the developer foundation with Coolify

Create a Docker Compose resource from this repository and set the Compose location to `/compose.production.yaml`. Coolify builds the images from the repository. Set separate resource names when deploying more than one environment.

Generate independent random hexadecimal passwords for `OPEN_TAG_PROD_POSTGRES_PASSWORD`, `OPEN_TAG_PROD_REDIS_PASSWORD`, and `OPEN_TAG_PROD_NATS_PASSWORD`. Set the values as runtime variables in the Coolify resource. Hexadecimal passwords can be used as-is in the internal connection URLs. Keep deployment variables in Coolify's secret store.

The Compose file keeps database, Redis, JetStream, worker health, and metrics ports on the private container network. For an internal preview, configure the proxy to route to the service and internal port in this table.

| Surface | Compose service | Port |
| --- | --- | --- |
| Owner dashboard | `dashboard` | 3000 |
| Admin console | `admin` | 3001 |
| Developer documentation | `docs` | 3002 |
| Management API | `api` | 8080 |
| Ingestion API | `ingestion` | 8081 |

The web shells and infrastructure routes are temporarily unauthenticated. Restrict access to development users through the deployment's access controls until the identity milestone is complete. Phase 0 uses single-instance services and named local volumes. Configure backups and restore verification before storing production data.

Set `DOCS_URL` to the browser-facing HTTPS origin for the documentation app.
