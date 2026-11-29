-- name: GetDomain :one
SELECT * FROM domains WHERE id = ?;

-- name: ListDomains :many
SELECT * FROM domains ORDER BY id;

-- name: CreateDomain :one
INSERT INTO domains (name, enabled) VALUES (?, ?) RETURNING *;

-- name: UpdateDomainName :exec
UPDATE domains SET name = ? WHERE id = ?;

-- name: UpdateDomainEnabled :exec
UPDATE domains SET enabled = ? WHERE id = ?;

-- name: DeleteDomain :exec
DELETE FROM domains WHERE id = ?;
