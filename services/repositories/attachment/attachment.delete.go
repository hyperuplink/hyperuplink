package attachment

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
)

const unreferenced = `
	AND NOT EXISTS (SELECT 1 FROM topics t WHERE a.id = ANY(t.attachment_ids)
		AND (t.deleted_at IS NULL OR t.deleted_at > now() - interval '30 days'))
	AND NOT EXISTS (SELECT 1 FROM replies r WHERE a.id = ANY(r.attachment_ids)
		AND (r.deleted_at IS NULL OR r.deleted_at > now() - interval '30 days'))
	AND NOT EXISTS (SELECT 1 FROM post_revisions pr WHERE a.id = ANY(pr.attachment_ids)
		AND pr.created_at > now() - interval '30 days')`

func (repo *Repository) OrphansOlderThanDay(ctx context.Context, limit int) (ids []uuid.UUID, err error) {
	return database.Values[uuid.UUID](ctx, repo.db, `SELECT a.id FROM attachments a
		WHERE a.created_at < now() - interval '1 day'`+unreferenced+`
		ORDER BY a.created_at LIMIT $1`,
		limit,
	)
}

func (repo *Repository) DeleteOrphan(ctx context.Context, id uuid.UUID) (deleted bool, err error) {
	tx, err := repo.db.Tx(ctx)
	if err != nil {
		return false, database.ConvertError(err)
	}
	defer tx.End(ctx)

	if _, err = database.Exec(ctx, tx, `SELECT 1 FROM attachments WHERE id = $1 FOR UPDATE`, id); err != nil {
		return false, err
	}

	result, err := database.Exec(ctx, tx, `DELETE FROM attachments a
		WHERE a.id = $1`+unreferenced,
		id,
	)
	if err != nil {
		return false, err
	}

	if err = database.ConvertError(tx.Commit(ctx)); err != nil {
		return false, err
	}

	return result.RowsAffected() == 1, nil
}
