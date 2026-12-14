package topic

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/vtopic"
)

func (repo *Repository) VHeld(ctx context.Context, categoryIDs []uuid.UUID, limit int) ([]vtopic.VTopic, error) {
	return database.Rows[vtopic.VTopic](ctx, repo.db, `SELECT vt.* FROM vtopics vt
		JOIN forums f ON f.id = vt.forum_id
		WHERE vt.held_at IS NOT NULL AND vt.deleted_at IS NULL AND vt.spammed_at IS NULL
		AND f.deleted_at IS NULL
		AND ($1::uuid[] IS NULL OR f.category_id = ANY($1))
		ORDER BY vt.held_at ASC LIMIT $2`, categoryIDs, limit)
}
