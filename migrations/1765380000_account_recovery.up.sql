CREATE INDEX IF NOT EXISTS idx_users_password_reset_token ON users (
  password_reset_token
) WHERE password_reset_token <> '';

ALTER TABLE users ADD COLUMN email_unconfirmed_is_jid BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE users SET email_unconfirmed_is_jid = email_is_jid WHERE email_unconfirmed <> '';

CREATE TABLE recovery_codes (
  user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  code_hash VARCHAR(64) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
  PRIMARY KEY (user_id, code_hash)
);
