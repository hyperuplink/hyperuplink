DROP INDEX IF EXISTS idx_users_email;

ALTER TABLE users ALTER COLUMN email_confirmation_token TYPE VARCHAR(64);
ALTER TABLE users ALTER COLUMN password_reset_token TYPE VARCHAR(64);

UPDATE users SET
  email_unconfirmed = CASE
    WHEN email_unconfirmed = '' THEN email
    ELSE email_unconfirmed
  END,
  email = '',
  email_confirmation_token = '',
  email_confirmation_sent_at = NOW() AT TIME ZONE 'UTC'
WHERE confirmed_at IS NULL;

UPDATE users u SET email = ''
WHERE u.deleted_at IS NULL AND u.email <> '' AND EXISTS (
  SELECT 1 FROM users o
  WHERE o.deleted_at IS NULL AND o.id <> u.id AND o.email <> ''
  AND lower(o.email) = lower(u.email)
  AND (o.created_at < u.created_at OR (o.created_at = u.created_at AND o.id < u.id))
);

UPDATE users u SET email_unconfirmed = ''
WHERE u.deleted_at IS NULL AND u.email_unconfirmed <> '' AND EXISTS (
  SELECT 1 FROM users o
  WHERE o.deleted_at IS NULL AND o.id <> u.id AND o.email_unconfirmed <> ''
  AND lower(o.email_unconfirmed) = lower(u.email_unconfirmed)
  AND (o.created_at > u.created_at OR (o.created_at = u.created_at AND o.id > u.id))
);

CREATE UNIQUE INDEX idx_users_email ON users (
  lower(email)
) WHERE deleted_at IS NULL AND email <> '';

CREATE UNIQUE INDEX idx_users_email_unconfirmed ON users (
  lower(email_unconfirmed)
) WHERE deleted_at IS NULL AND email_unconfirmed <> '';

CREATE INDEX idx_users_email_confirmation_token ON users (
  email_confirmation_token
) WHERE email_confirmation_token <> '';
