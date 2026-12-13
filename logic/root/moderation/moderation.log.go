package moderation

import (
	"context"

	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/vactivity"
)

type LogView struct {
	Entries []vactivity.VActivity
	Total   int64
	Pages   int
}

func Log(
	ctx context.Context,
	rt *runtime.Runtime,
	perms *permission.Resolution,
	page int,
) (v *LogView, err error) {
	ids, all, err := ModeratedCategories(ctx, rt, perms)
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}

	var categories []string
	if !all {
		categories = make([]string, 0, len(ids))
		for _, id := range ids {
			categories = append(categories, id.String())
		}
	}

	repo := gh.Repositories(rt).Activity
	v = new(LogView)
	if v.Total, err = repo.VModerationCount(ctx, categories); err != nil {
		return nil, err
	}
	v.Pages = pages(v.Total)
	if v.Entries, err = repo.VModeration(ctx, categories, PerPage, (page-1)*PerPage); err != nil {
		return nil, err
	}

	return v, nil
}
