package user

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

type Deletion struct {
	ID          uuid.UUID
	Username    string
	At          time.Time
	DeletePosts bool
}

func (repo *Repository) DeleteAccount(ctx context.Context, del Deletion) (picture string, err error) {
	err = txretry.DoOnConflict(ctx, repo.db, func(tx *database.Tx) error {
		admins, werr := database.Values[uuid.UUID](ctx, tx, `SELECT id FROM users
			WHERE role = 'admin' AND banned_at IS NULL AND deleted_at IS NULL
			ORDER BY id FOR NO KEY UPDATE`)
		if werr != nil {
			return werr
		}
		if slices.Contains(admins, del.ID) && len(admins) <= 1 {
			return errs.ErrLastAdmin
		}

		if picture, werr = database.Value[string](ctx, tx, `SELECT profile_picture FROM users
			WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, del.ID); werr != nil {
			return werr
		}

		if del.DeletePosts {
			if _, werr = database.Exec(ctx, tx, `UPDATE replies SET deleted_at = $2, updated_at = NOW()
				WHERE author_id = $1 OR (deleted_at IS NULL AND topic_id IN (
					SELECT id FROM topics WHERE author_id = $1 AND deleted_at IS NULL
				))`, del.ID, del.At); werr != nil {
				return werr
			}
			if _, werr = database.Exec(ctx, tx, `UPDATE topics SET deleted_at = $2, updated_at = NOW()
				WHERE author_id = $1`, del.ID, del.At); werr != nil {
				return werr
			}
		}

		newUsername, werr := freeDeletedUsername(ctx, tx, del.ID)
		if werr != nil {
			return werr
		}

		if _, werr = database.Exec(ctx, tx, `INSERT INTO retired_usernames (username_hash)
			VALUES ($1) ON CONFLICT DO NOTHING`, user.HashUsername(del.Username)); werr != nil {
			return werr
		}

		if _, werr = database.Exec(ctx, tx, `UPDATE users SET
			 username =                 $2
			,role =                     'user'
			,member_of =                '{}'
			,password =                 ''
			,password_reset_token =     ''
			,password_reset_sent_at =   NULL
			,email =                    ''
			,email_unconfirmed =        ''
			,email_unconfirmed_is_jid = FALSE
			,email_confirmation_token = ''
			,otp_enabled =              FALSE
			,otp_secret =               ''
			,profile_picture =          ''
			,signature_text =           ''
			,signature_html =           ''
			,language =                 'en'
			,timezone =                 'UTC'
			,credentials_changed_at =   $3
			,deleted_at =               $3
			,updated_at =               NOW()
			WHERE id = $1`, del.ID, newUsername, del.At); werr != nil {
			return werr
		}

		if _, werr = database.Exec(ctx, tx, `UPDATE apikeys SET name = '', updated_at = NOW(),
			deleted_at = COALESCE(deleted_at, NOW()) WHERE user_id = $1`, del.ID); werr != nil {
			return werr
		}
		if _, werr = database.Exec(ctx, tx, `DELETE FROM renamed_usernames WHERE user_id = $1`, del.ID); werr != nil {
			return werr
		}
		if _, werr = database.Exec(ctx, tx, `DELETE FROM recovery_codes WHERE user_id = $1`, del.ID); werr != nil {
			return werr
		}
		_, werr = database.Exec(ctx, tx, `DELETE FROM settings WHERE id = 'profile-' || $1::text`, del.ID)
		return werr
	})
	return picture, err
}

func freeDeletedUsername(ctx context.Context, tx *database.Tx, id uuid.UUID) (string, error) {
	random := make([]byte, 12)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	for _, candidate := range []string{user.DeletedUsername(id), "deleted-" + hex.EncodeToString(random)} {
		taken, err := database.Value[bool](ctx, tx, `SELECT EXISTS (
			SELECT 1 FROM users WHERE lower(username) = lower($1) AND id <> $2
		)`, candidate, id)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
	return "", errNoDeletedUsername
}

var errNoDeletedUsername = errors.New("no free deleted- username")
