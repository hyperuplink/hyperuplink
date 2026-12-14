package users

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

const untilLayout = "2006-01-02 15:04 UTC"

type UserInput struct {
	ID string `json:"id" form:"id" validate:"required,uuid"`
}

func getUser(ctx context.Context, rt *runtime.Runtime, id string) (*user.User, error) {
	return gh.Repositories(rt).User.GetByID(ctx,
		id,
		common.QueryOptions{
			WithBanned:  true,
			WithDeleted: true,
			Limit:       1,
		},
	)
}

func guard(ctx context.Context, rt *runtime.Runtime, actorID uuid.UUID, target *user.User) error {
	if target.ID == actorID {
		return errs.ErrAdminSelf
	}
	if target.Role != user.AdminRole || target.BannedAt.Valid || target.DeletedAt.Valid {
		return nil
	}

	admins, err := gh.Repositories(rt).User.CountActiveAdmins(ctx)
	if err != nil {
		return err
	}
	if admins <= 1 {
		return errs.ErrLastAdmin
	}
	return nil
}

func record(
	ctx context.Context,
	rt *runtime.Runtime,
	kind activity.Kind,
	actorID uuid.UUID,
	target *user.User,
	extra activity.Context,
) {
	extra.Username = target.Username

	rec, err := activity.NewAdminUserAction(kind, actorID, target.ID, extra)
	if err != nil {
		rt.Error("users", err)
		return
	}
	if err = gh.Activity(rt).Record(ctx, rec); err != nil {
		rt.Error("users", err)
	}
}
