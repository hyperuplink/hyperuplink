package topic

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

const slugAttempts = 1000

func freeSlug(ctx context.Context, tx *database.Tx, forumID uuid.UUID, slug string, except uuid.UUID) (string, error) {
	taken, err := database.Values[string](ctx, tx, `SELECT slug FROM topics
		WHERE forum_id = $1 AND deleted_at IS NULL AND id <> $3
		AND (slug = $2 OR slug LIKE $2 || '-%')`, forumID, slug, except)
	if err != nil {
		return "", err
	}

	used := map[string]bool{}
	for _, s := range taken {
		used[s] = true
	}
	if !used[slug] {
		return slug, nil
	}
	for n := 2; n < slugAttempts; n++ {
		candidate := fmt.Sprintf("%s-%d", slug, n)
		if !used[candidate] {
			return candidate, nil
		}
	}

	return fmt.Sprintf("%s-%s", slug, uuid.NewString()[:8]), nil
}

func (repo *Repository) Move(ctx context.Context, id uuid.UUID, forumID uuid.UUID) (slug string, err error) {
	err = txretry.DoOnConflict(ctx, repo.db, func(tx *database.Tx) error {
		current, err := database.Value[string](ctx, tx, `SELECT COALESCE(slug, '') FROM topics
			WHERE id = $1 FOR UPDATE`, id)
		if err != nil {
			return err
		}

		if slug, err = freeSlug(ctx, tx, forumID, current, id); err != nil {
			return err
		}

		_, err = database.Exec(ctx, tx, `UPDATE topics SET forum_id = $2, slug = $3 WHERE id = $1`,
			id, forumID, slug)
		return err
	})
	return slug, err
}
