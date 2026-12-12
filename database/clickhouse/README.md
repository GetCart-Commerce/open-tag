# ClickHouse

ClickHouse runs in the optional analytics profile and reserves a place for future sighting history. The developer foundation creates no ClickHouse tables or business migrations.

Verify the running container using the configured credentials.

```bash
docker compose exec clickhouse sh -ec 'clickhouse-client --user "$CLICKHOUSE_USER" --password "$CLICKHOUSE_PASSWORD" --query "SELECT 1"'
```

Add versioned schema changes under `migrations/` when the reporting feature defines its storage model.
