DROP INDEX IF EXISTS idx_users_banned_until;
ALTER TABLE users DROP COLUMN ban_reason;
ALTER TABLE users DROP COLUMN banned_until;
