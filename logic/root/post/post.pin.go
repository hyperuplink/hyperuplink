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

func Pin(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	in *ToggleInput,
) (p *Post, err error) {
	if p, err = ResolveModerated(ctx, rt, perms, in.Locator()); err != nil {
		return nil, err
	}
	if !p.IsTopic() {
		return nil, errs.ErrNoRows
	}

	if err = gh.Repositories(rt).Topic.SetPinned(ctx, p.ID, in.On); err != nil {
		return nil, err
	}

	kind := activity.ModerationUnpin
	if in.On {
		kind = activity.ModerationPin
	}
	record(ctx, rt, kind, actorID, p, in.Reason, activity.Context{})

	return p, nil
}
