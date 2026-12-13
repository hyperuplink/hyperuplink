DROP INDEX IF EXISTS idx_users_email_confirmation_token;
DROP INDEX IF EXISTS idx_users_email_unconfirmed;
DROP INDEX IF EXISTS idx_users_email;

UPDATE users SET email = email_unconfirmed
WHERE confirmed_at IS NULL AND email = '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (
  email
) WHERE deleted_at IS NULL;

UPDATE users SET email_confirmation_token = '', password_reset_token = '';

ALTER TABLE users ALTER COLUMN password_reset_token TYPE VARCHAR(32);
ALTER TABLE users ALTER COLUMN email_confirmation_token TYPE VARCHAR(32);
