CREATE OR REPLACE FUNCTION check_attachment_ids() RETURNS TRIGGER AS $$
DECLARE
  wanted INTEGER;
  locked INTEGER;
BEGIN
  IF NEW.attachment_ids IS NULL OR cardinality(NEW.attachment_ids) = 0 THEN
    RETURN NEW;
  END IF;

  SELECT count(DISTINCT attachment_id) INTO wanted
  FROM unnest(NEW.attachment_ids) AS attachment_id;

  SELECT count(*) INTO locked
  FROM (
    SELECT id FROM attachments
    WHERE id = ANY(NEW.attachment_ids)
    FOR KEY SHARE
  ) AS referenced;

  IF locked < wanted THEN
    RAISE EXCEPTION 'attachment_ids references a non-existent attachment'
      USING ERRCODE = 'foreign_key_violation';
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
