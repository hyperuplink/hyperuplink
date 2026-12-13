package post

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/postevent"
)

func Spam(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	in *ActionInput,
) (p *Post, err error) {
	if p, err = ResolveModerated(ctx, rt, perms, in.Locator()); err != nil {
		return nil, err
	}

	if p.IsTopic() {
		err = gh.Repositories(rt).Topic.SetSpammed(ctx, p.ID)
	} else {
		err = gh.Repositories(rt).Reply.SetSpammed(ctx, p.ID)
	}
	if err != nil {
		return nil, err
	}

	if err = resolveReports(ctx, rt, actorID, p, postevent.Spammed); err != nil {
		return nil, err
	}
	record(ctx, rt, activity.ModerationSpam, actorID, p, in.Reason, activity.Context{})

	return p, nil
}
