package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
)

func TestWebSignUpRejectsReservedAndTakenNames(t *testing.T) {
	h := apiTest(t)

	for name, want := range map[string]string{
		"Sysop":   "validation_username_reserved",
		"VERA":    "validation_username_taken",
		"bad<me>": "validation_username_format",
		"sys op":  "validation_username_format",
		"ѕysop":   "validation_username_format",
	} {
		_, err := logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
			Username:       name,
			Email:          "fresh-" + url.QueryEscape(name) + "@example.org",
			Password:       testPassword,
			PasswordRepeat: testPassword,
		}, logicsession.SignUpOptions{})
		var fe *logicsession.FieldError
		if !errors.As(err, &fe) || fe.Field != "username" || !errors.Is(err, errs.ErrValidation) || err.Error() != want {
			t.Errorf("signing up as %q = %v, want %s", name, err, want)
		}
	}
}

func TestWebSignUpWithATakenAddressLooksLikeANewOne(t *testing.T) {
	h, app := webTest(t)

	wc := newWebClient(t, app, "en")
	res := wc.post("/session/signup", "/session/signup", url.Values{
		"username":        {"copycat"},
		"email":           {"VERA@example.org"},
		"password":        {testPassword},
		"password_repeat": {testPassword},
	})
	res.Body.Close()
	if res.StatusCode != 303 {
		t.Fatalf("signup with a taken address = %d, want the redirect of a new signup", res.StatusCode)
	}
	if location := res.Header.Get("Location"); location == "" || !containsPath(location, "session/confirm") {
		t.Errorf("signup with a taken address redirects to %q", location)
	}
	if _, err := h.reloadUser("copycat"); !errors.Is(err, errs.ErrNoRows) {
		t.Errorf("a signup with a taken address created an account: %v", err)
	}
}

func containsPath(location string, p string) bool {
	u, err := url.Parse(location)
	return err == nil && len(u.Path) >= len(p) && u.Path[len(u.Path)-len(p):] == p
}

func TestSignupAttemptNoticeGoesOutOnceADay(t *testing.T) {
	h := apiTest(t)

	const address = "Juno@Example.org"
	for range 2 {
		if err := logicsession.SendSignupAttemptNotice(h.ctx, h.rt, address, "Hyperuplink", "session/signin"); err != nil {
			t.Fatal(err)
		}
	}

	sum := sha256.Sum256([]byte(strings.ToLower(address)))
	first, err := gh.Throttle(h.rt).Once(h.ctx, "signup-attempt:"+hex.EncodeToString(sum[:]), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if first {
		t.Error("the notice left no marker that keeps a second one from going out the same day")
	}
}
