package revision

import (
	"context"

	"xn--gckvb8fzb.com/glides/services/database"
)

func (repo *Repository) DeleteOlderThanDays(ctx context.Context, days int) (deleted int64, err error) {
	result, err := database.Exec(ctx, repo.db, `DELETE FROM post_revisions
		WHERE created_at < now() - make_interval(days => $1)`, days)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}
