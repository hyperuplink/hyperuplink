package post

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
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
	if p.DeletedAt.Valid {
		author, aerr := gh.Repositories(rt).User.GetByUUID(ctx, p.AuthorID, common.QueryOptions{
			WithBanned: true, WithDeleted: true, Limit: 1,
		})
		if aerr != nil && !errors.Is(aerr, errs.ErrNoRows) {
			return nil, aerr
		}
		if aerr == nil && author.DeletedAt.Valid && author.DeletedAt.Time.Equal(p.DeletedAt.Time) {
			return nil, errs.ErrDeletedWithAccount
		}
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
