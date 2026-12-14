package main

import (
	"errors"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/pquerna/otp/totp"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/services/throttle"
)

func parallel(n int, attempt func() error) (results map[error]int) {
	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)
	results = map[error]int{}
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := attempt()
			mu.Lock()
			results[errs.Public(err)]++
			mu.Unlock()
		}()
	}
	wg.Wait()

	return results
}

func TestSignInBrakeChecksOneOfParallelAttempts(t *testing.T) {
	h := apiTest(t)

	signUpPending(t, h, "parallel", "parallel@example.org")
	if _, err := database.Exec(h.ctx, database.From(h.rt),
		`UPDATE users SET confirmed_at = NOW() WHERE username = 'parallel'`); err != nil {
		t.Fatal(err)
	}

	const address = "192.0.2.70"
	wrong := func() error {
		_, err := logicsession.CheckPassword(h.ctx, h.rt, "parallel", "wrong-password", address)
		return err
	}
	for range 5 {
		if err := wrong(); !errors.Is(err, errs.ErrUsernamePasswordWrong) {
			t.Fatalf("a wrong password = %v", err)
		}
	}
	time.Sleep(1100 * time.Millisecond)

	results := parallel(50, wrong)
	if results[errs.ErrUsernamePasswordWrong] != 1 || results[errs.ErrRateLimited] != 49 {
		t.Errorf("50 parallel attempts after the delay = %v, want one checked and 49 braked", results)
	}

	key := logicsession.SignInThrottleKey("parallel", address)
	if n, err := gh.Throttle(h.rt).Count(h.ctx, key); err != nil || n != 6 {
		t.Errorf("the counter after the burst = %d, %v, want 6, since braked attempts don't count", n, err)
	}
}

func TestOTPBrakeHoldsAcrossAddressesAndParallelAttempts(t *testing.T) {
	h := apiTest(t)

	usr, secret := h.otpUser(t, "parallel2fa")
	wrong := func() error {
		err := logicotp.Verify(h.ctx, h.rt, usr, "000000")
		if code, _ := totp.GenerateCode(secret, time.Now()); code == "000000" && err == nil {
			return errs.ErrOTPCodeWrong
		}
		return err
	}
	for range 5 {
		if err := wrong(); !errors.Is(err, errs.ErrOTPCodeWrong) {
			t.Fatalf("a wrong code = %v", err)
		}
	}

	code, _ := totp.GenerateCode(secret, time.Now())
	if _, err := logicsession.SignIn(h.ctx, h.rt, &logicsession.SignInInput{
		Username: "parallel2fa", Password: testPassword, OTPCode: code,
	}, "198.51.100.7"); !errors.Is(err, errs.ErrRateLimited) {
		t.Errorf("the right code from another address = %v, want %v", err, errs.ErrRateLimited)
	}

	time.Sleep(1100 * time.Millisecond)
	results := parallel(50, wrong)
	if results[errs.ErrOTPCodeWrong] != 1 || results[errs.ErrRateLimited] != 49 {
		t.Errorf("50 parallel codes after the delay = %v, want one checked and 49 braked", results)
	}

	key := logicotp.ThrottleKey(usr.ID)
	if n, err := gh.Throttle(h.rt).Count(h.ctx, key); err != nil || n != 6 {
		t.Errorf("the counter after the burst = %d, %v, want 6", n, err)
	}

	time.Sleep(2100 * time.Millisecond)
	if err := logicotp.Verify(h.ctx, h.rt, usr, code); err != nil {
		t.Errorf("the right code after the delay = %v", err)
	}
	if n, err := gh.Throttle(h.rt).Count(h.ctx, key); err != nil || n != 0 {
		t.Errorf("the counter after a success = %d, %v, want 0", n, err)
	}
}

func TestThrottleUncountTakesBackOneAttempt(t *testing.T) {
	h := apiTest(t)

	brake := gh.Throttle(h.rt)
	key := "test:uncount:" + time.Now().Format(time.RFC3339Nano)
	for range 3 {
		if _, err := brake.Attempt(h.ctx, throttle.SignIn, key); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []int64{2, 1, 0, 0} {
		if err := brake.Uncount(h.ctx, key); err != nil {
			t.Fatal(err)
		}
		if n, err := brake.Count(h.ctx, key); err != nil || n != want {
			t.Errorf("the counter after an uncount = %d, %v, want %d", n, err, want)
		}
	}
}

func TestWebBrakedCodesDontUseUpTheTwoFactorTries(t *testing.T) {
	h, app := webTest(t)

	usr, _ := h.otpUser(t, "brakedtfa")
	for range 5 {
		if err := logicotp.Verify(h.ctx, h.rt, usr, "000000"); err == nil {
			t.Fatal("a wrong code was accepted")
		}
	}

	wc := newWebClient(t, app, "en")
	wc.signIn("brakedtfa", testPassword)
	for i := range 6 {
		res := wc.post("/session/twofactor", "/session/twofactor", url.Values{"otp_code": {"000000"}})
		res.Body.Close()
		if location := res.Header.Get(fiber.HeaderLocation); strings.Contains(location, "signin") {
			t.Fatalf("braked submit %d ended the pending sign-in: %d %s", i+1, res.StatusCode, location)
		}
	}
}
