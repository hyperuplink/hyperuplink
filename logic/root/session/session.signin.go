package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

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

const knownAddressTTL = 30 * 24 * time.Hour

type WaitError struct {
	After time.Duration
}

func (e *WaitError) Error() string {
	return errs.ErrRateLimited.Error()
}

func (e *WaitError) Unwrap() error {
	return errs.ErrRateLimited
}

func (e *WaitError) Seconds() int {
	return int((e.After + time.Second - 1) / time.Second)
}

type RenamedError struct {
	Username string
}

func (e *RenamedError) Error() string {
	return errs.ErrUsernameRenamed.Error()
}

func (e *RenamedError) Unwrap() error {
	return errs.ErrUsernameRenamed
}

func usernameHash(username string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(username))))
	return hex.EncodeToString(sum[:])
}

func SignInThrottleKey(username string, address string) string {
	return "signin:" + usernameHash(username) + ":" + gh.AddressKey(address)
}

func SignInAccountThrottleKey(username string) string {
	return "signin:" + usernameHash(username)
}

func CheckPassword(
	ctx context.Context,
	rt *runtime.Runtime,
	username string,
	pw string,
	address string,
) (usr *user.User, err error) {
	brake := gh.Throttle(rt)
	counted := []string{SignInThrottleKey(username, address)}

	remaining, err := brake.Attempt(ctx, throttle.SignIn, counted[0])
	if err != nil {
		return nil, err
	}
	if remaining > 0 {
		return nil, &WaitError{After: remaining}
	}

	known, err := brake.Remembers(ctx, counted[0])
	if err != nil {
		return nil, err
	}
	if !known {
		accountKey := SignInAccountThrottleKey(username)
		if remaining, err = brake.Attempt(ctx, throttle.SignIn, accountKey); err != nil {
			return nil, err
		}
		if remaining > 0 {
			return nil, errors.Join(&WaitError{After: remaining}, brake.Uncount(ctx, counted[0]))
		}
		counted = append(counted, accountKey)
	}

	uncount := func(cause error) error {
		for _, key := range counted {
			cause = errors.Join(cause, brake.Uncount(ctx, key))
		}
		return cause
	}
	reset := func() error {
		return errors.Join(
			brake.Clear(ctx, counted[0]),
			brake.Clear(ctx, SignInAccountThrottleKey(username)),
		)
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
	switch {
	case err == nil:
		match, params, cerr := usr.CheckPassword(pw)
		if errors.Is(cerr, errs.ErrRateLimited) {
			return nil, uncount(cerr)
		}
		if cerr == nil && match {
			if err = reset(); err != nil {
				return nil, err
			}
			rehash(ctx, rt, usr, pw, params)
			return signedIn(ctx, rt, usr, username, address)
		}
	case errors.Is(err, errs.ErrNoRows):
		usr = nil
	default:
		return nil, err
	}

	renamed, err := renamedTo(ctx, rt, username, pw, address, usr != nil)
	if errors.Is(err, errs.ErrRateLimited) {
		return nil, uncount(err)
	}
	if err != nil {
		return nil, err
	}
	if renamed == nil {
		return nil, errs.ErrUsernamePasswordWrong
	}
	if err = errors.Join(reset(), brake.Clear(ctx, SignInAccountThrottleKey(renamed.Username))); err != nil {
		return nil, err
	}

	return nil, &RenamedError{Username: renamed.Username}
}

func signedIn(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	username string,
	address string,
) (*user.User, error) {
	if usr.BannedAt.Valid {
		return nil, errs.ErrAccountBanned
	}
	if !usr.IsConfirmed() {
		return nil, errs.ErrAccountUnconfirmed
	}

	if err := TrustAddress(ctx, rt, username, address); err != nil {
		return nil, err
	}

	return usr, nil
}

func TrustAddress(ctx context.Context, rt *runtime.Runtime, username string, address string) error {
	brake := gh.Throttle(rt)
	return errors.Join(
		brake.Clear(ctx, SignInThrottleKey(username, address)),
		brake.Clear(ctx, SignInAccountThrottleKey(username)),
		brake.Remember(ctx, SignInThrottleKey(username, address), knownAddressTTL),
	)
}

func rehash(ctx context.Context, rt *runtime.Runtime, usr *user.User, pw string, params *user.PasswordParams) {
	if !user.NeedsRehash(params) {
		return
	}

	old := usr.Password
	if err := usr.SetPassword(pw); err != nil {
		usr.Password = old
		rt.Warn("session", "the password could not be hashed again", "user", usr.ID.String(), "error", err)
		return
	}
	if err := gh.Repositories(rt).User.Rehash(ctx, usr.ID, old, usr.Password); err != nil {
		rt.Warn("session", "the new password hash could not be stored", "user", usr.ID.String(), "error", err)
	}
}

func renamedTo(
	ctx context.Context,
	rt *runtime.Runtime,
	username string,
	pw string,
	address string,
	compared bool,
) (*user.User, error) {
	brake := gh.Throttle(rt)
	candidates, err := gh.Repositories(rt).User.GetRenamedFrom(ctx, username)
	if err != nil && !errors.Is(err, errs.ErrNoRows) {
		return nil, err
	}

	if len(candidates) == 0 && !compared {
		if _, _, derr := user.CheckHash(decoy(), pw); errors.Is(derr, errs.ErrRateLimited) {
			return nil, derr
		}
		return nil, nil
	}

	for i := range candidates {
		known, err := brake.Remembers(ctx, SignInThrottleKey(candidates[i].Username, address))
		if err != nil {
			return nil, err
		}
		accountKey := SignInAccountThrottleKey(candidates[i].Username)
		if !known {
			remaining, err := brake.Attempt(ctx, throttle.SignIn, accountKey)
			if err != nil {
				return nil, err
			}
			if remaining > 0 {
				if compared {
					continue
				}
				return nil, &WaitError{After: remaining}
			}
		}
		match, _, cerr := candidates[i].CheckPassword(pw)
		if errors.Is(cerr, errs.ErrRateLimited) {
			if !known {
				if uerr := brake.Uncount(ctx, accountKey); uerr != nil {
					return nil, uerr
				}
			}
			if compared {
				continue
			}
			return nil, cerr
		}
		compared = true
		if cerr == nil && match {
			return &candidates[i], nil
		}
	}

	return nil, nil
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
