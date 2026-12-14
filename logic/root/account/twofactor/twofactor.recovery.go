package twofactor

import (
	"context"
	"errors"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logiccredentials "xn--gckvb8fzb.com/hyperuplink/logic/helpers/credentials"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type RecoveryInput struct {
	CurrentPassword string `json:"current_password" form:"current_password" validate:"required,max=64"`
}

func Recovery(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	in *RecoveryInput,
) (recoveryCodes []string, err error) {
	if !usr.OTPEnabled {
		return nil, errs.ErrOTPNotEnabled
	}

	if err = logiccredentials.CheckPassword(ctx, rt, usr, in.CurrentPassword); err != nil {
		return nil, err
	}

	recoveryCodes, hashes, err := user.NewRecoveryCodes()
	if err != nil {
		return nil, err
	}

	err = gh.Repositories(rt).User.ReplaceRecoveryCodes(ctx, usr.ID, hashes)
	if errors.Is(err, errs.ErrNoRows) {
		return nil, errs.ErrOTPNotEnabled
	}
	if err != nil {
		return nil, err
	}
	return recoveryCodes, nil
}

func RecoveryLeft(ctx context.Context, rt *runtime.Runtime, usr *user.User) (int, error) {
	if !usr.OTPEnabled {
		return 0, nil
	}
	return gh.Repositories(rt).User.CountRecoveryCodes(ctx, usr.ID)
}
