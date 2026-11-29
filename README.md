# mail.nullndvoid.xyz

A web app to manage email accounts and possibly do webmail later.

# Setup Instructions

- Create a .env file with desired DATABASE_URI.
- Run `docker compose -f compose.yaml up -d` to start the release container.
  - Or run `docker compose -f compose.yaml -f compose.dev.yaml up -d` to start a development
    container with hot reloading enabled.

# Environment Variables

- `DATABASE_URI`: The URI to the database file. This should be a path. **Required**.
- `SERVER_ADDRESS`: The address to pass to Fiber. Not required, but will default to `:3000`.
- `SHUTDOWN_TIMEOUT_SECS`: The number of seconds to wait for graceful cleanup before forced exit.
- `SUPPRESS_DOTENV_ERROR`: Used in Docker since there's no point copying .env over when Docker Compose exists.
