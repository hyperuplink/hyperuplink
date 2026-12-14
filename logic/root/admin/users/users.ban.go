package users

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/postevent"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type BanInput struct {
	ID     string `json:"id" form:"id" validate:"required,uuid"`
	Reason string `json:"reason" form:"reason" validate:"omitempty,max=256"`
	Days   int    `json:"days" form:"days" validate:"min=0,max=3650"`
	Target string `json:"target" form:"target" validate:"omitempty,oneof=topic reply"`
	Post   string `json:"post" form:"post" validate:"omitempty,max=64"`
}

type BanView struct {
	User *user.User
	Post *logicpost.Post
}

func BanShow(
	ctx context.Context,
	rt *runtime.Runtime,
	perms *permission.Resolution,
	in *BanInput,
) (view *BanView, err error) {
	view = new(BanView)
	if view.User, err = getUser(ctx, rt, in.ID); err != nil {
		return nil, err
	}
	if view.User.DeletedAt.Valid {
		return nil, errs.ErrNoRows
	}
	if in.Target != "" && in.Post != "" {
		if view.Post, err = logicpost.Resolve(ctx, rt, perms, logicpost.Locator{Target: in.Target, ID: in.Post}); err != nil {
			return nil, err
		}
		if view.Post.AuthorID != view.User.ID {
			return nil, errs.ErrNoRows
		}
	}
	return view, nil
}

func Ban(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	in *BanInput,
) (view *BanView, err error) {
	if view, err = BanShow(ctx, rt, perms, in); err != nil {
		return nil, err
	}
	usr := view.User
	if err = guard(ctx, rt, actorID, usr); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	until := pgtype.Timestamp{}
	if in.Days > 0 {
		until = pgtype.Timestamp{Time: now.AddDate(0, 0, in.Days), Valid: true}
	}
	if err = gh.Repositories(rt).User.BanAs(ctx, actorID, usr.ID,
		pgtype.Timestamp{Time: now, Valid: true}, until, in.Reason); err != nil {
		return nil, err
	}

	if view.Post != nil {
		if _, err = gh.Repositories(rt).PostEvent.ResolveReports(ctx,
			view.Post.Target, view.Post.ID, actorID, postevent.Banned); err != nil {
			return nil, err
		}
	}

	extra := activity.Context{Reason: in.Reason}
	if until.Valid {
		extra.Until = until.Time.Format(untilLayout)
	}
	record(ctx, rt, activity.AdminBan, actorID, usr, extra)

	return view, nil
}
