package topic

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

const existingAttachments = `(SELECT array_agg(a ORDER BY n) FROM unnest(attachment_ids) WITH ORDINALITY AS u(a, n)
	WHERE EXISTS (SELECT 1 FROM attachments WHERE id = a))`

type Edit struct {
	Name          string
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
			SELECT id, revision, name, text, attachment_ids FROM topics
			WHERE id = $1 AND revision = $2 AND deleted_at IS NULL
			FOR UPDATE
		), changed AS (
			UPDATE topics t SET
				 name =           $4
				,text =           $5
				,html =           $6
				,attachment_ids = $7
				,edited_at =      now()
				,updated_at =     now()
				,revision =       t.revision + 1
			FROM old WHERE t.id = old.id
			RETURNING t.id
		)
		INSERT INTO post_revisions (topic_id, revision, editor_id, name, text, attachment_ids)
		SELECT old.id, old.revision, $3, COALESCE(old.name, ''), old.text, old.attachment_ids
		FROM old JOIN changed ON changed.id = old.id`,
		id,
		revision,
		editorID,
		edit.Name,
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
	_, err = txretry.Exec(ctx, repo.db, `UPDATE topics SET spammed_at = now()
		WHERE id = $1 AND spammed_at IS NULL`, id)
	return err
}

func (repo *Repository) SetLocked(ctx context.Context, id uuid.UUID, locked bool) (err error) {
	_, err = txretry.Exec(ctx, repo.db, `UPDATE topics
		SET locked_at = CASE WHEN $2 THEN COALESCE(locked_at, now()) END
		WHERE id = $1`, id, locked)
	return err
}

func (repo *Repository) SetPinned(ctx context.Context, id uuid.UUID, pinned bool) (err error) {
	_, err = txretry.Exec(ctx, repo.db, `UPDATE topics SET pinned = $2 WHERE id = $1`, id, pinned)
	return err
}

func (repo *Repository) Restore(ctx context.Context, id uuid.UUID) (err error) {
	return txretry.DoOnConflict(ctx, repo.db, func(tx *database.Tx) error {
		top, err := database.Row[struct {
			ForumID   uuid.UUID
			Slug      string
			IsDeleted bool
		}](ctx, tx, `SELECT forum_id, COALESCE(slug, '') AS slug, deleted_at IS NOT NULL AS is_deleted
			FROM topics WHERE id = $1 FOR UPDATE`, id)
		if err != nil {
			return err
		}

		slug := top.Slug
		if top.IsDeleted {
			if slug, err = freeSlug(ctx, tx, top.ForumID, top.Slug, id); err != nil {
				return err
			}
		}

		if _, err = database.Exec(ctx, tx, `UPDATE replies SET deleted_at = NULL,
			attachment_ids = `+existingAttachments+`
			WHERE topic_id = $1 AND deleted_at IS NOT NULL
			AND deleted_at = (SELECT deleted_at FROM topics WHERE id = $1)`, id); err != nil {
			return err
		}

		_, err = database.Exec(ctx, tx, `UPDATE topics SET deleted_at = NULL, spammed_at = NULL, slug = $2,
			attachment_ids = `+existingAttachments+`
			WHERE id = $1`, id, slug)
		return err
	})
}

func (repo *Repository) Approve(ctx context.Context, id uuid.UUID) (approved bool, err error) {
	affected, err := txretry.Exec(ctx, repo.db, `UPDATE topics SET held_at = NULL, updated_at = NOW()
		WHERE id = $1 AND held_at IS NOT NULL AND deleted_at IS NULL`, id)
	return affected == 1, err
}
