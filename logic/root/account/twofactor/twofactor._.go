package twofactor

import (
	"context"
	"errors"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logiccredentials "xn--gckvb8fzb.com/hyperuplink/logic/helpers/credentials"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func Enable(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	secret string,
	code string,
) (recoveryCodes []string, err error) {
	if usr.OTPEnabled {
		return nil, errs.ErrOTPAlreadyEnabled
	}

	step, ok := user.MatchOTP(secret, code, time.Now().UTC())
	if !ok {
		return nil, errs.ErrOTPCodeWrong
	}

	recoveryCodes, hashes, err := user.NewRecoveryCodes()
	if err != nil {
		return nil, err
	}

	sealed, err := logicotp.Seal(rt, usr.ID, secret)
	if err != nil {
		return nil, err
	}
	usr.EnableOTP(sealed)

	usr.CredentialsChangedAt, err = gh.Repositories(rt).User.SetOTP(ctx, usr, hashes)
	if errors.Is(err, errs.ErrNoRows) {
		return nil, errs.ErrOTPAlreadyEnabled
	}
	if err != nil {
		return nil, err
	}

	if _, err = gh.Repositories(rt).User.AcceptOTPStep(ctx, usr.ID, step); err != nil {
		return nil, err
	}
	return recoveryCodes, nil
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

	if err = logiccredentials.CheckPassword(ctx, rt, usr, currentPassword); err != nil {
		return err
	}

	usr.DisableOTP()

	usr.CredentialsChangedAt, err = gh.Repositories(rt).User.SetOTP(ctx, usr, nil)
	if errors.Is(err, errs.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return gh.Throttle(rt).Clear(ctx, logicotp.ThrottleKey(usr.ID))
}
