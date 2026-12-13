package confirm

import (
	"context"
	"errors"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
)

type ResendInput struct {
	Address string `json:"address" form:"address" validate:"required,max=254"`
}

func Resend(
	ctx context.Context,
	rt *runtime.Runtime,
	in *ResendInput,
	subject string,
	confirmPath string,
) error {
	if err := logicsession.ValidateAnyAddress(ctx, rt, in.Address); err != nil {
		return err
	}

	usr, err := gh.Repositories(rt).User.GetPendingByAddress(ctx,
		in.Address,
		common.QueryOptions{Limit: 1},
	)
	if err != nil {
		if errors.Is(err, errs.ErrNoRows) {
			return nil
		}
		return err
	}

	return logicsession.SendSignupConfirmation(ctx, rt, usr, subject, confirmPath, ResendInterval)
}
