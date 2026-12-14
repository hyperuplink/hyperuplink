ALTER TABLE users ADD COLUMN banned_until TIMESTAMP DEFAULT NULL;
ALTER TABLE users ADD COLUMN ban_reason VARCHAR(256) NOT NULL DEFAULT '';

CREATE INDEX idx_users_banned_until ON users (banned_until) WHERE banned_until IS NOT NULL;
