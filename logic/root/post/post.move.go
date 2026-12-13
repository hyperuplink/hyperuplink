package post

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
)

type MoveInput struct {
	Target  string `json:"target" form:"target" validate:"required,oneof=topic"`
	ID      string `json:"id" form:"id" validate:"required,max=64"`
	Reason  string `json:"reason" form:"reason" validate:"omitempty,max=256"`
	ForumID string `json:"forum_id" form:"forum_id" validate:"required,uuid"`
}

func Move(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	in *MoveInput,
) (p *Post, err error) {
	if p, err = ResolveModerated(ctx, rt, perms, Locator{Target: in.Target, ID: in.ID}); err != nil {
		return nil, err
	}
	if !p.IsTopic() {
		return nil, errs.ErrNoRows
	}

	forumID, err := uuid.Parse(in.ForumID)
	if err != nil {
		return nil, errs.ErrNoRows
	}
	dest, err := gh.Repositories(rt).Forum.GetByUUID(ctx, forumID, common.QueryOptions{Limit: 1})
	if err != nil {
		return nil, err
	}
	if !perms.CanModerateID(dest.CategoryID) {
		return nil, errs.ErrForbidden
	}
	if dest.ID == p.Topic.ForumID {
		return p, nil
	}

	if _, err = gh.Repositories(rt).Topic.Move(ctx, p.ID, dest.ID); err != nil {
		return nil, err
	}

	record(ctx, rt, activity.ModerationMove, actorID, p, in.Reason, activity.Context{ForumID: dest.ID.String()})

	return Resolve(ctx, rt, perms, Locator{Target: in.Target, ID: p.ID.String()})
}
