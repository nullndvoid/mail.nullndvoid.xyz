# mail.nullndvoid.xyz

A web app to manage email accounts and possibly do webmail later.

# Software Stack

Go `fiber` server, `sqlite3` DBMS. Migrations are handled by `goose`, and CRUD boilerplate is handled by `sqlc`.

Identity management is using OIDC, talking to a local container running [kanidm](https://kanidm.com), I just cache updated information in DBMS on fresh logins.

I am also running Postfix and Dovecot, and SQLite acts as the source of truth for both on my server.

# Setup Instructions

- Create a .env file with desired DATABASE_URI.
- Install sqlc, e.g. `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- Generate a self-signed certificate for development use or change the docker configs accordingly if you want to use Let's Encrypt to provision certs automatically, or another reverse proxy like Caddy.
  ```sh
  mkcert -cert-file certificate.crt  -key-file private.key \
  mail.docker.localhost "*.docker.localhost"
  mkcert -install # You may need to do more work to trust the CA in your browser.
  ```
- Run `docker compose -f compose.yaml up -d` to start the release container.
  - Or run `docker compose -f compose.yaml -f compose.dev.yaml up -d` to start a development
    container with hot reloading enabled.
- If using the dev setup, you should be able to open https://mail.docker.localhost in your browser.

## Seeding the DB

To add some test data to the DB, run:

```
docker compose -f compose.yaml -f compose.dev.yaml up --build -d
sqlite3 data/main.db < db/seed/dev.sql
```

# Environment Variables / Configuration

Most options can be passed by configuration file or the environment. For secrets, you may want to consider not passing via environment, as this may be readable by other processes on the system.

[See an example config in this repo.](./config.toml)

**Note:** `DEV_UID` / `DEV_GID` are just used to ensure your user retains ownership of the database and other files the software creates. They are only needed when running the development container.

| Environment variable      | Config key                | Default        | Required                      | Description                                                                                                                                                                            |
|---------------------------|---------------------------|----------------|-------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `MAIL_CONFIG`             | n/a (env only)            | `config.toml`  | No                            | Path to the TOML config file. Read by `main`, not by the config package.                                                                                                               |
| `ENVIRONMENT`             | n/a (env only)            | empty          | No                            | Set to `dev` (case-insensitive) to load templates from disk with reloading instead of the embedded copy.                                                                               |
| `SITE_NAME`               | `site.name`               | `Mail`         | No                            | Site name shown in templates.                                                                                                                                                          |
| `BASE_URL`                | `site.base_url`           | none           | Yes                           | Public URL of the site, for example `https://mail.docker.test`. A trailing slash is removed. The OAuth2 redirect URL is derived from it as `<base_url>/auth/callback`.                 |
| `ADMIN_NAME`              | `admin.name`              | empty          | No                            | Name of the person responsible for the site.                                                                                                                                           |
| `ADMIN_EMAIL`             | `admin.email`             | empty          | No                            | Contact address for the site admin. Validated as an email address if set.                                                                                                              |
| `SERVER_ADDRESS`          | `server.address`          | `:3000`        | No                            | Address passed to Fiber.                                                                                                                                                               |
| `SHUTDOWN_TIMEOUT`        | `server.shutdown_timeout` | `10s`          | No                            | How long to wait for graceful shutdown. Accepts Go durations such as `10s` or `1m`. Must be greater than zero.                                                                         |
| `DATABASE_URI`            | `database.path`           | `data/main.db` | No                            | Path to the SQLite database file.                                                                                                                                                      |
| `OIDC_ISSUER`             | `auth.issuer`             | none           | Yes                           | OIDC issuer URL. For Kanidm this is `https://<host>/oauth2/openid/<client_id>` with no trailing slash.                                                                                 |
| `OIDC_CLIENT_ID`          | `auth.client_id`          | none           | Yes                           | OAuth2 client ID.                                                                                                                                                                      |
| `OIDC_CLIENT_SECRET`      | n/a (env only)            | none           | One of the two secret options | OAuth2 client secret. It cannot be set in the TOML file.                                                                                                                               |
| `OIDC_CLIENT_SECRET_FILE` | `auth.client_secret_file` | none           | One of the two secret options | Path to a file containing the client secret, for example `/run/secrets/oidc_client_secret`. Surrounding whitespace is trimmed. Setting both this and `OIDC_CLIENT_SECRET` is an error. |

