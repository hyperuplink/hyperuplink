package topic

import (
	"context"

	"xn--gckvb8fzb.com/hyperuplink/services/repositories/rerender"
)

func (repo *Repository) Rerender(ctx context.Context, render func(text string) (string, error)) (int64, error) {
	return rerender.Run(ctx, repo.db, rerender.Table{
		Name: "topics", Text: "text", HTML: "html", Guard: "revision",
	}, render)
}
