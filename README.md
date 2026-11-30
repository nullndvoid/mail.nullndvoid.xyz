# mail.nullndvoid.xyz

A web app to manage email accounts and possibly do webmail later.

# Software Stack

Go `fiber` server, `sqlite3` DBMS. Migrations are handled by `goose`, and CRUD boilerplate is handled by `sqlc`.

Identity management is using OIDC, talking to a local container running [kanidm](https://kanidm.com), I just cache updated information in DBMS on fresh logins.

I am also running Postfix and Dovecot, and our DBMS acts as the source of truth for both on my server.

# Setup Instructions

- Create a .env file with desired DATABASE_URI.
- Install sqlc, e.g. `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- Run `docker compose -f compose.yaml up -d` to start the release container.
  - Or run `docker compose -f compose.yaml -f compose.dev.yaml up -d` to start a development
    container with hot reloading enabled.

## Seeding the DB

To add some test data to the DB, run:

```
docker compose -f compose.yaml -f compose.dev.yaml up --build -d
sqlite3 data/main.db < db/seed/dev.sql
```

# Environment Variables

- `DATABASE_URI`: The URI to the database file. This should be a path. **Required**.
- `SERVER_ADDRESS`: The address to pass to Fiber. Not required, but will default to `:3000`.
- `SHUTDOWN_TIMEOUT_SECS`: The number of seconds to wait for graceful cleanup before forced exit.
- `SUPPRESS_DOTENV_ERROR`: Used in Docker since there's no point copying .env over when Docker Compose exists.
- `DEV_UID` / `DEV_GID`: Dev container only. The user and group the container runs as, so files it writes to `data/` and `tmp/`.
