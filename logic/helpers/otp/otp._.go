package otp

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	"xn--gckvb8fzb.com/hyperuplink/services/throttle"
)

func ThrottleKey(id uuid.UUID) string {
	return "otp:" + id.String()
}

func Verify(ctx context.Context, rt *runtime.Runtime, usr *user.User, code string) error {
	brake := gh.Throttle(rt)
	key := ThrottleKey(usr.ID)

	remaining, err := brake.Attempt(ctx, throttle.OTP, key)
	if err != nil {
		return err
	}
	if remaining > 0 {
		return errs.ErrRateLimited
	}

	secret, err := Open(rt, usr.ID, usr.OTPSecret)
	if err != nil {
		rt.Error("twofactor", "the two-factor secret could not be decrypted", "user", usr.ID.String(), "error", err)
		return errors.Join(errs.ErrOTPSecretUnreadable, brake.Uncount(ctx, key))
	}

	step, ok := user.MatchOTP(secret, code, time.Now().UTC())
	if !ok {
		return errs.ErrOTPCodeWrong
	}

	accepted, err := gh.Repositories(rt).User.AcceptOTPStep(ctx, usr.ID, step)
	if err != nil {
		return err
	}
	if !accepted {
		return errs.ErrOTPCodeWrong
	}

	return brake.Clear(ctx, key)
}

func VerifyRecovery(ctx context.Context, rt *runtime.Runtime, usr *user.User, code string) error {
	brake := gh.Throttle(rt)
	key := ThrottleKey(usr.ID)

	remaining, err := brake.Attempt(ctx, throttle.OTP, key)
	if err != nil {
		return err
	}
	if remaining > 0 {
		return errs.ErrRateLimited
	}

	consumed, err := gh.Repositories(rt).User.ConsumeRecoveryCode(ctx, usr.ID, user.HashRecoveryCode(code))
	if err != nil {
		return err
	}
	if !consumed {
		return errs.ErrRecoveryCodeWrong
	}

	return brake.Clear(ctx, key)
}
