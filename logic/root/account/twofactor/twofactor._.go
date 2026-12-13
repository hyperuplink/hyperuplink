package twofactor

import (
	"context"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func Enable(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	secret string,
	code string,
) (err error) {
	if usr.OTPEnabled {
		return nil
	}

	step, ok := user.MatchOTP(secret, code, time.Now().UTC())
	if !ok {
		return errs.ErrOTPCodeWrong
	}

	usr.EnableOTP(secret)

	if err = gh.Repositories(rt).User.SetOTP(ctx, usr); err != nil {
		return err
	}

	_, err = gh.Repositories(rt).User.AcceptOTPStep(ctx, usr.ID, step)
	return err
}

func Disable(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	currentPassword string,
) (err error) {
	if !usr.OTPEnabled {
		return nil
	}

	var match bool
	if match, _, err = usr.CheckPassword(currentPassword); !match {
		if err == nil {
			err = errs.ErrPasswordWrong
		}
	}
	if err != nil {
		return err
	}

	usr.DisableOTP()

	return gh.Repositories(rt).User.SetOTP(ctx, usr)
}
