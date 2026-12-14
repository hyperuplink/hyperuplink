package apikey

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/apikey"
)

func (repo *Repository) Delete(ctx context.Context, model *apikey.APIKey) (err error) {
	_, err = database.Exec(
		ctx,
		repo.db,
		`UPDATE apikeys SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1`,
		model.ID,
	)
	return err
}

func (repo *Repository) RevokeAllForUser(ctx context.Context, userID uuid.UUID, except uuid.UUID) (revoked int64, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE apikeys SET deleted_at = NOW(), updated_at = NOW()
		WHERE user_id = $1 AND id <> $2 AND deleted_at IS NULL`, userID, except)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

func (repo *Repository) PruneSignInKeys(ctx context.Context, userID uuid.UUID, keep int) (revoked int64, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE apikeys SET deleted_at = NOW(), updated_at = NOW()
		WHERE id IN (
			SELECT id FROM apikeys
			WHERE user_id = $1 AND kind = 'session' AND deleted_at IS NULL
			ORDER BY created_at DESC, id DESC
			OFFSET $2
		)`, userID, keep)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}
