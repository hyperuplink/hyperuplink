package users

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/twofactorreset"
)

func ResetTwofactor(ctx context.Context, rt *runtime.Runtime, actorID uuid.UUID, in *UserInput, subject string) (err error) {
	usr, err := getUser(ctx, rt, in.ID)
	if err != nil {
		return err
	}
	if usr.ID == actorID {
		return errs.ErrAdminSelf
	}
	if !usr.OTPEnabled {
		return nil
	}

	usr.DisableOTP()
	_, err = gh.Repositories(rt).User.SetOTP(ctx, usr, nil)
	if errors.Is(err, errs.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	record(ctx, rt, activity.AdminTwofactorReset, actorID, usr, activity.Context{})

	if cerr := gh.Throttle(rt).Clear(ctx, logicotp.ThrottleKey(usr.ID)); cerr != nil {
		rt.Error("users", cerr)
	}

	notice, nerr := twofactorreset.New(usr, subject)
	if nerr == nil {
		nerr = gh.Dispatch(rt).TwofactorReset(notice)
	}
	if nerr != nil {
		rt.Error("users", nerr)
	}
	return nil
}
