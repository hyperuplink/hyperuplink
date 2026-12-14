package confirm

import (
	"context"
	"errors"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/emailchanged"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type CreateInput struct {
	Token string `json:"token" form:"token" validate:"required,max=64"`
}

func Create(ctx context.Context, rt *runtime.Runtime, in *CreateInput, noticeSubject string) (changed bool, err error) {
	usr, err := gh.Repositories(rt).User.GetByEmailConfirmationToken(ctx,
		user.HashToken(in.Token),
		common.QueryOptions{Limit: 1},
	)
	if err != nil {
		if errors.Is(err, errs.ErrNoRows) {
			return false, errs.ErrEmailConfirmationTokenWrong
		}
		return false, err
	}

	oldAddress, oldIsJID := usr.Email, usr.EmailIsJID
	changed = usr.IsConfirmed() && oldAddress != ""

	tokenHash := usr.EmailConfirmationToken
	if err = usr.ConfirmEmailWithToken(in.Token, time.Now().UTC()); err != nil {
		return false, err
	}

	confirmed, err := gh.Repositories(rt).User.ConfirmPending(ctx, usr, tokenHash)
	if err != nil {
		return false, err
	}
	if !confirmed {
		return false, errs.ErrEmailConfirmationTokenWrong
	}

	if changed {
		notice, nerr := emailchanged.New(usr, oldAddress, oldIsJID, noticeSubject)
		if nerr == nil {
			nerr = gh.Dispatch(rt).EmailChanged(notice)
		}
		if nerr != nil {
			rt.Error("confirm", "address change notice failed", "error", nerr)
		}
	}

	return changed, nil
}
