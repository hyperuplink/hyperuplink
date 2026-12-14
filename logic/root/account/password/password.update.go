package password

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logiccredentials "xn--gckvb8fzb.com/hyperuplink/logic/helpers/credentials"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type UpdateInput struct {
	CurrentPassword   string `json:"current_password" form:"current_password" validate:"required,min=8,max=64"`
	NewPassword       string `json:"new_password" form:"new_password" validate:"required,min=8,max=64"`
	NewPasswordRepeat string `json:"new_password_repeat" form:"new_password_repeat" validate:"required,eqcsfield=NewPassword"`
	OTPCode           string `json:"otp_code" form:"otp_code" validate:"omitempty,numeric,len=6"`
	RevokeKeys        bool   `json:"revoke_keys" form:"revoke_keys"`
}

func Update(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	in *UpdateInput,
	keepKeyID uuid.UUID,
) (err error) {
	if err = logiccredentials.CheckPassword(ctx, rt, usr, in.CurrentPassword); err != nil {
		return err
	}

	if usr.OTPEnabled {
		if err = logicotp.Verify(ctx, rt, usr, in.OTPCode); err != nil {
			return err
		}
	}

	if user.WeakPassword(in.NewPassword, usr.Username, logicsession.BoardName(ctx, rt)) {
		return fmt.Errorf("%w_password_common", errs.ErrValidation)
	}

	if err = usr.SetPassword(in.NewPassword); err != nil {
		return err
	}

	if usr.CredentialsChangedAt, err = gh.Repositories(rt).User.SetPassword(ctx, usr.ID, usr.Password); err != nil {
		return err
	}
	if in.RevokeKeys {
		_, err = gh.Repositories(rt).APIKey.RevokeAllForUser(ctx, usr.ID, keepKeyID)
	}
	return err
}
