package user

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

func (repo *Repository) GetByPasswordResetToken(
	ctx context.Context,
	tokenHash string,
	qo common.QueryOptions,
) (model *user.User, err error) {
	return database.Row[user.User](ctx, repo.db, qo.Query(
		`SELECT * FROM users
		WHERE password_reset_token = $1 AND password_reset_token <> ''
		AND confirmed_at IS NOT NULL`,
		common.QueryCapabilities{
			HasBanned:  true,
			HasDeleted: true,
		}),
		tokenHash,
	)
}

func (repo *Repository) IssuePasswordResetToken(
	ctx context.Context,
	id uuid.UUID,
	tokenHash string,
	sentAt time.Time,
	dueBefore time.Time,
) (issued bool, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE users SET
		 password_reset_token =   $1
		,password_reset_sent_at = $2
		,updated_at =             NOW()
		WHERE id = $3
		AND (password_reset_sent_at IS NULL OR password_reset_sent_at <= $4)`,
		tokenHash,
		sentAt,
		id,
		dueBefore,
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (repo *Repository) ResetPassword(
	ctx context.Context,
	id uuid.UUID,
	tokenHash string,
	hash string,
	sentAfter time.Time,
) (credentialsAt pgtype.Timestamp, err error) {
	return database.Value[pgtype.Timestamp](ctx, repo.db, `UPDATE users SET
		 password =               $3
		,password_reset_token =   ''
		,password_reset_sent_at = NULL
		,credentials_changed_at = (NOW() AT TIME ZONE 'UTC')
		,updated_at =             NOW()
		`+dropAddressChange+`
		WHERE id = $1
		AND password_reset_token = $2
		AND password_reset_token <> ''
		AND password_reset_sent_at > $4
		RETURNING credentials_changed_at`,
		id,
		tokenHash,
		hash,
		sentAfter,
	)
}

func (repo *Repository) IssueAddressChange(
	ctx context.Context,
	id uuid.UUID,
	address string,
	isJID bool,
	tokenHash string,
	sentAt time.Time,
	dueBefore time.Time,
) (issued bool, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE users SET
		 email_unconfirmed =          $2
		,email_unconfirmed_is_jid =   $3
		,email_confirmation_token =   $4
		,email_confirmation_sent_at = $5
		,updated_at =                 NOW()
		WHERE id = $1
		AND confirmed_at IS NOT NULL
		AND (email_confirmation_sent_at IS NULL OR email_confirmation_sent_at <= $6)`,
		id,
		address,
		isJID,
		tokenHash,
		sentAt,
		dueBefore,
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (repo *Repository) ClearAddressChangesSentBefore(ctx context.Context, before time.Time) (cleared int64, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE users SET
		 email_unconfirmed =        ''
		,email_unconfirmed_is_jid = FALSE
		,email_confirmation_token = ''
		,updated_at =               NOW()
		WHERE confirmed_at IS NOT NULL
		AND email_unconfirmed <> ''
		AND email_confirmation_sent_at < $1`,
		before,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

func (repo *Repository) ReplaceRecoveryCodes(ctx context.Context, id uuid.UUID, hashes []string) (err error) {
	return txretry.Do(ctx, repo.db, func(tx *database.Tx) error {
		if _, werr := database.Value[uuid.UUID](ctx, tx, `SELECT id FROM users
			WHERE id = $1 AND otp_enabled FOR NO KEY UPDATE`, id); werr != nil {
			return werr
		}
		return writeRecoveryCodes(ctx, tx, id, hashes)
	})
}

func writeRecoveryCodes(ctx context.Context, tx *database.Tx, id uuid.UUID, hashes []string) error {
	if _, err := database.Exec(ctx, tx, `DELETE FROM recovery_codes WHERE user_id = $1`, id); err != nil {
		return err
	}
	if len(hashes) == 0 {
		return nil
	}
	_, err := database.Exec(ctx, tx, `INSERT INTO recovery_codes (user_id, code_hash)
		SELECT $1, unnest($2::varchar[])`, id, hashes)
	return err
}

func (repo *Repository) ConsumeRecoveryCode(ctx context.Context, id uuid.UUID, hash string) (consumed bool, err error) {
	result, err := database.Exec(ctx, repo.db, `DELETE FROM recovery_codes WHERE user_id = $1 AND code_hash = $2`,
		id,
		hash,
	)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (repo *Repository) CountRecoveryCodes(ctx context.Context, id uuid.UUID) (n int, err error) {
	return database.Value[int](ctx, repo.db, `SELECT count(*)::int FROM recovery_codes WHERE user_id = $1`, id)
}

const dropAddressChange = `
	,email_unconfirmed = CASE WHEN confirmed_at IS NULL THEN email_unconfirmed ELSE '' END
	,email_unconfirmed_is_jid = CASE WHEN confirmed_at IS NULL THEN email_unconfirmed_is_jid ELSE FALSE END
	,email_confirmation_token = CASE WHEN confirmed_at IS NULL THEN email_confirmation_token ELSE '' END`
