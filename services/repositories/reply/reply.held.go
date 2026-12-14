package reply

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/vreply"
)

func (repo *Repository) VHeld(ctx context.Context, categoryIDs []uuid.UUID, limit int) ([]vreply.VReplyWithTopic, error) {
	return database.Rows[vreply.VReplyWithTopic](ctx, repo.db, `SELECT vr.*,
			t.name AS topic_name,
			t.slug AS topic_slug,
			f.slug AS forum_slug,
			c.slug AS category_slug
		FROM vreplies vr
		JOIN topics t ON t.id = vr.topic_id
		JOIN forums f ON f.id = t.forum_id
		JOIN categories c ON c.id = f.category_id
		WHERE vr.held_at IS NOT NULL AND vr.deleted_at IS NULL AND vr.spammed_at IS NULL
		AND t.deleted_at IS NULL AND f.deleted_at IS NULL AND c.deleted_at IS NULL
		AND ($1::uuid[] IS NULL OR c.id = ANY($1))
		ORDER BY vr.held_at ASC LIMIT $2`, categoryIDs, limit)
}

func (repo *Repository) VHeldInTopicByAuthor(ctx context.Context, topicID uuid.UUID, authorID uuid.UUID) ([]vreply.VReply, error) {
	return database.Rows[vreply.VReply](ctx, repo.db, `SELECT * FROM vreplies
		WHERE topic_id = $1 AND author_id = $2
		AND held_at IS NOT NULL AND deleted_at IS NULL AND spammed_at IS NULL
		ORDER BY created_at ASC`, topicID, authorID)
}
