CREATE TABLE renamed_usernames (
  user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  old_username VARCHAR(32) NOT NULL,
  renamed_at TIMESTAMP DEFAULT (NOW() AT TIME ZONE 'UTC')
);

DROP INDEX IF EXISTS idx_users_username;

WITH ranked AS (
  SELECT
    id,
    username,
    ROW_NUMBER() OVER (
      PARTITION BY lower(username)
      ORDER BY (deleted_at IS NULL) DESC, created_at, id
    ) AS rank
  FROM users
), targets AS (
  SELECT id, username FROM ranked
  WHERE rank > 1
  OR username !~ '^[A-Za-z0-9][A-Za-z0-9_.-]{1,31}$'
), logged AS (
  INSERT INTO renamed_usernames (user_id, old_username)
  SELECT id, username FROM targets
)
UPDATE users u SET username =
  left(
    COALESCE(
      NULLIF(regexp_replace(
        regexp_replace(t.username, '[^A-Za-z0-9_.-]', '', 'g'),
        '^[^A-Za-z0-9]+', ''
      ), ''),
      'user'
    ),
    23
  ) || '-' || left(replace(uuid_generate_v4()::text, '-', ''), 8)
FROM targets t
WHERE u.id = t.id;

DO $$
BEGIN
  LOOP
    UPDATE users u SET username =
      left(u.username, length(u.username) - 8) || left(replace(uuid_generate_v4()::text, '-', ''), 8)
    FROM renamed_usernames r
    WHERE u.id = r.user_id
    AND EXISTS (
      SELECT 1 FROM users o
      WHERE o.id <> u.id AND lower(o.username) = lower(u.username)
    );
    EXIT WHEN NOT FOUND;
  END LOOP;
END $$;

CREATE UNIQUE INDEX idx_users_username ON users (
  lower(username)
);
