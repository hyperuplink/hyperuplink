DROP INDEX IF EXISTS idx_postevents_open_reports;
ALTER TABLE postevents DROP COLUMN resolution;
ALTER TABLE postevents DROP COLUMN resolved_by;
ALTER TABLE postevents DROP COLUMN resolved_at;

DROP TABLE post_revisions;

DROP MATERIALIZED VIEW vtopics;
DROP MATERIALIZED VIEW vreplies;

ALTER TABLE replies DROP COLUMN revision;
ALTER TABLE replies DROP COLUMN edited_at;
ALTER TABLE topics DROP COLUMN revision;
ALTER TABLE topics DROP COLUMN edited_at;

CREATE MATERIALIZED VIEW vtopics AS
SELECT
    t.*,
    COALESCE((SELECT COUNT(*)
      FROM replies r
      WHERE r.topic_id = t.id
        AND r.deleted_at IS NULL AND r.spammed_at IS NULL), 0) AS replies,

    (SELECT MAX(r.created_at)
     FROM replies r
     WHERE r.topic_id = t.id
       AND r.deleted_at IS NULL AND r.spammed_at IS NULL) AS "last_reply_at",

    GREATEST(
      t.created_at,
      (SELECT MAX(r.created_at)
       FROM replies r
       WHERE r.topic_id = t.id
         AND r.deleted_at IS NULL AND r.spammed_at IS NULL)
    ) AS "last_activity_at",

    COALESCE((SELECT COUNT(*)
      FROM activities a
      WHERE a.kind = 'topic_view' AND a.subject = 'topic'
        AND a.subject_id = t.id AND a.deleted_at IS NULL), 0) AS views,

    u.username AS author_username,
    u.role AS author_role,
    u.member_of AS author_member_of,
    u.email AS author_email,
    u.profile_picture AS author_profile_picture,
    u.signature_text AS author_signature_text,
    u.signature_html AS author_signature_html,
    u.created_at AS author_joined_at,

    c.Name AS category_name,
    c.Slug AS category_slug,

    f.Name AS forum_name,
    f.Slug AS forum_slug
FROM topics t
LEFT JOIN users u ON u.id = t.author_id
LEFT JOIN forums f ON f.id = t.forum_id
LEFT JOIN categories c ON c.id = f.category_id;

CREATE UNIQUE INDEX idx_vtopics_id ON vtopics (id);

CREATE INDEX idx_vtopics_fts ON vtopics
USING gin (
  to_tsvector('english', coalesce(name, '') || ' ' || coalesce(text, ''))
);

CREATE MATERIALIZED VIEW vreplies AS
SELECT
    r.*,
    u.username AS author_username,
    u.role AS author_role,
    u.member_of AS author_member_of,
    u.email AS author_email,
    u.profile_picture AS author_profile_picture,
    u.signature_text AS author_signature_text,
    u.signature_html AS author_signature_html,
    u.created_at AS author_joined_at
FROM replies r
LEFT JOIN users u ON u.id = r.author_id;

CREATE UNIQUE INDEX idx_vreplies_id ON vreplies (id);

CREATE INDEX idx_vreplies_fts ON vreplies
USING gin (
  to_tsvector('english', coalesce(text, ''))
);
