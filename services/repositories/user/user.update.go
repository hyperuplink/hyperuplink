package user

import (
	"context"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (repo *Repository) Update(ctx context.Context, model *user.User) (err error) {
	_, err = database.Exec(ctx, repo.db, `UPDATE users SET
		 username =                    $1
		,role =                        $2
		,member_of =                   $3
		,password =                    $4
		,password_reset_token =        $5
		,password_reset_sent_at =      $6
		,email =                       $7
		,email_unconfirmed =           $8
		,email_confirmation_token =    $9
		,email_confirmation_sent_at = $10
		,email_confirmed_at =         $11
		,language =                   $12
		,timezone =                   $13
		,otp_enabled =                $14
		,otp_secret =                 $15
		,otp_timestep =               $16
		,sign_in_last_at =            $17
		,sign_in_failed_attempts =    $18
		,sign_in_locked_at =          $19
		,sign_in_unlock_token =       $20
		,profile_picture =            $21
		,signature_text =             $22
		,signature_html =             $23
		,created_at =                 $24
		,updated_at =                 $25
		,confirmed_at =               $26
		,banned_at =                  $27
		,deleted_at =                 $28
		WHERE id =                    $29`,
		model.Username,
		model.Role,
		model.MemberOf,
		model.Password,
		model.PasswordResetToken,
		model.PasswordResetSentAt,
		model.Email,
		model.EmailUnconfirmed,
		model.EmailConfirmationToken,
		model.EmailConfirmationSentAt,
		model.EmailConfirmedAt,
		model.Language,
		model.Timezone,
		model.OTPEnabled,
		model.OTPSecret,
		model.OTPTimestep,
		model.SignInLastAt,
		model.SignInFailedAttempts,
		model.SignInLockedAt,
		model.SignInUnlockToken,
		model.ProfilePicture,
		model.SignatureText,
		model.SignatureHTML,
		model.CreatedAt,
		model.UpdatedAt,
		model.ConfirmedAt,
		model.BannedAt,
		model.DeletedAt,
		// WHERE id =
		model.ID,
	)
	return err
}

func (repo *Repository) SetEmailConfirmation(ctx context.Context, model *user.User) (err error) {
	_, err = database.Exec(ctx, repo.db, `UPDATE users SET
		 email =                       $1
		,email_unconfirmed =           $2
		,email_confirmation_token =    $3
		,email_confirmation_sent_at =  $4
		,email_confirmed_at =          $5
		,confirmed_at =                $6
		,updated_at =                  NOW()
		WHERE id =                     $7`,
		model.Email,
		model.EmailUnconfirmed,
		model.EmailConfirmationToken,
		model.EmailConfirmationSentAt,
		model.EmailConfirmedAt,
		model.ConfirmedAt,
		model.ID,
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
		,email_unconfirmed =        ''
		,email_confirmation_token = ''
		,email_confirmed_at =       $2
		,confirmed_at =             COALESCE(confirmed_at, $2)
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
