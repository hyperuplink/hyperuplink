package reply

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

func (repo *Repository) Delete(ctx context.Context, id uuid.UUID) (err error) {
	_, err = txretry.Exec(ctx, repo.db, `UPDATE replies SET deleted_at = now()
		WHERE id = $1 AND deleted_at IS NULL`, id)
	return err
}
