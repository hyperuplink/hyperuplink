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

type ActionInput struct {
	Target string `json:"target" form:"target" validate:"required,oneof=topic reply"`
	ID     string `json:"id" form:"id" validate:"required,max=64"`
	Reason string `json:"reason" form:"reason" validate:"omitempty,max=256"`
}

func (in *ActionInput) Locator() Locator {
	return Locator{Target: in.Target, ID: in.ID}
}

func Destroy(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	in *ActionInput,
) (p *Post, err error) {
	if p, err = Delete(ctx, rt, actorID, perms, in.Locator()); err != nil {
		return nil, err
	}

	moderator := p.CanModerate(perms)
	switch {
	case p.IsTopic() && !moderator:
		var deleted bool
		if deleted, err = gh.Repositories(rt).Topic.DeleteUnanswered(ctx, p.ID); err == nil && !deleted {
			err = errs.ErrTopicHasReplies
		}
	case p.IsTopic():
		err = gh.Repositories(rt).Topic.Delete(ctx, p.ID)
	default:
		err = gh.Repositories(rt).Reply.Delete(ctx, p.ID)
	}
	if err != nil {
		return nil, err
	}

	if actorID != p.AuthorID {
		if err = resolveReports(ctx, rt, actorID, p, postevent.Deleted); err != nil {
			return nil, err
		}
	}
	record(ctx, rt, activity.ModerationDelete, actorID, p, in.Reason, activity.Context{})

	return p, nil
}
