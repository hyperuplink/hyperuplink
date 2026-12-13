package session

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	repoSetting "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func ValidateAnyAddress(ctx context.Context, rt *runtime.Runtime, address string) error {
	settingAuth, err := repoSetting.GetByID[setting.Auth](ctx, gh.Repositories(rt).Setting, "auth")
	if err != nil {
		return err
	}

	isEmail := validator.New().Var(address, "email") == nil
	_, isJID := NormalizeJID(address)

	switch settingAuth.JSONValue.AddressType {
	case setting.JID:
		if isJID {
			return nil
		}
		return &FieldError{Field: "address", Err: fmt.Errorf("%w_address_jid", errs.ErrValidation)}
	case setting.EmailAndJID:
		if isEmail || isJID {
			return nil
		}
		return &FieldError{Field: "address", Err: fmt.Errorf("%w_address_address", errs.ErrValidation)}
	default:
		if isEmail {
			return nil
		}
		return &FieldError{Field: "address", Err: fmt.Errorf("%w_address_email", errs.ErrValidation)}
	}
}
