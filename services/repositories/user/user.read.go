package user

import (
	"context"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (repo *Repository) All(
	ctx context.Context,
	qo common.QueryOptions,
) (model []user.User, err error) {
	return database.Rows[user.User](ctx, repo.db, qo.Query(
		`SELECT * FROM users`,
		common.QueryCapabilities{
			HasBanned:  true,
			HasDeleted: true,
		}),
	)
}

func (repo *Repository) GetByUUID(
	ctx context.Context,
	id uuid.UUID,
	qo common.QueryOptions,
) (model *user.User, err error) {
	return database.Row[user.User](ctx, repo.db, qo.Query(
		`SELECT * FROM users WHERE id = $1`,
		common.QueryCapabilities{
			HasBanned:  true,
			HasDeleted: true,
		}),
		id,
	)
}

func (repo *Repository) GetByID(
	ctx context.Context,
	id string,
	qo common.QueryOptions,
) (model *user.User, err error) {
	var uuID uuid.UUID

	if uuID, err = uuid.Parse(id); err != nil {
		return nil, database.ConvertError(err)
	}

	return repo.GetByUUID(ctx, uuID, qo)
}

func (repo *Repository) GetByUsername(
	ctx context.Context,
	username string,
	qo common.QueryOptions,
) (model *user.User, err error) {
	return database.Row[user.User](ctx, repo.db, qo.Query(
		`SELECT * FROM users WHERE lower(username) = lower($1)`,
		common.QueryCapabilities{
			HasBanned:  true,
			HasDeleted: true,
		}),
		username,
	)
}

func (repo *Repository) GetByEmail(
	ctx context.Context,
	email string,
	qo common.QueryOptions,
) (model *user.User, err error) {
	return database.Row[user.User](ctx, repo.db, qo.Query(
		`SELECT * FROM users WHERE lower(email) = lower($1) AND email <> ''`,
		common.QueryCapabilities{
			HasBanned:  true,
			HasDeleted: true,
		}),
		email,
	)
}

func (repo *Repository) GetByEmailConfirmationToken(
	ctx context.Context,
	tokenHash string,
	qo common.QueryOptions,
) (model *user.User, err error) {
	return database.Row[user.User](ctx, repo.db, qo.Query(
		`SELECT * FROM users
		WHERE email_confirmation_token = $1 AND email_confirmation_token <> ''`,
		common.QueryCapabilities{
			HasBanned:  true,
			HasDeleted: true,
		}),
		tokenHash,
	)
}

func (repo *Repository) GetPendingByAddress(
	ctx context.Context,
	address string,
	qo common.QueryOptions,
) (model *user.User, err error) {
	return database.Row[user.User](ctx, repo.db, qo.Query(
		`SELECT * FROM users
		WHERE lower(email_unconfirmed) = lower($1) AND email_unconfirmed <> ''
		AND confirmed_at IS NULL`,
		common.QueryCapabilities{
			HasBanned:  true,
			HasDeleted: true,
		}),
		address,
	)
}

func (repo *Repository) AddressInUse(
	ctx context.Context,
	address string,
	except uuid.UUID,
) (inUse bool, err error) {
	return database.Value[bool](ctx, repo.db, `SELECT EXISTS (
		SELECT 1 FROM users
		WHERE deleted_at IS NULL AND id <> $2
		AND (
			(email <> '' AND lower(email) = lower($1))
			OR (email_unconfirmed <> '' AND lower(email_unconfirmed) = lower($1))
		)
	)`,
		address,
		except,
	)
}

func (repo *Repository) AllToNotifyForReply(
	ctx context.Context,
	topicID uuid.UUID,
	replyID uuid.UUID,
	authorID uuid.UUID,
	categoryID uuid.UUID,
	qo common.QueryOptions,
) (model []user.User, err error) {
	return database.Rows[user.User](ctx, repo.db, qo.Query(
		`SELECT u.* FROM users u
		JOIN (
			SELECT author_id FROM topics WHERE id = $1
			UNION
			SELECT author_id FROM replies
			WHERE topic_id = $1 AND id <> $2 AND deleted_at IS NULL
		) p ON p.author_id = u.id
		LEFT JOIN settings s ON s.id = $7 || u.id::text
		WHERE u.id <> $3
		AND NOT EXISTS (SELECT 1 FROM notification_optouts o WHERE o.user_id = u.id AND o.topic_id = $1)
		AND u.confirmed_at IS NOT NULL AND u.email <> ''
		AND u.banned_at IS NULL AND u.deleted_at IS NULL
		AND COALESCE((s.json_value ->> $8)::boolean, $9)
		AND (
			u.role = $4
			OR GREATEST(
				COALESCE((SELECT bits::int FROM permissions
					WHERE group_id IS NULL AND category_id = $5
					AND deleted_at IS NULL),
				(SELECT bits::int FROM permissions
					WHERE group_id IS NULL AND category_id IS NULL
					AND deleted_at IS NULL), 0),
				COALESCE((SELECT MAX(bits::int) FROM permissions
					WHERE group_id = ANY(u.member_of) AND category_id = $5
					AND deleted_at IS NULL), 0)
			) >= $6
		)`,
		common.QueryCapabilities{
			Table:      "u",
			HasBanned:  true,
			HasDeleted: true,
		}),
		topicID,
		replyID,
		authorID,
		string(user.AdminRole),
		categoryID,
		int(permission.ReadOnly),
		setting.UserProfilePrefix,
		setting.UserProfileNotifyOnReplyKey,
		setting.NewUserProfile().NotifyOnReply,
	)
}

func (repo *Repository) CountAll(ctx context.Context, qo common.QueryOptions) (total int64, err error) {

	qoc := qo
	qoc.OrderBy = ""
	qoc.Limit = 0
	qoc.Page = 0
	return database.Value[int64](ctx, repo.db, qoc.Query(
		`SELECT COUNT(id) AS total FROM users`,
		common.QueryCapabilities{
			HasBanned:  true,
			HasDeleted: true,
		}),
	)
}

func (repo *Repository) ConfirmedWithoutAddress(ctx context.Context) (usernames []string, err error) {
	return database.Values[string](ctx, repo.db, `SELECT username FROM users
		WHERE confirmed_at IS NOT NULL AND email = '' AND deleted_at IS NULL
		ORDER BY username LIMIT 50`,
	)
}

func (repo *Repository) UsernameInUse(ctx context.Context, username string) (inUse bool, err error) {
	return database.Value[bool](ctx, repo.db, `SELECT EXISTS (
		SELECT 1 FROM users WHERE lower(username) = lower($1)
	) OR EXISTS (
		SELECT 1 FROM retired_usernames WHERE username_hash = $2
	)`,
		username,
		user.HashUsername(username),
	)
}

func (repo *Repository) GetRenamedFrom(ctx context.Context, oldUsername string) ([]user.User, error) {
	return database.Rows[user.User](ctx, repo.db, `SELECT u.* FROM users u
		JOIN renamed_usernames r ON r.user_id = u.id
		WHERE lower(r.old_username) = lower($1) AND u.deleted_at IS NULL
		ORDER BY u.created_at LIMIT 5`, oldUsername)
}

func (repo *Repository) RenamedByMigration(ctx context.Context) (renames []string, err error) {
	return database.Values[string](ctx, repo.db, `SELECT r.old_username || ' -> ' || u.username
		FROM renamed_usernames r JOIN users u ON u.id = r.user_id
		WHERE u.deleted_at IS NULL
		ORDER BY u.username LIMIT 50`,
	)
}

func (repo *Repository) CountActiveAdmins(ctx context.Context) (count int, err error) {
	return database.Value[int](ctx, repo.db, `SELECT COUNT(*)::int FROM users
		WHERE role = 'admin' AND banned_at IS NULL AND deleted_at IS NULL`)
}
