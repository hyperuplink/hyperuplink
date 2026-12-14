package post

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
)

func Approve(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	in *ActionInput,
) (p *Post, err error) {
	if p, err = ResolveModerated(ctx, rt, perms, in.Locator()); err != nil {
		return nil, err
	}
	if !p.HeldAt.Valid {
		return nil, errs.ErrPostNotHeld
	}

	var approved bool
	if p.IsTopic() {
		approved, err = gh.Repositories(rt).Topic.Approve(ctx, p.ID)
	} else {
		approved, err = gh.Repositories(rt).Reply.Approve(ctx, p.ID)
	}
	if err != nil {
		return nil, err
	}
	if !approved {
		return nil, errs.ErrPostNotHeld
	}

	record(ctx, rt, activity.ModerationApprove, actorID, p, in.Reason, activity.Context{})
	return p, nil
}
