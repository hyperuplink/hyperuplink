package user

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
)

type StoredOTPSecret struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	OTPSecret string    `json:"otp_secret"`
}

func (repo *Repository) PlainOTPSecrets(ctx context.Context, sealedPrefix string) ([]StoredOTPSecret, error) {
	return database.Rows[StoredOTPSecret](ctx, repo.db, `SELECT id, username, otp_secret FROM users
		WHERE otp_secret <> '' AND left(otp_secret, length($1)) <> $1`, sealedPrefix)
}

func (repo *Repository) SealedOTPSecrets(ctx context.Context, sealedPrefix string) ([]StoredOTPSecret, error) {
	return database.Rows[StoredOTPSecret](ctx, repo.db, `SELECT id, username, otp_secret FROM users
		WHERE left(otp_secret, length($1)) = $1 AND deleted_at IS NULL ORDER BY username`, sealedPrefix)
}

func (repo *Repository) SealOTPSecret(ctx context.Context, id uuid.UUID, plain string, sealed string) (bool, error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE users SET otp_secret = $3
		WHERE id = $1 AND otp_secret = $2`, id, plain, sealed)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}
