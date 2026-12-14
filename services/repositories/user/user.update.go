package user

import (
	"context"
	"slices"
	"time"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (repo *Repository) exec(ctx context.Context, sql string, args ...any) (err error) {
	_, err = database.Exec(ctx, repo.db, sql, args...)
	return err
}

func (repo *Repository) SetPassword(ctx context.Context, id uuid.UUID, hash string) (credentialsAt pgtype.Timestamp, err error) {
	return database.Value[pgtype.Timestamp](ctx, repo.db, `UPDATE users
		SET password = $2, credentials_changed_at = (NOW() AT TIME ZONE 'UTC'), updated_at = NOW()
		`+dropAddressChange+`
		WHERE id = $1 RETURNING credentials_changed_at`, id, hash)
}

func (repo *Repository) Rehash(ctx context.Context, id uuid.UUID, old string, hash string) error {
	return repo.exec(ctx, `UPDATE users SET password = $3 WHERE id = $1 AND password = $2`, id, old, hash)
}

func (repo *Repository) SetGroups(ctx context.Context, id uuid.UUID, memberOf []string) error {
	return repo.exec(ctx, `UPDATE users SET member_of = $2, updated_at = NOW() WHERE id = $1`,
		id, memberOf)
}

func (repo *Repository) SetPicture(ctx context.Context, id uuid.UUID, picture string) error {
	return repo.exec(ctx, `UPDATE users SET profile_picture = $2, updated_at = NOW() WHERE id = $1`,
		id, picture)
}

func (repo *Repository) SetSignature(ctx context.Context, id uuid.UUID, text string, html string) error {
	return repo.exec(ctx, `UPDATE users SET signature_text = $2, signature_html = $3, updated_at = NOW() WHERE id = $1`,
		id, text, html)
}

func (repo *Repository) SetPreferences(ctx context.Context, id uuid.UUID, language string, timezone string) error {
	return repo.exec(ctx, `UPDATE users SET language = $2, timezone = $3, updated_at = NOW() WHERE id = $1`,
		id, language, timezone)
}

func (repo *Repository) SetOTP(ctx context.Context, model *user.User, recoveryHashes []string) (credentialsAt pgtype.Timestamp, err error) {
	err = txretry.Do(ctx, repo.db, func(tx *database.Tx) error {
		var werr error
		credentialsAt, werr = database.Value[pgtype.Timestamp](ctx, tx, `UPDATE users SET
			 otp_enabled =  $2
			,otp_secret =   $3
			,otp_timestep = $4
			,credentials_changed_at = CASE WHEN otp_enabled IS DISTINCT FROM $2
				THEN (NOW() AT TIME ZONE 'UTC') ELSE credentials_changed_at END
			,updated_at =   NOW()
			`+dropAddressChange+`
			WHERE id = $1 AND otp_enabled IS DISTINCT FROM $2
			RETURNING credentials_changed_at`,
			model.ID, model.OTPEnabled, model.OTPSecret, model.OTPTimestep)
		if werr != nil {
			return werr
		}
		return writeRecoveryCodes(ctx, tx, model.ID, recoveryHashes)
	})
	return credentialsAt, err
}

func (repo *Repository) SetBanned(
	ctx context.Context,
	id uuid.UUID,
	at pgtype.Timestamp,
	until pgtype.Timestamp,
	reason string,
) error {
	return repo.exec(ctx, `UPDATE users SET
		 banned_at =    $2
		,banned_until = $3
		,ban_reason =   $4
		,updated_at =   NOW()
		WHERE id = $1`,
		id, at, until, reason)
}

func (repo *Repository) LiftExpiredBans(ctx context.Context) (lifted []string, err error) {
	return database.Values[string](ctx, repo.db, `UPDATE users SET
		 banned_at =    NULL
		,banned_until = NULL
		,ban_reason =   ''
		,updated_at =   NOW()
		WHERE banned_until IS NOT NULL AND banned_until <= (NOW() AT TIME ZONE 'UTC')
		RETURNING username`)
}

func (repo *Repository) SetDeleted(ctx context.Context, id uuid.UUID, at pgtype.Timestamp) error {
	return repo.exec(ctx, `UPDATE users SET deleted_at = $2, updated_at = NOW() WHERE id = $1`,
		id, at)
}

func (repo *Repository) SetEmailConfirmation(ctx context.Context, model *user.User) (err error) {
	_, err = database.Exec(ctx, repo.db, `UPDATE users SET
		 email =                       $1
		,email_unconfirmed =           $2
		,email_confirmation_token =    $3
		,email_confirmation_sent_at =  $4
		,email_confirmed_at =          $5
		,confirmed_at =                $6
		,email_is_jid =                $8
		,email_unconfirmed_is_jid =    $9
		,updated_at =                  NOW()
		WHERE id =                     $7`,
		model.Email,
		model.EmailUnconfirmed,
		model.EmailConfirmationToken,
		model.EmailConfirmationSentAt,
		model.EmailConfirmedAt,
		model.ConfirmedAt,
		model.ID,
		model.EmailIsJID,
		model.EmailUnconfirmedIsJID,
	)
	return err
}

func (repo *Repository) SetRole(ctx context.Context, id uuid.UUID, role user.Role) (err error) {
	_, err = database.Exec(ctx, repo.db, `UPDATE users SET
		 role =       $1
		,updated_at = NOW()
		WHERE id =    $2`,
		role,
		id,
	)
	return err
}

func (repo *Repository) IssueConfirmationToken(
	ctx context.Context,
	id uuid.UUID,
	tokenHash string,
	sentAt time.Time,
	dueBefore time.Time,
) (issued bool, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE users SET
		 email_confirmation_token =   $1
		,email_confirmation_sent_at = $2
		,updated_at =                 NOW()
		WHERE id = $3
		AND confirmed_at IS NULL
		AND email_unconfirmed <> ''
		AND (email_confirmation_sent_at IS NULL OR email_confirmation_sent_at <= $4)`,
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

func (repo *Repository) ConfirmPending(
	ctx context.Context,
	model *user.User,
	tokenHash string,
) (confirmed bool, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE users SET
		 email =                    $1
		,email_is_jid =             email_unconfirmed_is_jid
		,email_unconfirmed =        ''
		,email_unconfirmed_is_jid = FALSE
		,email_confirmation_token = ''
		,email_confirmed_at =       $2
		,confirmed_at =             COALESCE(confirmed_at, $2)
		,password_reset_token =     ''
		,password_reset_sent_at =   NULL
		,updated_at =               NOW()
		WHERE id = $3
		AND email_confirmation_token = $4
		AND email_confirmation_token <> ''`,
		model.Email,
		model.EmailConfirmedAt,
		model.ID,
		tokenHash,
	)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() == 1, nil
}

func (repo *Repository) AcceptOTPStep(ctx context.Context, id uuid.UUID, step int64) (accepted bool, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE users SET otp_last_step = $2
		WHERE id = $1 AND otp_last_step < $2`,
		id,
		step,
	)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() == 1, nil
}

func (repo *Repository) asActiveAdmin(
	ctx context.Context,
	actorID uuid.UUID,
	write func(tx *database.Tx) error,
) error {
	return txretry.Do(ctx, repo.db, func(tx *database.Tx) error {
		admins, err := database.Values[uuid.UUID](ctx, tx, `SELECT id FROM users
			WHERE role = 'admin' AND banned_at IS NULL AND deleted_at IS NULL
			ORDER BY id FOR NO KEY UPDATE`)
		if err != nil {
			return err
		}
		if !slices.Contains(admins, actorID) {
			return errs.ErrForbidden
		}
		return write(tx)
	})
}

func (repo *Repository) BanAs(
	ctx context.Context,
	actorID uuid.UUID,
	id uuid.UUID,
	at pgtype.Timestamp,
	until pgtype.Timestamp,
	reason string,
) error {
	return repo.asActiveAdmin(ctx, actorID, func(tx *database.Tx) error {
		_, err := database.Exec(ctx, tx, `UPDATE users SET
			 banned_at =    $2
			,banned_until = $3
			,ban_reason =   $4
			,updated_at =   NOW()
			WHERE id = $1`,
			id, at, until, reason)
		return err
	})
}

func (repo *Repository) DeleteAs(ctx context.Context, actorID uuid.UUID, id uuid.UUID, at pgtype.Timestamp) error {
	return repo.asActiveAdmin(ctx, actorID, func(tx *database.Tx) error {
		_, err := database.Exec(ctx, tx, `UPDATE users SET deleted_at = $2, updated_at = NOW() WHERE id = $1`,
			id, at)
		return err
	})
}
