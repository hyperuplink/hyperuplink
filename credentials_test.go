package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logiccredentials "xn--gckvb8fzb.com/hyperuplink/logic/helpers/credentials"
	logicapi "xn--gckvb8fzb.com/hyperuplink/logic/root/account/api"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
)

func TestCommonPasswordsAreRejected(t *testing.T) {
	h, app := webTest(t)

	for _, pw := range []string{"password1", "commonuser"} {
		_, err := logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
			Username: "commonuser", Email: "commonuser@example.org", Password: pw, PasswordRepeat: pw,
		}, logicsession.SignUpOptions{})
		var fe *logicsession.FieldError
		if !errors.As(err, &fe) || fe.Field != "password" || err.Error() != "validation_password_common" {
			t.Errorf("signing up with %q = %v, want validation_password_common", pw, err)
		}
	}

	guest := newWebClient(t, app, "en")
	res := guest.post("/session/signup", "/session/signup", url.Values{
		"username": {"webcommon"}, "email": {"webcommon@example.org"},
		"password": {"Password1"}, "password_repeat": {"Password1"},
	})
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "list of common passwords") {
		t.Errorf("the web signup with a common password = %d without the message", res.StatusCode)
	}
	if _, err := h.reloadUser("webcommon"); err == nil {
		t.Error("the web signup with a common password created an account")
	}

	h.signUp(t, "weakchanger")
	wc := newWebClient(t, app, "en")
	wc.signIn("weakchanger", testPassword)
	res = wc.post("/account/password", "/account/password/update", url.Values{
		"current_password": {testPassword}, "new_password": {"weakchanger"}, "new_password_repeat": {"weakchanger"},
	})
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if _, page := wc.get("/account/password"); !strings.Contains(string(body)+page, "list of common passwords") {
		t.Errorf("the web password change to the username = %d without the message", res.StatusCode)
	}
	expectProblem(t, h.do(t, http.MethodPut, "/api/v1/account/password", h.keys["weakchanger"], map[string]any{
		"current_password": testPassword, "new_password": "qwerty123", "new_password_repeat": "qwerty123",
	}), 422, "validation_password_common")

	rt, err := newRuntime("file://" + filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err = createUser(rt, `{"username":"commoncli","email":"commoncli@example.org","password":"12345678"}`); err == nil ||
		err.Error() != "validation_password_common" {
		t.Errorf("-create-user with a common password = %v, want validation_password_common", err)
	}

	usr := h.users["weakchanger"]
	if err = usr.SetPassword("iloveyou1"); err != nil {
		t.Fatal(err)
	}
	if _, err = gh.Repositories(h.rt).User.SetPassword(h.ctx, usr.ID, usr.Password); err != nil {
		t.Fatal(err)
	}
	wc = newWebClient(t, app, "en")
	wc.signIn("weakchanger", "iloveyou1")
	if _, body := wc.get("/"); !strings.Contains(body, "list of common passwords") {
		t.Error("signing in with a common password shows no warning")
	}
}

func TestChangingCredentialsSignsOutOtherBrowsers(t *testing.T) {
	h, app := webTest(t)
	h.signUp(t, "twobrowsers")

	here := newWebClient(t, app, "en")
	here.signIn("twobrowsers", testPassword)
	there := newWebClient(t, app, "en")
	there.signIn("twobrowsers", testPassword)

	res := here.post("/account/password", "/account/password/update", url.Values{
		"current_password": {testPassword}, "new_password": {"a much better passphrase"},
		"new_password_repeat": {"a much better passphrase"},
	})
	res.Body.Close()
	if status, _ := here.get("/account"); status != 200 {
		t.Errorf("the browser that changed the password = %d on /account, want it signed in", status)
	}
	if status, _ := there.get("/account"); status == 200 {
		t.Error("another browser is still signed in after the password change")
	}

	_, secret := h.otpUser(t, "twofactorer")
	first := newWebClient(t, app, "en")
	second := newWebClient(t, app, "en")
	for i, wc := range []*webClient{first, second} {
		wc.signIn("twofactorer", testPassword)
		code, _ := totp.GenerateCode(secret, time.Now().Add(time.Duration(i)*30*time.Second))
		res := wc.post("/session/twofactor", "/session/twofactor", url.Values{"otp_code": {code}})
		res.Body.Close()
		if status, _ := wc.get("/account"); status != 200 {
			t.Fatalf("browser %d didn't get through the second factor", i+1)
		}
	}
	res = first.post("/account/twofactor", "/account/twofactor/disable", url.Values{"current_password": {testPassword}})
	res.Body.Close()
	if status, _ := first.get("/account"); status != 200 {
		t.Error("the browser that disabled two-factor authentication was signed out")
	}
	if status, _ := second.get("/account"); status == 200 {
		t.Error("another browser is still signed in after two-factor authentication was disabled")
	}
}

func TestPasswordChangesRevokeKeysWhenAsked(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "keyholder")
	usr := h.users["keyholder"]

	_, other, err := logicapi.Create(h.ctx, h.rt, usr, &logicapi.CreateInput{KeyName: "laptop"})
	if err != nil {
		t.Fatal(err)
	}
	expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/password", h.keys["keyholder"], map[string]any{
		"current_password": testPassword, "new_password": "first new passphrase", "new_password_repeat": "first new passphrase",
	}), 204)
	expectStatus(t, h.get(t, "/api/v1/account", other), 200)

	expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/password", h.keys["keyholder"], map[string]any{
		"current_password": "first new passphrase", "new_password": "second new passphrase",
		"new_password_repeat": "second new passphrase", "revoke_keys": true,
	}), 204)
	expectProblem(t, h.get(t, "/api/v1/account", other), 401, "err_apikey_invalid")
	expectStatus(t, h.get(t, "/api/v1/account", h.keys["keyholder"]), 200)
}

func TestKeysExpire(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "expirer")
	usr := h.users["expirer"]

	key, secret, err := logicapi.Create(h.ctx, h.rt, usr, &logicapi.CreateInput{KeyName: "short", ExpiresDays: 1})
	if err != nil {
		t.Fatal(err)
	}
	_, manual, err := logicapi.Create(h.ctx, h.rt, usr, &logicapi.CreateInput{KeyName: "forever"})
	if err != nil {
		t.Fatal(err)
	}
	expectStatus(t, h.get(t, "/api/v1/account", secret), 200)
	if _, err = database.From(h.rt).Exec(h.ctx, `UPDATE apikeys SET expires_at = (NOW() AT TIME ZONE 'UTC') - interval '1 minute'
		WHERE id = $1`, key.ID); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, h.get(t, "/api/v1/account", secret), 401, "err_apikey_invalid")

	res := h.get(t, "/api/v1/", "")
	expectStatus(t, res, 200)
	if days := res.JSON(t)["session_key_days"]; days != float64(30) {
		t.Errorf("session_key_days = %v, want 30", days)
	}

	var tokens []string
	for range 6 {
		res := h.do(t, http.MethodPost, "/api/v1/session", "", map[string]any{"username": "expirer", "password": testPassword})
		expectStatus(t, res, 201)
		body := res.JSON(t)
		k := object(t, body, "key")
		if k["kind"] != "session" || k["expires_at"] == nil {
			t.Errorf("sign-in key = %v, want a session key with an end", k)
		}
		tokens = append(tokens, body["token"].(string))
	}
	expectProblem(t, h.get(t, "/api/v1/account", h.keys["expirer"]), 401, "err_apikey_invalid")
	expectProblem(t, h.get(t, "/api/v1/account", tokens[0]), 401, "err_apikey_invalid")
	for _, token := range tokens[1:] {
		expectStatus(t, h.get(t, "/api/v1/account", token), 200)
	}
	expectStatus(t, h.get(t, "/api/v1/account", manual), 200)
}

func TestAPendingCodeStepEndsWithACredentialChange(t *testing.T) {
	h, app := webTest(t)
	_, secret := h.otpUser(t, "pendingstale")

	wc := newWebClient(t, app, "en")
	wc.signIn("pendingstale", testPassword)
	if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users
		SET credentials_changed_at = (NOW() AT TIME ZONE 'UTC') + interval '1 second'
		WHERE username = 'pendingstale'`); err != nil {
		t.Fatal(err)
	}

	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	res := wc.post("/session/twofactor", "/session/twofactor", url.Values{"otp_code": {code}})
	res.Body.Close()
	if status, _ := wc.get("/account"); status == 200 {
		t.Error("the code step finished a sign-in whose password step predates the credential change")
	}
}

func TestEnablingTwoFactorSignsOutOtherBrowsers(t *testing.T) {
	h, app := webTest(t)
	h.signUp(t, "enabler")

	here := newWebClient(t, app, "en")
	here.signIn("enabler", testPassword)
	there := newWebClient(t, app, "en")
	there.signIn("enabler", testPassword)

	_, page := here.get("/account/twofactor")
	match := regexp.MustCompile(`id="otp_secret"[^>]*value="([A-Z2-7]+)"`).FindStringSubmatch(page)
	if match == nil {
		t.Fatal("the enrollment page shows no secret")
	}
	code, err := totp.GenerateCode(match[1], time.Now())
	if err != nil {
		t.Fatal(err)
	}
	res := here.post("/account/twofactor", "/account/twofactor/enable", url.Values{"otp_code": {code}})
	res.Body.Close()
	if usr, rerr := h.reloadUser("enabler"); rerr != nil || !usr.OTPEnabled {
		t.Fatalf("two-factor authentication wasn't enabled: %v", rerr)
	}
	if status, _ := here.get("/account"); status != 200 {
		t.Error("the browser that enabled two-factor authentication was signed out")
	}
	if status, _ := there.get("/account"); status == 200 {
		t.Error("another browser is still signed in after two-factor authentication was enabled")
	}
}

func TestStaleSessionsLoseTheirAttachments(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "stalefile")
	h.enableAttachments(t, true)
	t.Cleanup(func() { h.enableAttachments(t, false) })

	res := h.upload(t, h.keys["juno"], map[string]string{"stale.txt": "stale session file " + time.Now().Format(time.RFC3339Nano)})
	expectStatus(t, res, 201)
	attID := items(t, res.JSON(t), "attachments")[0]["id"].(string)
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["juno"], map[string]any{
		"text": "A file for moderators.", "attachment_ids": []string{attID},
	}), 201)
	h.setDefaultPermission(t, permission.LevelNone)

	wc := newWebClient(t, app, "en")
	wc.signIn(b.moderator, testPassword)
	if status, _ := wc.get("/attachment/" + attID); status != 200 {
		t.Fatalf("the moderator's attachment = %d, want 200", status)
	}
	expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/password", h.keys[b.moderator], map[string]any{
		"current_password": testPassword, "new_password": "stale file passphrase", "new_password_repeat": "stale file passphrase",
	}), 204)
	if status, _ := wc.get("/attachment/" + attID); status != 404 {
		t.Errorf("a session from before the password change gets the attachment: %d", status)
	}
}

func TestKeysAreNotIssuedAcrossACredentialChange(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "inflight")
	before, err := h.reloadUser("inflight")
	if err != nil {
		t.Fatal(err)
	}

	expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/password", h.keys["inflight"], map[string]any{
		"current_password": testPassword, "new_password": "in flight passphrase",
		"new_password_repeat": "in flight passphrase", "revoke_keys": true,
	}), 204)

	if _, _, err = logicapi.CreateSignIn(h.ctx, h.rt, before, "late"); !errors.Is(err, errs.ErrUsernamePasswordWrong) {
		t.Errorf("a sign-in key across the change = %v, want username_password_wrong", err)
	}
	if _, _, err = logicapi.Create(h.ctx, h.rt, before, &logicapi.CreateInput{KeyName: "late"}); !errors.Is(err, errs.ErrForbidden) {
		t.Errorf("a key across the change = %v, want err_forbidden", err)
	}
	var n int
	if err = database.From(h.rt).QueryRow(h.ctx, `SELECT count(*) FROM apikeys WHERE user_id = $1 AND name = 'late'`, before.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("%d keys were issued across the change", n)
	}
}

func TestCurrentPasswordChecksAreBraked(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "guesser")
	t.Cleanup(func() {
		if err := gh.Throttle(h.rt).Clear(h.ctx, logiccredentials.ThrottleKey(h.users["guesser"].ID)); err != nil {
			t.Error(err)
		}
	})

	change := func(current string) apiResponse {
		return h.do(t, http.MethodPut, "/api/v1/account/password", h.keys["guesser"], map[string]any{
			"current_password": current, "new_password": "guessed passphrase", "new_password_repeat": "guessed passphrase",
		})
	}
	for i := range 5 {
		expectProblem(t, change("wrong guess "+strconv.Itoa(i)), 422, "err_password_wrong")
	}
	expectProblem(t, change(testPassword), 429, "err_rate_limited")
}
