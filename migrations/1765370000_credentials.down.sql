ALTER TABLE apikeys DROP COLUMN kind;
ALTER TABLE apikeys DROP COLUMN expires_at;

ALTER TABLE users DROP COLUMN credentials_changed_at;
