package users

import (
	"context"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
)

func Confirm(ctx context.Context, rt *runtime.Runtime, actorID uuid.UUID, in *UserInput) (err error) {
	usr, err := getUser(ctx, rt, in.ID)
	if err != nil {
		return err
	}

	usr.ConfirmEmail(time.Now().UTC())

	if err = gh.Repositories(rt).User.SetEmailConfirmation(ctx, usr); err != nil {
		return err
	}

	record(ctx, rt, activity.AdminConfirm, actorID, usr, activity.Context{})
	return nil
}
