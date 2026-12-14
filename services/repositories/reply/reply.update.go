package reply

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

type Edit struct {
	Text          string
	HTML          string
	AttachmentIDs []uuid.UUID
}

func (repo *Repository) Edit(
	ctx context.Context,
	id uuid.UUID,
	revision int,
	editorID uuid.UUID,
	edit Edit,
) (err error) {
	affected, err := txretry.Exec(ctx, repo.db, `WITH old AS (
			SELECT id, revision, text, attachment_ids FROM replies
			WHERE id = $1 AND revision = $2 AND deleted_at IS NULL
			FOR UPDATE
		), changed AS (
			UPDATE replies r SET
				 text =           $4
				,html =           $5
				,attachment_ids = $6
				,edited_at =      now()
				,updated_at =     now()
				,revision =       r.revision + 1
			FROM old WHERE r.id = old.id
			RETURNING r.id
		)
		INSERT INTO post_revisions (reply_id, revision, editor_id, text, attachment_ids)
		SELECT old.id, old.revision, $3, old.text, old.attachment_ids
		FROM old JOIN changed ON changed.id = old.id`,
		id,
		revision,
		editorID,
		edit.Text,
		edit.HTML,
		edit.AttachmentIDs,
	)
	if err != nil {
		return err
	}
	if affected == 0 {
		return errs.ErrPostEditedMeanwhile
	}

	return nil
}

func (repo *Repository) SetSpammed(ctx context.Context, id uuid.UUID) (err error) {
	_, err = txretry.Exec(ctx, repo.db, `UPDATE replies SET spammed_at = now()
		WHERE id = $1 AND spammed_at IS NULL`, id)
	return err
}

func (repo *Repository) Restore(ctx context.Context, id uuid.UUID) (err error) {
	_, err = txretry.Exec(ctx, repo.db, `UPDATE replies SET deleted_at = NULL, spammed_at = NULL,
		attachment_ids = (SELECT array_agg(a ORDER BY n) FROM unnest(attachment_ids) WITH ORDINALITY AS u(a, n)
			WHERE EXISTS (SELECT 1 FROM attachments WHERE id = a))
		WHERE id = $1`, id)
	return err
}

func (repo *Repository) Approve(ctx context.Context, id uuid.UUID) (approved bool, err error) {
	affected, err := txretry.Exec(ctx, repo.db, `UPDATE replies SET held_at = NULL, updated_at = NOW()
		WHERE id = $1 AND held_at IS NOT NULL AND deleted_at IS NULL`, id)
	return affected == 1, err
}
