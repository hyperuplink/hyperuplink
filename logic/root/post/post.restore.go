package post

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/postevent"
)

func Restore(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	in *ActionInput,
) (p *Post, err error) {
	if p, err = ResolveModerated(ctx, rt, perms, in.Locator()); err != nil {
		return nil, err
	}
	if p.ParentDeleted {
		return nil, errs.ErrParentDeleted
	}

	if p.IsTopic() {
		err = gh.Repositories(rt).Topic.Restore(ctx, p.ID)
	} else {
		err = gh.Repositories(rt).Reply.Restore(ctx, p.ID)
	}
	if err != nil {
		return nil, err
	}

	if err = resolveReports(ctx, rt, actorID, p, postevent.Restored); err != nil {
		return nil, err
	}
	record(ctx, rt, activity.ModerationRestore, actorID, p, in.Reason, activity.Context{})

	return p, nil
}
