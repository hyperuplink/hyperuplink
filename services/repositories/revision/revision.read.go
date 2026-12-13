package revision

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/revision"
)

func (repo *Repository) VAllForTopic(ctx context.Context, topicID uuid.UUID) ([]revision.VRevision, error) {
	return database.Rows[revision.VRevision](ctx, repo.db, `SELECT pr.*, COALESCE(u.username, '') AS editor_username
		FROM post_revisions pr LEFT JOIN users u ON u.id = pr.editor_id
		WHERE pr.topic_id = $1 ORDER BY pr.revision DESC`, topicID)
}

func (repo *Repository) VAllForReply(ctx context.Context, replyID uuid.UUID) ([]revision.VRevision, error) {
	return database.Rows[revision.VRevision](ctx, repo.db, `SELECT pr.*, COALESCE(u.username, '') AS editor_username
		FROM post_revisions pr LEFT JOIN users u ON u.id = pr.editor_id
		WHERE pr.reply_id = $1 ORDER BY pr.revision DESC`, replyID)
}
