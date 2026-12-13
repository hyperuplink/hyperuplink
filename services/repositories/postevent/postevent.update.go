package postevent

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/postevent"
)

func (repo *Repository) ResolveReports(
	ctx context.Context,
	target postevent.PostEventTarget,
	postID uuid.UUID,
	resolvedBy uuid.UUID,
	resolution postevent.Resolution,
) (resolved int64, err error) {
	result, err := database.Exec(ctx, repo.db, `UPDATE postevents SET
		 resolved_at = now()
		,resolved_by = $3
		,resolution =  $4
		,updated_at =  now()
		WHERE type = 'report' AND resolved_at IS NULL AND deleted_at IS NULL
		AND target = $1
		AND CASE WHEN $1 = 'topic' THEN topic_id = $2 ELSE reply_id = $2 END`,
		target,
		postID,
		resolvedBy,
		resolution,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}
