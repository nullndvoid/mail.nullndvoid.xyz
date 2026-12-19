-- +goose Up
ALTER TABLE users ADD COLUMN admin BOOLEAN NOT NULL DEFAULT 0 CHECK (admin IN(0, 1));

-- +goose Down
ALTER TABLE users DROP COLUMN admin;