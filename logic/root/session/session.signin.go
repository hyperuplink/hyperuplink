package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"

	"xn--gckvb8fzb.com/glides/helpers/password"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	"xn--gckvb8fzb.com/hyperuplink/services/throttle"
)

type SignInInput struct {
	Username     string `json:"username" form:"username" validate:"required,min=2,max=32"`
	Password     string `json:"password" form:"password" validate:"required,min=8,max=64"`
	OTPCode      string `json:"otp_code" form:"otp_code" validate:"omitempty,numeric,len=6"`
	RecoveryCode string `json:"recovery_code" form:"recovery_code" validate:"omitempty,max=32"`
}

var (
	decoyOnce sync.Once
	decoyHash string
)

func decoy() string {
	decoyOnce.Do(func() {
		decoyHash, _ = password.HashRandom()
	})

	return decoyHash
}

func SignInThrottleKey(username string, address string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(username))))
	return "signin:" + hex.EncodeToString(sum[:]) + ":" + gh.AddressKey(address)
}

func CheckPassword(
	ctx context.Context,
	rt *runtime.Runtime,
	username string,
	pw string,
	address string,
) (usr *user.User, err error) {
	brake := gh.Throttle(rt)
	key := SignInThrottleKey(username, address)

	remaining, err := brake.Attempt(ctx, throttle.SignIn, key)
	if err != nil {
		return nil, err
	}
	if remaining > 0 {
		return nil, errs.ErrRateLimited
	}

	usr, err = gh.Repositories(rt).User.GetByUsername(ctx,
		username,
		common.QueryOptions{
			WithBanned:  true,
			WithSpammed: false,
			WithDeleted: false,
			Limit:       1,
		},
	)
	if err != nil {
		if errors.Is(err, errs.ErrNoRows) {
			if _, _, derr := user.CheckHash(decoy(), pw); errors.Is(derr, errs.ErrRateLimited) {
				return nil, errors.Join(derr, brake.Uncount(ctx, key))
			}
			return nil, errs.ErrUsernamePasswordWrong
		}
		return nil, err
	}

	match, _, cerr := usr.CheckPassword(pw)
	if errors.Is(cerr, errs.ErrRateLimited) {
		return nil, errors.Join(cerr, brake.Uncount(ctx, key))
	}
	if cerr != nil || !match {
		return nil, errs.ErrUsernamePasswordWrong
	}

	if cerr := brake.Clear(ctx, key); cerr != nil {
		return nil, cerr
	}

	if usr.BannedAt.Valid {
		return nil, errs.ErrAccountBanned
	}
	if !usr.IsConfirmed() {
		return nil, errs.ErrAccountUnconfirmed
	}

	return usr, nil
}

func SignIn(
	ctx context.Context,
	rt *runtime.Runtime,
	in *SignInInput,
	address string,
) (usr *user.User, err error) {
	if usr, err = CheckPassword(ctx, rt, in.Username, in.Password, address); err != nil {
		return nil, err
	}

	if usr.OTPEnabled {
		switch {
		case in.RecoveryCode != "":
			err = logicotp.VerifyRecovery(ctx, rt, usr, in.RecoveryCode)
		case in.OTPCode != "":
			err = logicotp.Verify(ctx, rt, usr, in.OTPCode)
		default:
			err = errs.ErrOTPRequired
		}
		if err != nil {
			return nil, err
		}
	}

	return usr, nil
}
