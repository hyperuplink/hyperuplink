package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"
	"xn--gckvb8fzb.com/glides/helpers/password"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	logicreset "xn--gckvb8fzb.com/hyperuplink/logic/root/session/reset"
)

func TestSignInWaitsAfterRepeatedFailuresFromManyAddresses(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "spread")

	check := func(pw, address string, want error) {
		t.Helper()
		_, err := logicsession.CheckPassword(h.ctx, h.rt, "spread", pw, address)
		if want == nil && err != nil || want != nil && !errors.Is(err, want) {
			t.Errorf("spread from %s = %v, want %v", address, err, want)
		}
	}

	check(testPassword, "192.0.2.70", nil)
	for i := range 5 {
		check("wrong-password", fmt.Sprintf("198.51.100.%d", i+1), errs.ErrUsernamePasswordWrong)
	}
	check(testPassword, "198.51.100.99", errs.ErrRateLimited)
	check(testPassword, "192.0.2.70", nil)
	check(testPassword, "198.51.100.99", nil)
}

func TestSignInStoresAHashWithTheCurrentParameters(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "oldhash")

	salt := []byte("0123456789abcdef")
	key := argon2.IDKey([]byte(testPassword), salt, 1, 8*1024, 1, 32)
	weak := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, 8*1024, 1, 1,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
	db := database.From(h.rt)
	if _, err := db.Exec(h.ctx, `UPDATE users SET password = $2 WHERE id = $1`, h.users["oldhash"].ID, weak); err != nil {
		t.Fatal(err)
	}
	stamp := h.users["oldhash"].CredentialsStamp()

	if _, err := logicsession.CheckPassword(h.ctx, h.rt, "oldhash", testPassword, "192.0.2.71"); err != nil {
		t.Fatal(err)
	}

	usr, err := h.reloadUser("oldhash")
	if err != nil {
		t.Fatal(err)
	}
	match, params, err := password.Check(usr.Password, testPassword)
	if err != nil || !match {
		t.Fatalf("the stored hash doesn't match the password: %v", err)
	}
	if params.Memory != password.HashMem || params.Iterations != password.HashIter || params.Parallelism != password.HashParallelism {
		t.Errorf("the hash kept the parameters %+v", params)
	}
	if usr.CredentialsStamp() != stamp {
		t.Error("the new hash signed out the other sessions")
	}
}

func TestSignInUnderARenamedNameNamesTheNewOne(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "tidied-1a2b3c4d")
	db := database.From(h.rt)
	if _, err := db.Exec(h.ctx, `INSERT INTO renamed_usernames (user_id, old_username) VALUES ($1, 'Tidied!')`,
		h.users["tidied-1a2b3c4d"].ID); err != nil {
		t.Fatal(err)
	}

	_, err := logicsession.CheckPassword(h.ctx, h.rt, "tidied!", "wrong-password", "192.0.2.72")
	if !errors.Is(err, errs.ErrUsernamePasswordWrong) {
		t.Errorf("a wrong password under the old name = %v", err)
	}

	_, err = logicsession.CheckPassword(h.ctx, h.rt, "tidied!", testPassword, "192.0.2.72")
	var renamed *logicsession.RenamedError
	if !errors.As(err, &renamed) || renamed.Username != "tidied-1a2b3c4d" {
		t.Fatalf("the old name with the password = %v", err)
	}

	res := h.do(t, http.MethodPost, "/api/v1/session", "", map[string]any{
		"username": "Tidied!", "password": testPassword,
	})
	expectProblem(t, res, 401, "err_username_renamed")
	if detail, _ := res.JSON(t)["detail"].(string); detail != "tidied-1a2b3c4d" {
		t.Errorf("the problem names %q", detail)
	}

	_, app := webTest(t)
	wc := newWebClient(t, app, "en")
	res2 := wc.post("/session/signin", "/session/signin", url.Values{
		"username": {"Tidied!"}, "password": {testPassword},
	})
	page := readBody(t, res2)
	if res2.StatusCode != 200 || !strings.Contains(page, `value="tidied-1a2b3c4d"`) {
		t.Errorf("the sign-in page = %d without the new name in the field", res2.StatusCode)
	}
}

func TestAPICountsRequestsBeforeTheKeyIsRead(t *testing.T) {
	h := apiTest(t)

	cfg := h.cfg
	cfg.RateLimitAddress = 3
	app, err := h.newApp(cfg)
	if err != nil {
		t.Fatal(err)
	}

	for i := range 3 {
		res := h.request(t, app, http.MethodGet, "/api/v1/account", "not-a-key", nil, nil)
		if res.Status != 401 {
			t.Fatalf("request %d with an unknown key: status %d\n%s", i+1, res.Status, res.Body)
		}
	}
	expectProblem(t, h.request(t, app, http.MethodGet, "/api/v1/account", "not-a-key", nil, nil), 429, "err_rate_limited")
}

func TestAPasswordResetLetsTheMemberPastTheAccountBrake(t *testing.T) {
	h := apiTest(t)
	if _, err := logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
		Username: "locked", Email: "locked@example.org", Password: testPassword, PasswordRepeat: testPassword,
	}, logicsession.SignUpOptions{Activate: true}); err != nil {
		t.Fatal(err)
	}

	for i := range 5 {
		if _, err := logicsession.CheckPassword(h.ctx, h.rt, "locked", "wrong-password", fmt.Sprintf("198.51.100.%d", 20+i)); !errors.Is(err, errs.ErrUsernamePasswordWrong) {
			t.Fatalf("failure %d = %v", i+1, err)
		}
	}
	_, err := logicsession.CheckPassword(h.ctx, h.rt, "locked", testPassword, "203.0.113.5")
	var wait *logicsession.WaitError
	if !errors.As(err, &wait) || wait.Seconds() < 1 {
		t.Fatalf("the right password from a new address = %v", err)
	}

	res := h.do(t, http.MethodPost, "/api/v1/session", "", map[string]any{
		"username": "locked", "password": testPassword,
	})
	expectProblem(t, res, 429, "err_rate_limited")
	if res.Header.Get("Retry-After") == "" {
		t.Error("the brake's 429 has no Retry-After")
	}

	token := h.resetToken(t, "locked", time.Now())
	if err = logicreset.Create(h.ctx, h.rt, &logicreset.CreateInput{
		Token: token, NewPassword: "a locked out passphrase", NewPasswordRepeat: "a locked out passphrase",
	}, "203.0.113.5"); err != nil {
		t.Fatal(err)
	}
	if _, err = logicsession.CheckPassword(h.ctx, h.rt, "locked", "a locked out passphrase", "203.0.113.5"); err != nil {
		t.Errorf("a sign-in from the address of the reset = %v", err)
	}
}

func TestARenamedNameCountsOnTheBrakeOfTheNewName(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "counted-1a2b3c4d")
	if _, err := database.From(h.rt).Exec(h.ctx, `INSERT INTO renamed_usernames (user_id, old_username) VALUES ($1, 'Counted!')`,
		h.users["counted-1a2b3c4d"].ID); err != nil {
		t.Fatal(err)
	}

	for i := range 5 {
		if _, err := logicsession.CheckPassword(h.ctx, h.rt, "counted-1a2b3c4d", "wrong-password", fmt.Sprintf("198.51.100.%d", 40+i)); !errors.Is(err, errs.ErrUsernamePasswordWrong) {
			t.Fatalf("failure %d = %v", i+1, err)
		}
	}
	if _, err := logicsession.CheckPassword(h.ctx, h.rt, "counted!", testPassword, "198.51.100.60"); !errors.Is(err, errs.ErrRateLimited) {
		t.Errorf("the old name past the new name's brake = %v", err)
	}
}

func TestABlockedRenamedAccountLeavesTheHolderCounted(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "rhold")
	h.signUp(t, "rcand-1a2b3c4d")
	if _, err := database.From(h.rt).Exec(h.ctx, `INSERT INTO renamed_usernames (user_id, old_username) VALUES ($1, 'RHOLD')`,
		h.users["rcand-1a2b3c4d"].ID); err != nil {
		t.Fatal(err)
	}

	for i := range 5 {
		if _, err := logicsession.CheckPassword(h.ctx, h.rt, "rcand-1a2b3c4d", "wrong-password", fmt.Sprintf("198.51.100.%d", 80+i)); !errors.Is(err, errs.ErrUsernamePasswordWrong) {
			t.Fatalf("failure %d under the renamed account = %v", i+1, err)
		}
	}

	for i := range 5 {
		if _, err := logicsession.CheckPassword(h.ctx, h.rt, "rhold", "wrong-password", "198.51.100.90"); !errors.Is(err, errs.ErrUsernamePasswordWrong) || errors.Is(err, errs.ErrRateLimited) {
			t.Fatalf("guess %d at the holder = %v, want username_password_wrong", i+1, err)
		}
	}
	if _, err := logicsession.CheckPassword(h.ctx, h.rt, "rhold", "wrong-password", "198.51.100.90"); !errors.Is(err, errs.ErrRateLimited) {
		t.Errorf("the sixth guess at the holder = %v, want err_rate_limited", err)
	}
}
