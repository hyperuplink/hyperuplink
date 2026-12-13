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

type ToggleInput struct {
	Target string `json:"target" form:"target" validate:"required,oneof=topic"`
	ID     string `json:"id" form:"id" validate:"required,max=64"`
	Reason string `json:"reason" form:"reason" validate:"omitempty,max=256"`
	On     bool   `json:"on" form:"on"`
}

func (in *ToggleInput) Locator() Locator {
	return Locator{Target: in.Target, ID: in.ID}
}

func Lock(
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

	if err = gh.Repositories(rt).Topic.SetLocked(ctx, p.ID, in.On); err != nil {
		return nil, err
	}

	kind := activity.ModerationUnlock
	if in.On {
		kind = activity.ModerationLock
	}
	record(ctx, rt, kind, actorID, p, in.Reason, activity.Context{})

	return p, nil
}
