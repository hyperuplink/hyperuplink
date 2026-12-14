CREATE TABLE retired_usernames (
  username_hash VARCHAR(64) PRIMARY KEY,
  retired_at TIMESTAMP NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);
