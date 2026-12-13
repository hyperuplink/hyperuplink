package post

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/forum"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/revision"
)

type ModerateView struct {
	Post        *Post
	Revisions   []revision.VRevision
	Forums      []forum.Forum
	OpenReports int64
}

func Moderate(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	loc Locator,
) (view *ModerateView, err error) {
	view = new(ModerateView)
	if view.Post, err = ResolveModerated(ctx, rt, perms, loc); err != nil {
		return nil, err
	}
	p := view.Post
	repos := gh.Repositories(rt)

	if p.IsTopic() {
		view.Revisions, err = repos.Revision.VAllForTopic(ctx, p.ID)
	} else {
		view.Revisions, err = repos.Revision.VAllForReply(ctx, p.ID)
	}
	if err != nil {
		return nil, err
	}

	if view.OpenReports, err = repos.PostEvent.OpenReportsFor(ctx, p.Target, p.ID); err != nil {
		return nil, err
	}

	if p.IsTopic() {
		forums, ferr := repos.Forum.All(ctx, common.QueryOptions{})
		if ferr != nil {
			return nil, ferr
		}
		for _, f := range forums {
			if perms.CanModerateID(f.CategoryID) {
				view.Forums = append(view.Forums, f)
			}
		}
	}

	return view, nil
}
