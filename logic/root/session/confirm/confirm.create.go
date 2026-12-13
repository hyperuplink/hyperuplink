package confirm

import (
	"context"
	"errors"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type CreateInput struct {
	Token string `json:"token" form:"token" validate:"required,max=64"`
}

func Create(ctx context.Context, rt *runtime.Runtime, in *CreateInput) error {
	usr, err := gh.Repositories(rt).User.GetByEmailConfirmationToken(ctx,
		user.HashToken(in.Token),
		common.QueryOptions{Limit: 1},
	)
	if err != nil {
		if errors.Is(err, errs.ErrNoRows) {
			return errs.ErrEmailConfirmationTokenWrong
		}
		return err
	}

	tokenHash := usr.EmailConfirmationToken
	if err = usr.ConfirmEmailWithToken(in.Token, time.Now().UTC()); err != nil {
		return err
	}

	confirmed, err := gh.Repositories(rt).User.ConfirmPending(ctx, usr, tokenHash)
	if err != nil {
		return err
	}
	if !confirmed {
		return errs.ErrEmailConfirmationTokenWrong
	}

	return nil
}
