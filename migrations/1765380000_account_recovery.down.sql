DROP TABLE IF EXISTS recovery_codes;

ALTER TABLE users DROP COLUMN email_unconfirmed_is_jid;

DROP INDEX IF EXISTS idx_users_password_reset_token;
