package user

import (
	"context"
	"time"

	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (repo *Repository) DeletePendingSentBefore(ctx context.Context, before time.Time) (count int64, err error) {
	return database.Value[int64](ctx, repo.db, `WITH gone AS (
		DELETE FROM users u
		WHERE u.confirmed_at IS NULL
		AND u.role <> $2
		AND (
			u.email_confirmation_sent_at < $1
			OR (u.email_confirmation_sent_at IS NULL AND u.created_at < $1)
		)
		AND NOT EXISTS (SELECT 1 FROM topics WHERE author_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM replies WHERE author_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM attachments WHERE author_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM postevents WHERE author_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM activities WHERE actor_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM apikeys WHERE user_id = u.id)
		RETURNING u.id
	), profiles AS (
		DELETE FROM settings
		WHERE id IN (SELECT $3 || id::text FROM gone)
	)
	SELECT COUNT(*) FROM gone`,
		before,
		string(user.AdminRole),
		setting.UserProfilePrefix,
	)
}
