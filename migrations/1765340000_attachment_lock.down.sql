CREATE OR REPLACE FUNCTION check_attachment_ids() RETURNS TRIGGER AS $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM unnest(NEW.attachment_ids) AS attachment_id
    WHERE NOT EXISTS (
      SELECT 1 FROM attachments WHERE id = attachment_id
    )
  ) THEN
    RAISE EXCEPTION 'attachment_ids references a non-existent attachment'
      USING ERRCODE = 'foreign_key_violation';
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
