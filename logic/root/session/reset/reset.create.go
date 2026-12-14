package reset

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type CreateInput struct {
	Token             string `json:"token" form:"token" validate:"required,max=64"`
	NewPassword       string `json:"new_password" form:"new_password" validate:"required,min=8,max=64"`
	NewPasswordRepeat string `json:"new_password_repeat" form:"new_password_repeat" validate:"required,eqcsfield=NewPassword"`
}

func Create(ctx context.Context, rt *runtime.Runtime, in *CreateInput, address string) error {
	usr, err := gh.Repositories(rt).User.GetByPasswordResetToken(ctx,
		user.HashToken(in.Token),
		common.QueryOptions{Limit: 1},
	)
	if errors.Is(err, errs.ErrNoRows) {
		return errs.ErrPasswordResetTokenWrong
	}
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	if err = usr.CheckPasswordResetToken(in.Token, now); err != nil {
		return err
	}

	if user.WeakPassword(in.NewPassword, usr.Username, logicsession.BoardName(ctx, rt)) {
		return fmt.Errorf("%w_password_common", errs.ErrValidation)
	}

	tokenHash := usr.PasswordResetToken
	if err = usr.SetPassword(in.NewPassword); err != nil {
		return err
	}

	_, err = gh.Repositories(rt).User.ResetPassword(ctx,
		usr.ID,
		tokenHash,
		usr.Password,
		now.Add(-user.PasswordResetTTL),
	)
	if errors.Is(err, errs.ErrNoRows) {
		return errs.ErrPasswordResetTokenWrong
	}
	if err != nil {
		return err
	}

	if _, err = gh.Repositories(rt).APIKey.RevokeAllForUser(ctx, usr.ID, uuid.Nil); err != nil {
		return err
	}

	return logicsession.TrustAddress(ctx, rt, usr.Username, address)
}
