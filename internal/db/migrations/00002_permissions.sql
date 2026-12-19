-- +goose Up
ALTER TABLE users ADD COLUMN permissions INTEGER NOT NULL DEFAULT 0 CHECK (permissions >= 0);
-- +goose Down
ALTER TABLE users DROP COLUMN permissions;
