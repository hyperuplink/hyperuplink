package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (h *apiHarness) otpUser(t *testing.T, name string) (*user.User, string) {
	t.Helper()

	usr, err := logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
		Username:       name,
		Email:          name + "@example.org",
		Password:       testPassword,
		PasswordRepeat: testPassword,
	}, logicsession.SignUpOptions{Activate: true})
	if err != nil {
		t.Fatal(err)
	}
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "Test", AccountName: name})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = database.Exec(h.ctx, database.From(h.rt),
		`UPDATE users SET otp_enabled = TRUE, otp_secret = $2 WHERE id = $1`,
		usr.ID, key.Secret()); err != nil {
		t.Fatal(err)
	}
	if usr, err = h.reloadUser(name); err != nil {
		t.Fatal(err)
	}

	return usr, key.Secret()
}

func TestOTPCodesWorkOnce(t *testing.T) {
	h := apiTest(t)

	usr, secret := h.otpUser(t, "replayed")
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	var accepted atomic.Int32
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if logicotp.Verify(h.ctx, h.rt, usr, code) == nil {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 1 {
		t.Errorf("ten concurrent uses of one code were accepted %d times, want once", accepted.Load())
	}

	fresh, err := h.reloadUser("replayed")
	if err != nil {
		t.Fatal(err)
	}
	if err = logicotp.Verify(h.ctx, h.rt, fresh, code); err == nil {
		t.Error("a replayed code was accepted")
	}
}

func TestOTPFailuresDelayFurtherAttempts(t *testing.T) {
	h := apiTest(t)

	usr, secret := h.otpUser(t, "guessed")
	for range 5 {
		if err := logicotp.Verify(h.ctx, h.rt, usr, "000000"); !errors.Is(err, errs.ErrOTPCodeWrong) {
			if code, _ := totp.GenerateCode(secret, time.Now()); code != "000000" {
				t.Fatalf("a wrong code = %v", err)
			}
		}
	}

	usr, err := h.reloadUser("guessed")
	if err != nil {
		t.Fatal(err)
	}
	code, _ := totp.GenerateCode(secret, time.Now())
	if err = logicotp.Verify(h.ctx, h.rt, usr, code); !errors.Is(err, errs.ErrRateLimited) {
		t.Errorf("the right code after five failures = %v, want %v", err, errs.ErrRateLimited)
	}

	if _, err = logicsession.SignIn(h.ctx, h.rt, &logicsession.SignInInput{
		Username: "guessed", Password: testPassword, OTPCode: code,
	}, "192.0.2.60"); !errors.Is(err, errs.ErrRateLimited) {
		t.Errorf("the API sign-in after five failures = %v, want %v", err, errs.ErrRateLimited)
	}

	time.Sleep(1100 * time.Millisecond)
	if err = logicotp.Verify(h.ctx, h.rt, usr, code); err != nil {
		t.Errorf("the right code after the delay = %v", err)
	}
}
