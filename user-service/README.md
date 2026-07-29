# User Service

The User Service manages user accounts.

## Run

```bash
go run ./cmd/server
```

The service verifies its PostgreSQL connection during startup. Configure it with
the values in [`.env.example`](.env.example) before running the service.

| Variable | Default |
|----------|---------|
| `DB_HOST` | `localhost` |
| `DB_PORT` | `5432` |
| `DB_USER` | `postgres` |
| `DB_PASSWORD` | empty |
| `DB_NAME` | `user_service` |
| `DB_SSLMODE` | `disable` |

## Endpoints

| Method | Path | Description |
|---------|------|-------------|
| GET | /health | Service health |
