package user

import (
	"context"

	"xn--gckvb8fzb.com/hyperuplink/services/repositories/rerender"
)

func (repo *Repository) RerenderSignatures(ctx context.Context, render func(text string) (string, error)) (int64, error) {
	return rerender.Run(ctx, repo.db, rerender.Table{
		Name: "users", Text: "signature_text", HTML: "signature_html",
		Guard: "signature_text", Where: "signature_text <> ''",
	}, render)
}
