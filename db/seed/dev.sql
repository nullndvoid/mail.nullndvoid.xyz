-- Covers cases the mail_ views must filter out. Expected results:
--   mail_domains:   example.test
--   mail_mailboxes: auth@, noreply@, admin@, friend@ (all @example.test)
--   mail_aliases:   postmaster@ -> admin@, @example.test -> admin@ (wildcard),
--                   shop@ -> friend@ and shop@ -> friend@elsewhere.test
-- TODO: Write some tests to prevent regressions because the views should do most
--       of the heavy lifting for Postfix and Dovecot.

PRAGMA foreign_keys = ON;
BEGIN;

DELETE FROM aliases;
DELETE FROM mailboxes;
DELETE FROM users;
DELETE FROM domains;

INSERT INTO domains (id, name, enabled) VALUES
  (1, 'example.test',  1),
  (2, 'disabled.test', 0);

INSERT INTO users (sub, username, display_name, enabled) VALUES
  ('00000000-0000-0000-0000-000000000001', 'admin',  'nullndvoid',  1),
  ('00000000-0000-0000-0000-000000000002', 'friend', 'cosi', 1),
  ('00000000-0000-0000-0000-000000000003', 'rm-me',   'zxq5', 0);

INSERT INTO mailboxes (domain_id, owner_sub, local_part, password, quota_bytes, enabled) VALUES
  (1, NULL,                                   'auth',    '{PLAIN}password', 0,          1),  -- app account
  (1, NULL,                                   'noreply', '{PLAIN}password', 0,          1),  -- app account
  (1, '00000000-0000-0000-0000-000000000001', 'admin',   '{PLAIN}password', 0,          1),
  (1, '00000000-0000-0000-0000-000000000002', 'friend',  '{PLAIN}password', 1073741824, 1),  -- 1 GiB quota
  (1, '00000000-0000-0000-0000-000000000002', 'newbie',  NULL,              0,          1),  -- no password yet: hidden
  (1, '00000000-0000-0000-0000-000000000003', 'rm-me',    '{PLAIN}password', 0,          1), -- owner disabled: hidden
  (1, NULL,                                   'off',     '{PLAIN}password', 0,          0),  -- mailbox disabled: hidden
  (2, NULL,                                   'ghost',   '{PLAIN}password', 0,          1);  -- domain disabled: hidden

INSERT INTO aliases (domain_id, owner_sub, local_part, destination, enabled) VALUES
  (1, NULL,                                   'postmaster', 'admin@example.test',     1),
  (1, NULL,                                   '',           'admin@example.test',     1), -- wildcard
  (1, '00000000-0000-0000-0000-000000000002', 'shop',       'friend@example.test',    1),
  (1, '00000000-0000-0000-0000-000000000002', 'shop',       'friend@elsewhere.test',  1), -- two destinations
  (1, '00000000-0000-0000-0000-000000000003', 'gone-alias', 'admin@example.test',     1), -- owner disabled: hidden
  (1, NULL,                                   'paused',     'admin@example.test',     0), -- alias disabled: hidden
  (2, NULL,                                   'abuse',      'admin@example.test',     1); -- domain disabled: hidden

COMMIT;
