package credentials

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	"xn--gckvb8fzb.com/hyperuplink/services/throttle"
)

func ThrottleKey(id uuid.UUID) string {
	return "password:" + id.String()
}

func CheckPassword(ctx context.Context, rt *runtime.Runtime, usr *user.User, pw string) error {
	brake := gh.Throttle(rt)
	key := ThrottleKey(usr.ID)

	remaining, err := brake.Attempt(ctx, throttle.SignIn, key)
	if err != nil {
		return err
	}
	if remaining > 0 {
		return errs.ErrRateLimited
	}

	match, _, err := usr.CheckPassword(pw)
	if errors.Is(err, errs.ErrRateLimited) {
		return errors.Join(err, brake.Uncount(ctx, key))
	}
	if err != nil {
		return err
	}
	if !match {
		return errs.ErrPasswordWrong
	}

	return brake.Clear(ctx, key)
}
