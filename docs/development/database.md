# Database development

PostgreSQL holds transactional data. Schema changes use versioned Goose migrations in `database/postgres/migrations`. Use `make migrate` to apply pending migrations and `make migrate-status` to inspect status. The foundation migration creates the `open_tag` schema and a `platform_metadata` table used by the development fixture. Do not edit an applied migration. Add a subsequent migration instead. Test migrations against an empty database and an existing schema where applicable.

Use pgx for connection management and sqlc for typed queries. Keep SQL queries with the owning domain and regenerate bindings using `make generate`. Use explicit transactions where changes must succeed together and propagate request contexts. Avoid unbounded queries and add indexes for measured access patterns.

Redis holds disposable transient state. NATS JetStream is intended for durable asynchronous work. ClickHouse is optional infrastructure for future historical data. Their availability in development does not imply business processing has been implemented.
