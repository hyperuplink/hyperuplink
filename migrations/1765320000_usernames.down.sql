DROP INDEX IF EXISTS idx_users_username;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users (
  username
) WHERE deleted_at IS NULL;

DROP TABLE renamed_usernames;
