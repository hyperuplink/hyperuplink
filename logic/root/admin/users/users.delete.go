package users

import (
	"context"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
)

func Delete(ctx context.Context, rt *runtime.Runtime, actorID uuid.UUID, in *UserInput) (err error) {
	usr, err := getUser(ctx, rt, in.ID)
	if err != nil {
		return err
	}
	if err = guard(ctx, rt, actorID, usr); err != nil {
		return err
	}

	usr.SetDeletedAt(time.Now().UTC())

	if err = gh.Repositories(rt).User.DeleteAs(ctx, actorID, usr.ID, usr.DeletedAt); err != nil {
		return err
	}

	record(ctx, rt, activity.AdminDelete, actorID, usr, activity.Context{})
	return nil
}
