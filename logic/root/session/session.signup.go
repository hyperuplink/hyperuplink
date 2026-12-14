package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"net/url"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/signupconfirmation"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/signupattempt"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	repoSetting "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

type SignUpInput struct {
	// TODO: https://github.com/go-playground/validator/issues/807
	Username       string `json:"username" form:"username" validate:"required,min=2,max=32"`
	Email          string `json:"email" form:"email" validate:"required,max=254"`
	EmailIsJID     bool   `json:"email_is_jid" form:"email_is_jid"`
	Password       string `json:"password" form:"password" validate:"required,min=8,max=64"`
	PasswordRepeat string `json:"password_repeat" form:"password_repeat" validate:"omitempty,eqcsfield=Password"`
	Language       string `json:"language" form:"-"`
}

type SignUpOptions struct {
	Activate bool
	Role     user.Role
}

type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string {
	return e.Err.Error()
}

func (e *FieldError) Unwrap() error {
	return e.Err
}

func SignUp(
	ctx context.Context,
	rt *runtime.Runtime,
	in *SignUpInput,
	opts SignUpOptions,
) (*user.User, error) {
	if err := validator.New().Struct(in); err != nil {
		return nil, err
	}

	role := user.UserRole
	if opts.Role != "" {
		if !opts.Role.Assignable() {
			return nil, &FieldError{
				Field: "role",
				Err:   fmt.Errorf("%w_role_oneof", errs.ErrValidation),
			}
		}
		role = opts.Role
	}

	address, isJID, err := ResolveAddress(ctx, rt, in.Email, in.EmailIsJID)
	if err != nil {
		return nil, err
	}

	boardName := BoardName(ctx, rt)
	if err = validateUsername(in.Username, boardName, !opts.Activate); err != nil {
		return nil, err
	}
	if user.WeakPassword(in.Password, in.Username, boardName) {
		return nil, &FieldError{
			Field: "password",
			Err:   fmt.Errorf("%w_password_common", errs.ErrValidation),
		}
	}

	taken, err := gh.Repositories(rt).User.UsernameInUse(ctx, in.Username)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, &FieldError{
			Field: "username",
			Err:   fmt.Errorf("%w_username_taken", errs.ErrValidation),
		}
	}

	usr := new(user.User)
	usr.Username = in.Username
	usr.Role = role
	usr.SetEmailForConfirmation(address)
	if isJID {
		usr.SetEmailIsJID()
	}
	usr.Language = gh.Locale(rt, in.Language)

	if err = usr.SetPassword(in.Password); err != nil {
		return nil, err
	}

	inUse, err := gh.Repositories(rt).User.AddressInUse(ctx, address, uuid.Nil)
	if err != nil {
		return nil, err
	}
	if inUse {
		if opts.Activate {
			return nil, &FieldError{
				Field: "email",
				Err:   fmt.Errorf("%w_email_taken", errs.ErrValidation),
			}
		}
		return usr, ErrAddressTaken
	}

	usr.ID, err = gh.Repositories(rt).User.Create(ctx, usr)
	if err != nil {
		return nil, err
	}

	activated, err := gh.Repositories(rt).User.GetByUUID(ctx, usr.ID, common.QueryOptions{Limit: 1})
	if err != nil {
		return nil, err
	}

	if !opts.Activate {
		return activated, nil
	}

	activated.ConfirmEmail(time.Now().UTC())
	if err = gh.Repositories(rt).User.SetEmailConfirmation(ctx, activated); err != nil {
		return nil, err
	}

	return activated, nil
}

func validateAddress(address string, isJID bool) (string, error) {
	if isJID {
		normalized, ok := NormalizeJID(address)
		if !ok {
			return "", &FieldError{
				Field: "email",
				Err:   fmt.Errorf("%w_email_jid", errs.ErrValidation),
			}
		}
		return normalized, nil
	}

	if verr := validator.New().Var(address, "email"); verr != nil {
		return "", &FieldError{
			Field: "email",
			Err:   fmt.Errorf("%w_email_email", errs.ErrValidation),
		}
	}

	return address, nil
}

func SendSignupConfirmation(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	subject string,
	confirmPath string,
	minInterval time.Duration,
) error {
	now := time.Now().UTC()
	token, err := usr.NewEmailConfirmationToken(now)
	if err != nil {
		return err
	}

	issued, err := gh.Repositories(rt).User.IssueConfirmationToken(ctx,
		usr.ID,
		usr.EmailConfirmationToken,
		now,
		now.Add(-minInterval),
	)
	if err != nil || !issued {
		return err
	}

	sc, err := signupconfirmation.New(
		usr,
		subject,
		token,
		confirmPath+"?token="+url.QueryEscape(token),
	)
	if err != nil {
		return err
	}

	return gh.Dispatch(rt).SignupConfirmation(sc)
}

const SignupAttemptNoticeEvery = 24 * time.Hour

func SendSignupAttemptNotice(
	ctx context.Context,
	rt *runtime.Runtime,
	address string,
	subject string,
	signinPath string,
) error {
	owner, err := gh.Repositories(rt).User.GetByEmail(ctx, address, common.QueryOptions{Limit: 1})
	if err != nil {
		if errors.Is(err, errs.ErrNoRows) {
			return nil
		}
		return err
	}

	sum := sha256.Sum256([]byte(strings.ToLower(address)))
	first, err := gh.Throttle(rt).Once(ctx, "signup-attempt:"+hex.EncodeToString(sum[:]), SignupAttemptNoticeEvery)
	if err != nil || !first {
		return err
	}

	notice, err := signupattempt.New(owner, subject, signinPath)
	if err != nil {
		return err
	}

	return gh.Dispatch(rt).SignupAttempt(notice)
}

func BoardName(ctx context.Context, rt *runtime.Runtime) string {
	settingSystem, err := repoSetting.GetByID[setting.System](ctx, gh.Repositories(rt).Setting, "system")
	if err != nil {
		return ""
	}
	return settingSystem.JSONValue.Name
}

func ResolveAddress(
	ctx context.Context,
	rt *runtime.Runtime,
	address string,
	emailIsJID bool,
) (normalized string, isJID bool, err error) {
	settingAuth, err := repoSetting.GetByID[setting.Auth](ctx, gh.Repositories(rt).Setting, "auth")
	if err != nil {
		return "", false, err
	}

	switch settingAuth.JSONValue.AddressType {
	case setting.JID:
		isJID = true
	case setting.EmailAndJID:
		isJID = emailIsJID
	}

	normalized, err = validateAddress(address, isJID)
	return normalized, isJID, err
}
