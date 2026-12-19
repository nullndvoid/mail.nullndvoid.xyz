-- Called after every successful OIDC login to create or refresh the cached profile.
-- name: UpsertUser :one
INSERT INTO users (sub, username, display_name, last_login_at)
VALUES (?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT (sub) DO UPDATE SET
  username      = excluded.username,
  display_name  = excluded.display_name,
  last_login_at = excluded.last_login_at
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE sub = ?;

-- name: ListUsers :many
SELECT * FROM users ORDER BY username;

-- name: UpdateUserEnabled :exec
UPDATE users SET enabled = ? WHERE sub = ?;

-- Fails while the user still owns mailboxes (FK without cascade); their aliases are removed.
-- name: DeleteUser :exec
DELETE FROM users WHERE sub = ?;

-- name: IsAdmin :one
SELECT admin FROM users WHERE sub = ?;
