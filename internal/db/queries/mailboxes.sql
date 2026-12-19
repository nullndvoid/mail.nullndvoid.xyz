-- Reads deliberately omit `password` so the hash never ends up in JSON responses.

-- name: GetMailbox :one
SELECT id, domain_id, owner_sub, local_part, quota_bytes, enabled, created_at,
       password IS NOT NULL AS has_password
FROM mailboxes WHERE id = ?;

-- name: ListMailboxes :many
SELECT id, domain_id, owner_sub, local_part, quota_bytes, enabled, created_at,
       password IS NOT NULL AS has_password
FROM mailboxes ORDER BY domain_id, local_part;

-- name: ListMailboxesByDomain :many
SELECT id, domain_id, owner_sub, local_part, quota_bytes, enabled, created_at,
       password IS NOT NULL AS has_password
FROM mailboxes WHERE domain_id = ? ORDER BY local_part;

-- name: ListMailboxesByOwner :many
SELECT id, domain_id, owner_sub, local_part, quota_bytes, enabled, created_at,
       password IS NOT NULL AS has_password
FROM mailboxes WHERE owner_sub = ? ORDER BY domain_id, local_part;

-- Application accounts (no owner); admin-only.
-- name: ListAppMailboxes :many
SELECT id, domain_id, owner_sub, local_part, quota_bytes, enabled, created_at,
       password IS NOT NULL AS has_password
FROM mailboxes WHERE owner_sub IS NULL ORDER BY domain_id, local_part;

-- password may be NULL; the mailbox can't log in until one is set.
-- name: CreateMailbox :one
INSERT INTO mailboxes (domain_id, owner_sub, local_part, password, quota_bytes, enabled)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING id, domain_id, owner_sub, local_part, quota_bytes, enabled, created_at,
          password IS NOT NULL AS has_password;

-- name: UpdateMailboxLocalPart :exec
UPDATE mailboxes SET local_part = ? WHERE id = ?;

-- name: UpdateMailboxOwner :exec
UPDATE mailboxes SET owner_sub = ? WHERE id = ?;

-- name: UpdateMailboxPassword :exec
UPDATE mailboxes SET password = ? WHERE id = ?;

-- name: UpdateMailboxQuota :exec
UPDATE mailboxes SET quota_bytes = ? WHERE id = ?;

-- name: UpdateMailboxEnabled :exec
UPDATE mailboxes SET enabled = ? WHERE id = ?;

-- name: DeleteMailbox :exec
DELETE FROM mailboxes WHERE id = ?;
