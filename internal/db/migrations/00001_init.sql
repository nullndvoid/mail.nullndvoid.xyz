-- +goose Up
CREATE TABLE domains (
  id         INTEGER PRIMARY KEY,
  name       TEXT    NOT NULL UNIQUE CHECK (name = lower(name) AND name <> ''),
  enabled    BOOLEAN NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  created_at TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Web UI users. Cache refreshed on each OIDC login so mailboxes/aliases have something to belong to.
CREATE TABLE users (
  sub           TEXT    PRIMARY KEY,              -- Kanidm OIDC `sub` claim (stable UUID)
  username      TEXT    NOT NULL,                 -- preferred_username at last login, display only
  display_name  TEXT    NOT NULL DEFAULT '',
  enabled       BOOLEAN NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)), -- 0 = all their mail is off
  created_at    TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  last_login_at TEXT
);

-- SMTP/IMAP logins. owner_sub NULL = application account (auth@, matrix-noreply@).
CREATE TABLE mailboxes (
  id          INTEGER PRIMARY KEY,
  domain_id   INTEGER NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
  -- No cascade: deleting a user must not silently orphan mail on disk; remove mailboxes first.
  owner_sub   TEXT    REFERENCES users(sub),
  local_part  TEXT    NOT NULL CHECK (local_part = lower(local_part) AND local_part <> '' AND instr(local_part, '@') = 0),
  password    TEXT,                                                -- Dovecot scheme-prefixed hash; NULL = login disabled
  quota_bytes INTEGER NOT NULL DEFAULT 0 CHECK (quota_bytes >= 0), -- 0 = unlimited
  enabled     BOOLEAN NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  created_at  TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (domain_id, local_part)
);
CREATE INDEX mailboxes_owner ON mailboxes(owner_sub);

-- local_part '' = wildcard for the domain.
-- destination: a mailbox on this server or an external address.
-- owner_sub NULL = admin-managed (postmaster@, abuse@, ...).
CREATE TABLE aliases (
  id          INTEGER PRIMARY KEY,
  domain_id   INTEGER NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
  owner_sub   TEXT    REFERENCES users(sub) ON DELETE CASCADE,
  local_part  TEXT    NOT NULL CHECK (local_part = lower(local_part) AND instr(local_part, '@') = 0),
  destination TEXT    NOT NULL CHECK (destination LIKE '_%@_%'),
  enabled     BOOLEAN NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  created_at  TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (domain_id, local_part, destination)
);
CREATE INDEX aliases_owner ON aliases(owner_sub);

-- Read-only interface for Postfix/Dovecot. Not to be used in this application.
CREATE VIEW mail_domains AS
  SELECT name FROM domains WHERE enabled;

CREATE VIEW mail_mailboxes AS
  SELECT m.local_part || '@' || d.name AS address, m.password, m.quota_bytes
  FROM mailboxes m
  JOIN domains d ON d.id = m.domain_id
  LEFT JOIN users u ON u.sub = m.owner_sub
  WHERE m.enabled AND d.enabled AND m.password IS NOT NULL
    AND (m.owner_sub IS NULL OR u.enabled);

CREATE VIEW mail_aliases AS
  SELECT al.local_part || '@' || d.name AS address, al.destination
  FROM aliases al
  JOIN domains d ON d.id = al.domain_id
  LEFT JOIN users u ON u.sub = al.owner_sub
  WHERE al.enabled AND d.enabled
    AND (al.owner_sub IS NULL OR u.enabled);

-- +goose Down
DROP VIEW mail_aliases;
DROP VIEW mail_mailboxes;
DROP VIEW mail_domains;
DROP TABLE aliases;
DROP TABLE mailboxes;
DROP TABLE users;
DROP TABLE domains;
