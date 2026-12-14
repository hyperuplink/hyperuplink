package postevent

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/models/vpostevent"
)

func (repo *Repository) VAllReports(
	ctx context.Context,
	qo common.QueryOptions,
) (model []vpostevent.VPostEvent, err error) {
	return database.Rows[vpostevent.VPostEvent](ctx, repo.db, qo.Query(
		`SELECT
			 pe.*
			,COALESCE(t.text, r.text, '') AS target_text
			,COALESCE(tu.username, ru.username, '') AS target_author_username
			,COALESCE(t.author_id::text, r.author_id::text, '') AS target_author_id
			,COALESCE(au.username, '') AS author_username
			,COALESCE(c.slug, '') AS category_slug
			,COALESCE(f.slug, '') AS forum_slug
			,COALESCE(ot.slug, '') AS topic_slug
			,COALESCE(t.short_id, r.short_id, '') AS target_short_id
		FROM postevents pe
		LEFT JOIN topics t ON pe.target = 'topic' AND t.id = pe.topic_id
		LEFT JOIN replies r ON pe.target = 'reply' AND r.id = pe.reply_id
		LEFT JOIN users tu ON tu.id = t.author_id
		LEFT JOIN users ru ON ru.id = r.author_id
		LEFT JOIN users au ON au.id = pe.author_id
		LEFT JOIN topics ot ON ot.id = COALESCE(t.id, r.topic_id)
		LEFT JOIN forums f ON f.id = ot.forum_id
		LEFT JOIN categories c ON c.id = f.category_id
		WHERE pe.type = 'report'`,
		common.QueryCapabilities{
			Table:      "pe",
			HasDeleted: true,
		}),
	)
}

const reportQueue = `FROM postevents pe
		LEFT JOIN topics t ON pe.target = 'topic' AND t.id = pe.topic_id
		LEFT JOIN replies r ON pe.target = 'reply' AND r.id = pe.reply_id
		LEFT JOIN topics ot ON ot.id = COALESCE(t.id, r.topic_id)
		LEFT JOIN forums f ON f.id = ot.forum_id
		LEFT JOIN categories c ON c.id = f.category_id
		WHERE pe.type = 'report' AND pe.deleted_at IS NULL
		AND (pe.resolved_at IS NOT NULL) = $1
		AND ($2::uuid[] IS NULL OR c.id = ANY($2))`

func (repo *Repository) VReportQueueCount(
	ctx context.Context,
	resolved bool,
	categoryIDs []uuid.UUID,
) (total int64, err error) {
	return database.Value[int64](ctx, repo.db, `SELECT COUNT(pe.id) `+reportQueue,
		resolved,
		categoryIDs,
	)
}

func (repo *Repository) VReportQueue(
	ctx context.Context,
	resolved bool,
	categoryIDs []uuid.UUID,
	limit int,
	offset int,
) (model []vpostevent.VPostEvent, err error) {
	return database.Rows[vpostevent.VPostEvent](ctx, repo.db, `SELECT
			 pe.*
			,COALESCE(t.text, r.text, '') AS target_text
			,COALESCE(tu.username, ru.username, '') AS target_author_username
			,COALESCE(t.author_id::text, r.author_id::text, '') AS target_author_id
			,COALESCE(au.username, '') AS author_username
			,COALESCE(c.slug, '') AS category_slug
			,COALESCE(f.slug, '') AS forum_slug
			,COALESCE(ot.slug, '') AS topic_slug
			,COALESCE(t.short_id, r.short_id, '') AS target_short_id
		`+strings.Replace(reportQueue, "LEFT JOIN topics ot", `LEFT JOIN users tu ON tu.id = t.author_id
		LEFT JOIN users ru ON ru.id = r.author_id
		LEFT JOIN users au ON au.id = pe.author_id
		LEFT JOIN topics ot`, 1)+`
		ORDER BY pe.created_at DESC, pe.id
		LIMIT $3 OFFSET $4`,
		resolved,
		categoryIDs,
		limit,
		offset,
	)
}
