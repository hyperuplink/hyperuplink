package user

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
)

func (repo *Repository) HasApprovedPost(ctx context.Context, authorID uuid.UUID) (bool, error) {
	return database.Value[bool](ctx, repo.db, `SELECT EXISTS (
		SELECT 1 FROM topics WHERE author_id = $1
		AND held_at IS NULL AND deleted_at IS NULL AND spammed_at IS NULL
	) OR EXISTS (
		SELECT 1 FROM replies WHERE author_id = $1
		AND held_at IS NULL AND deleted_at IS NULL AND spammed_at IS NULL
	)`, authorID)
}

func (repo *Repository) IsNewAccount(ctx context.Context, id uuid.UUID, days int) (bool, error) {
	return database.Value[bool](ctx, repo.db, `SELECT created_at > NOW() - make_interval(days => $2)
		FROM users WHERE id = $1`, id, days)
}
