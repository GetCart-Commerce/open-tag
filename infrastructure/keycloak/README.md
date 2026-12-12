# Keycloak development service

The `auth` Compose profile runs a local Keycloak instance. `make dev-full` starts this profile with the rest of the development stack. Sign in to the Keycloak admin console at `http://localhost:8180/admin/` with the development credentials from your local `.env`. Docker preserves local realm changes in the Keycloak data volume.

The identity milestone owns realm configuration, OpenID Connect clients, roles, and application sign-in.
