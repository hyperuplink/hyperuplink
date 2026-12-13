package moderation

import (
	"context"

	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/vpostevent"
)

type Queue struct {
	Reports  []vpostevent.VPostEvent
	Total    int64
	Pages    int
	Resolved bool
}

func Index(
	ctx context.Context,
	rt *runtime.Runtime,
	perms *permission.Resolution,
	resolved bool,
	page int,
) (q *Queue, err error) {
	ids, _, err := ModeratedCategories(ctx, rt, perms)
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}

	repo := gh.Repositories(rt).PostEvent
	q = &Queue{Resolved: resolved}
	if q.Total, err = repo.VReportQueueCount(ctx, resolved, ids); err != nil {
		return nil, err
	}
	q.Pages = pages(q.Total)
	if q.Reports, err = repo.VReportQueue(ctx, resolved, ids, PerPage, (page-1)*PerPage); err != nil {
		return nil, err
	}

	return q, nil
}
