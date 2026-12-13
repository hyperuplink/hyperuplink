package activity

import (
	"context"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/vactivity"
)

func (repo *Repository) VAllAdminCount(
	ctx context.Context,
	qo common.QueryOptions,
) (total int64, err error) {
	qoc := qo
	qoc.OrderBy = ""
	qoc.Limit = 0
	qoc.Page = 0

	return database.Value[int64](ctx, repo.db, qoc.Query(
		`SELECT COUNT(a.id) AS total FROM activities a WHERE a.kind = ANY($1)`,
		common.QueryCapabilities{
			Table:      "a",
			HasDeleted: true,
		}),
		activity.AdminKinds(),
	)
}

func (repo *Repository) VAllAdmin(
	ctx context.Context,
	qo common.QueryOptions,
) (model []vactivity.VActivity, total int64, err error) {
	var mod []vactivity.VActivity

	if total, err = repo.VAllAdminCount(ctx, qo); err != nil {
		return nil, total, err
	}

	mod, err = database.Rows[vactivity.VActivity](ctx, repo.db, qo.Query(
		`SELECT
			 a.*
			,COALESCE(u.username, '') AS actor_username
		FROM activities a
		LEFT JOIN users u ON u.id = a.actor_id
		WHERE a.kind = ANY($1)`,
		common.QueryCapabilities{
			Table:      "a",
			HasDeleted: true,
		}),
		activity.AdminKinds(),
	)

	return mod, total, err
}

const moderationLog = `FROM activities a
		LEFT JOIN users u ON u.id = a.actor_id
		WHERE a.kind = ANY($1) AND a.deleted_at IS NULL
		AND ($2::text[] IS NULL OR a.context->>'category_id' = ANY($2))`

func (repo *Repository) VModerationCount(
	ctx context.Context,
	categoryIDs []string,
) (total int64, err error) {
	return database.Value[int64](ctx, repo.db, `SELECT COUNT(a.id) `+moderationLog,
		activity.ModerationKinds(),
		categoryIDs,
	)
}

func (repo *Repository) VModeration(
	ctx context.Context,
	categoryIDs []string,
	limit int,
	offset int,
) (model []vactivity.VActivity, err error) {
	return database.Rows[vactivity.VActivity](ctx, repo.db, `SELECT
			 a.*
			,COALESCE(u.username, '') AS actor_username
		`+moderationLog+`
		ORDER BY a.created_at DESC, a.id
		LIMIT $3 OFFSET $4`,
		activity.ModerationKinds(),
		categoryIDs,
		limit,
		offset,
	)
}
