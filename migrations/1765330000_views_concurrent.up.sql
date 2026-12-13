CREATE UNIQUE INDEX IF NOT EXISTS idx_vforums_id ON vforums (id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_vtopics_id ON vtopics (id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_vreplies_id ON vreplies (id);

CREATE OR REPLACE FUNCTION refresh_vforums() RETURNS TRIGGER
  AS $$
  BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY vforums;
    RETURN NULL;
  END;
$$ LANGUAGE 'plpgsql';

CREATE OR REPLACE FUNCTION refresh_vtopics() RETURNS TRIGGER
  AS $$
  BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY vtopics;
    RETURN NULL;
  END;
$$ LANGUAGE 'plpgsql';

CREATE OR REPLACE FUNCTION refresh_vreplies() RETURNS TRIGGER
  AS $$
  BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY vreplies;
    RETURN NULL;
  END;
$$ LANGUAGE 'plpgsql';

DROP TRIGGER IF EXISTS refresh_vtopics ON users;

CREATE TRIGGER refresh_vtopics
 AFTER UPDATE OF username, role, member_of, email, profile_picture, signature_text, signature_html ON users
 FOR EACH STATEMENT EXECUTE PROCEDURE refresh_vtopics();

DROP TRIGGER IF EXISTS refresh_vreplies ON users;

CREATE TRIGGER refresh_vreplies
 AFTER UPDATE OF username, role, member_of, email, profile_picture, signature_text, signature_html ON users
 FOR EACH STATEMENT EXECUTE PROCEDURE refresh_vreplies();
