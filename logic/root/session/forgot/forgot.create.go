package forgot

import (
	"context"
	"errors"
	"net/url"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/passwordreset"
)

const ResendInterval = 5 * time.Minute

type CreateInput struct {
	Address string `json:"address" form:"address" validate:"required,max=254"`
}

func Create(
	ctx context.Context,
	rt *runtime.Runtime,
	in *CreateInput,
	subject string,
	resetPath string,
) error {
	if err := logicsession.ValidateAnyAddress(ctx, rt, in.Address); err != nil {
		return err
	}

	usr, err := gh.Repositories(rt).User.GetByEmail(ctx, in.Address, common.QueryOptions{Limit: 1})
	if errors.Is(err, errs.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !usr.IsConfirmed() {
		return nil
	}

	now := time.Now().UTC()
	token, err := usr.NewPasswordResetToken(now)
	if err != nil {
		return err
	}

	issued, err := gh.Repositories(rt).User.IssuePasswordResetToken(ctx,
		usr.ID,
		usr.PasswordResetToken,
		now,
		now.Add(-ResendInterval),
	)
	if err != nil || !issued {
		return err
	}

	payload, err := passwordreset.New(usr, subject, token, resetPath+"?token="+url.QueryEscape(token))
	if err != nil {
		return err
	}

	if err = gh.Dispatch(rt).PasswordReset(payload); err != nil {
		rt.Error("forgot", "dispatch failed", "error", err)
	}
	return nil
}
