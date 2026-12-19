-- name: GetAlias :one
SELECT * FROM aliases WHERE id = ?;

-- name: ListAliases :many
SELECT * FROM aliases ORDER BY domain_id, local_part, destination;

-- name: ListAliasesByDomain :many
SELECT * FROM aliases WHERE domain_id = ? ORDER BY local_part, destination;

-- All destinations for one source address (local_part '' = wildcard).
-- name: ListAliasesBySource :many
SELECT * FROM aliases WHERE domain_id = ? AND local_part = ? ORDER BY destination;

-- name: ListAliasesByOwner :many
SELECT * FROM aliases WHERE owner_sub = ? ORDER BY domain_id, local_part, destination;

-- owner_sub NULL = admin-managed (postmaster@, abuse@, ...).
-- name: CreateAlias :one
INSERT INTO aliases (domain_id, owner_sub, local_part, destination, enabled)
VALUES (?, ?, ?, ?, ?) RETURNING *;

-- name: UpdateAliasOwner :exec
UPDATE aliases SET owner_sub = ? WHERE id = ?;

-- name: UpdateAliasLocalPart :exec
UPDATE aliases SET local_part = ? WHERE id = ?;

-- name: UpdateAliasDestination :exec
UPDATE aliases SET destination = ? WHERE id = ?;

-- name: UpdateAliasEnabled :exec
UPDATE aliases SET enabled = ? WHERE id = ?;

-- name: DeleteAlias :exec
DELETE FROM aliases WHERE id = ?;
