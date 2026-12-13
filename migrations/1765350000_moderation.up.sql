ALTER TABLE topics ADD COLUMN edited_at TIMESTAMP DEFAULT NULL;
ALTER TABLE topics ADD COLUMN revision INTEGER NOT NULL DEFAULT 0;
ALTER TABLE replies ADD COLUMN edited_at TIMESTAMP DEFAULT NULL;
ALTER TABLE replies ADD COLUMN revision INTEGER NOT NULL DEFAULT 0;

CREATE TABLE post_revisions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  topic_id UUID DEFAULT NULL REFERENCES topics (id) ON DELETE CASCADE,
  reply_id UUID DEFAULT NULL REFERENCES replies (id) ON DELETE CASCADE,
  revision INTEGER NOT NULL,
  editor_id UUID DEFAULT NULL REFERENCES users (id) ON DELETE SET NULL,
  name TEXT NOT NULL DEFAULT '',
  text TEXT NOT NULL,
  attachment_ids UUID [] DEFAULT NULL,
  created_at TIMESTAMP DEFAULT now(),
  CHECK ((topic_id IS NULL) <> (reply_id IS NULL))
);

CREATE INDEX idx_post_revisions_topic_id ON post_revisions (topic_id) WHERE topic_id IS NOT NULL;
CREATE INDEX idx_post_revisions_reply_id ON post_revisions (reply_id) WHERE reply_id IS NOT NULL;
CREATE INDEX idx_post_revisions_created_at ON post_revisions (created_at);

ALTER TABLE postevents ADD COLUMN resolved_at TIMESTAMP DEFAULT NULL;
ALTER TABLE postevents ADD COLUMN resolved_by UUID DEFAULT NULL REFERENCES users (id) ON DELETE SET NULL;
ALTER TABLE postevents ADD COLUMN resolution VARCHAR(16) NOT NULL DEFAULT '';

CREATE INDEX idx_postevents_open_reports ON postevents (created_at)
WHERE type = 'report' AND resolved_at IS NULL AND deleted_at IS NULL;

DROP MATERIALIZED VIEW vtopics;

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

DROP MATERIALIZED VIEW vreplies;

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
