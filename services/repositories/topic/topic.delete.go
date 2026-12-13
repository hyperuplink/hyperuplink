package topic

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

func (repo *Repository) Delete(ctx context.Context, id uuid.UUID) (err error) {
	return txretry.Do(ctx, repo.db, func(tx *database.Tx) error {
		if _, err := database.Exec(ctx, tx, `UPDATE replies SET deleted_at = now()
			WHERE topic_id = $1 AND deleted_at IS NULL`, id); err != nil {
			return err
		}

		_, err := database.Exec(ctx, tx, `UPDATE topics SET deleted_at = now()
			WHERE id = $1 AND deleted_at IS NULL`, id)
		return err
	})
}

func (repo *Repository) DeleteUnanswered(ctx context.Context, id uuid.UUID) (deleted bool, err error) {
	affected, err := txretry.Exec(ctx, repo.db, `UPDATE topics SET deleted_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		AND NOT EXISTS (
			SELECT 1 FROM replies
			WHERE topic_id = $1 AND deleted_at IS NULL AND spammed_at IS NULL
		)`, id)
	return affected == 1, err
}
