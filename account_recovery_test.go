package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	webhelpers "xn--gckvb8fzb.com/hyperuplink/http/web/helpers"
	logicapi "xn--gckvb8fzb.com/hyperuplink/logic/root/account/api"
	logicauth "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/auth"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	logicconfirm "xn--gckvb8fzb.com/hyperuplink/logic/root/session/confirm"
	logicforgot "xn--gckvb8fzb.com/hyperuplink/logic/root/session/forgot"
	logicreset "xn--gckvb8fzb.com/hyperuplink/logic/root/session/reset"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (h *apiHarness) resetToken(t *testing.T, username string, at time.Time) string {
	t.Helper()

	usr, err := h.reloadUser(username)
	if err != nil {
		t.Fatal(err)
	}
	token, err := usr.NewPasswordResetToken(at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = database.From(h.rt).Exec(h.ctx, `UPDATE users
		SET password_reset_token = $2, password_reset_sent_at = $3 WHERE id = $1`,
		usr.ID, usr.PasswordResetToken, at); err != nil {
		t.Fatal(err)
	}
	return token
}

func readBody(t *testing.T, res *http.Response) string {
	t.Helper()
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestForgottenPasswordsGetOneTokenPerInterval(t *testing.T) {
	h, app := webTest(t)
	h.signUp(t, "forgetful")

	issued := func() (string, time.Time) {
		var hash string
		var at *time.Time
		if err := database.From(h.rt).QueryRow(h.ctx, `SELECT password_reset_token, password_reset_sent_at
			FROM users WHERE username = 'forgetful'`).Scan(&hash, &at); err != nil {
			t.Fatal(err)
		}
		if at == nil {
			return hash, time.Time{}
		}
		return hash, *at
	}

	in := &logicforgot.CreateInput{Address: "Forgetful@Example.org"}
	if err := logicforgot.Create(h.ctx, h.rt, in, "Password reset", "session/reset"); err != nil {
		t.Fatal(err)
	}
	first, at := issued()
	if first == "" || at.IsZero() {
		t.Fatal("a reset request for a confirmed address issued no token")
	}
	if err := logicforgot.Create(h.ctx, h.rt, in, "Password reset", "session/reset"); err != nil {
		t.Fatal(err)
	}
	if second, _ := issued(); second != first {
		t.Error("a second request within five minutes issued another token")
	}

	answers := map[string]string{}
	for _, address := range []string{"forgetful@example.org", "nobody-here@example.org"} {
		wc := newWebClient(t, app, "en")
		res := wc.post("/session/forgot", "/session/forgot", url.Values{"address": {address}})
		res.Body.Close()
		_, page := wc.get("/session/reset")
		answers[address] = res.Status + res.Header.Get("Location") + fmt.Sprint(strings.Contains(page, "on its way"))
	}
	if answers["forgetful@example.org"] != answers["nobody-here@example.org"] {
		t.Errorf("the answers differ for a known and an unknown address: %v", answers)
	}
}

func TestPasswordResetsWorkOnceAndEndEverySession(t *testing.T) {
	h, app := webTest(t)
	h.signUp(t, "resetter")
	usr := h.users["resetter"]
	_, manual, err := logicapi.Create(h.ctx, h.rt, usr, &logicapi.CreateInput{KeyName: "script"})
	if err != nil {
		t.Fatal(err)
	}
	elsewhere := newWebClient(t, app, "en")
	elsewhere.signIn("resetter", testPassword)

	expired := h.resetToken(t, "resetter", time.Now().UTC().Add(-2*time.Hour))
	if err = logicreset.Create(h.ctx, h.rt, &logicreset.CreateInput{
		Token: expired, NewPassword: "an expired passphrase", NewPasswordRepeat: "an expired passphrase",
	}, "192.0.2.120"); !errors.Is(err, errs.ErrPasswordResetTokenWrong) {
		t.Errorf("an expired token = %v, want err_password_reset_token_wrong", err)
	}

	token := h.resetToken(t, "resetter", time.Now().UTC())
	wc := newWebClient(t, app, "en")
	if _, page := wc.get("/session/reset?token=" + url.QueryEscape(token)); !strings.Contains(page, token) {
		t.Fatal("the reset page doesn't carry the token from the link")
	}
	res := wc.post("/session/reset?token="+url.QueryEscape(token), "/session/reset", url.Values{
		"token": {token}, "new_password": {"resetter"}, "new_password_repeat": {"resetter"},
	})
	if page := readBody(t, res); !strings.Contains(page, "list of common passwords") {
		t.Errorf("a reset to the username = %d without the message", res.StatusCode)
	}
	res = wc.post("/session/reset?token="+url.QueryEscape(token), "/session/reset", url.Values{
		"token": {token}, "new_password": {"a fresh reset passphrase"}, "new_password_repeat": {"a fresh reset passphrase"},
	})
	res.Body.Close()
	if res.StatusCode != 303 || !strings.HasSuffix(res.Header.Get("Location"), "session/signin") {
		t.Fatalf("the reset = %d to %q, want a redirect to the sign-in", res.StatusCode, res.Header.Get("Location"))
	}

	if status, _ := elsewhere.get("/account"); status == 200 {
		t.Error("a browser signed in before the reset is still signed in")
	}
	expectProblem(t, h.get(t, "/api/v1/account", manual), 401, "err_apikey_invalid")
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/session", "", map[string]any{
		"username": "resetter", "password": "a fresh reset passphrase",
	}), 201)

	if err = logicreset.Create(h.ctx, h.rt, &logicreset.CreateInput{
		Token: token, NewPassword: "a second reset passphrase", NewPasswordRepeat: "a second reset passphrase",
	}, "192.0.2.120"); !errors.Is(err, errs.ErrPasswordResetTokenWrong) {
		t.Errorf("a second use of the link = %v, want err_password_reset_token_wrong", err)
	}
}

func TestAddressChangesWaitForTheLink(t *testing.T) {
	h, app := webTest(t)
	h.signUp(t, "mover")

	wc := newWebClient(t, app, "en")
	wc.signIn("mover", testPassword)
	change := func(address, password string) {
		t.Helper()
		res := wc.post("/account/address", "/account/address/update", url.Values{
			"address": {address}, "current_password": {password},
		})
		res.Body.Close()
	}
	pending := func() string {
		t.Helper()
		usr, err := h.reloadUser("mover")
		if err != nil {
			t.Fatal(err)
		}
		if usr.Email != "mover@example.org" {
			t.Fatalf("the address changed to %q before the link was opened", usr.Email)
		}
		return usr.EmailUnconfirmed
	}

	change("mover@example.net", "not the password")
	if p := pending(); p != "" {
		t.Errorf("a wrong password started a change to %q", p)
	}
	change("vera@example.org", testPassword)
	if p := pending(); p != "" {
		t.Errorf("an address another account holds became pending: %q", p)
	}
	change("mover@example.net", testPassword)
	if p := pending(); p != "mover@example.net" {
		t.Fatalf("pending address = %q, want mover@example.net", p)
	}
	if acc := object(t, h.get(t, "/api/v1/account", h.keys["mover"]).JSON(t), "user"); acc["email_unconfirmed"] != "mover@example.net" {
		t.Errorf("the account view shows the pending address as %v", acc["email_unconfirmed"])
	}

	usr, err := h.reloadUser("mover")
	if err != nil {
		t.Fatal(err)
	}
	token := issueToken(t, h, usr, time.Now().UTC())
	changed, err := logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: token}, "notice")
	if err != nil || !changed {
		t.Fatalf("confirming the change = %v, %v", changed, err)
	}
	if usr, err = h.reloadUser("mover"); err != nil || usr.Email != "mover@example.net" || usr.EmailUnconfirmed != "" {
		t.Errorf("after the link the address is %q, pending %q: %v", usr.Email, usr.EmailUnconfirmed, err)
	}
	if _, err = logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: token}, "notice"); !errors.Is(err, errs.ErrEmailConfirmationTokenWrong) {
		t.Errorf("a second use of the link = %v", err)
	}
}

func TestAddressChangesKeepTheKindOfAddress(t *testing.T) {
	h := apiTest(t)
	if err := logicauth.Update(h.ctx, h.rt, uuid.NullUUID{}, &logicauth.UpdateInput{AddressType: int(setting.EmailAndJID)}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := logicauth.Update(h.ctx, h.rt, uuid.NullUUID{}, &logicauth.UpdateInput{AddressType: int(setting.EmailOnly)}); err != nil {
			t.Error(err)
		}
	})
	h.signUp(t, "jidmover")

	expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/address", h.keys["jidmover"], map[string]any{
		"address": "JidMover@xmpp.example", "address_is_jid": true, "current_password": testPassword,
	}), 204)
	usr, err := h.reloadUser("jidmover")
	if err != nil {
		t.Fatal(err)
	}
	if usr.EmailIsJID || !usr.EmailUnconfirmedIsJID || usr.EmailUnconfirmed != "jidmover@xmpp.example" {
		t.Fatalf("pending = %q (jid %v), current jid %v", usr.EmailUnconfirmed, usr.EmailUnconfirmedIsJID, usr.EmailIsJID)
	}

	token := issueToken(t, h, usr, time.Now().UTC())
	if _, err = logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: token}, "notice"); err != nil {
		t.Fatal(err)
	}
	if usr, err = h.reloadUser("jidmover"); err != nil || !usr.EmailIsJID || usr.Email != "jidmover@xmpp.example" {
		t.Errorf("after the link the address is %q, jid %v: %v", usr.Email, usr.EmailIsJID, err)
	}
}

func TestStaleAddressChangesAreCleared(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "staller")
	if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET email_unconfirmed = 'staller@example.net',
		email_confirmation_token = 'x', email_confirmation_sent_at = (NOW() AT TIME ZONE 'UTC') - interval '25 hours'
		WHERE username = 'staller'`); err != nil {
		t.Fatal(err)
	}
	if err := logicsession.CleanupPendingSignups(h.ctx, h.rt); err != nil {
		t.Fatal(err)
	}
	usr, err := h.reloadUser("staller")
	if err != nil {
		t.Fatal(err)
	}
	if usr.EmailUnconfirmed != "" || usr.EmailConfirmationToken != "" || usr.Email != "staller@example.org" {
		t.Errorf("after the cleanup the change is %q with token %q, address %q", usr.EmailUnconfirmed, usr.EmailConfirmationToken, usr.Email)
	}
}

var recoveryCodeItem = regexp.MustCompile(`<li><code>([a-z2-7]{4}-[a-z2-7]{4}-[a-z2-7]{4}-[a-z2-7]{4})</code></li>`)

func TestRecoveryCodesSignInOnceOnTheWeb(t *testing.T) {
	h, app := webTest(t)
	h.signUp(t, "recoverer")

	wc := newWebClient(t, app, "en")
	wc.signIn("recoverer", testPassword)
	_, page := wc.get("/account/twofactor")
	match := regexp.MustCompile(`id="otp_secret"[^>]*value="([A-Z2-7]+)"`).FindStringSubmatch(page)
	if match == nil {
		t.Fatal("the enrollment page shows no secret")
	}
	code, err := totp.GenerateCode(match[1], time.Now())
	if err != nil {
		t.Fatal(err)
	}
	page = readBody(t, wc.post("/account/twofactor", "/account/twofactor/enable", url.Values{"otp_code": {code}}))
	codes := recoveryCodeItem.FindAllStringSubmatch(page, -1)
	if len(codes) != 10 {
		t.Fatalf("the enrollment showed %d recovery codes, want 10", len(codes))
	}
	if _, again := wc.get("/account/twofactor"); recoveryCodeItem.MatchString(again) || !strings.Contains(again, "Recovery codes left: 10") {
		t.Error("the codes are shown again, or the page doesn't count ten")
	}

	use := func(recovery string) int {
		t.Helper()
		other := newWebClient(t, app, "en")
		other.signIn("recoverer", testPassword)
		res := other.post("/session/twofactor", "/session/twofactor", url.Values{"recovery_code": {recovery}})
		res.Body.Close()
		status, _ := other.get("/account")
		return status
	}
	if status := use(strings.ToUpper(codes[0][1])); status != 200 {
		t.Fatalf("a recovery code didn't sign in: %d", status)
	}
	if status := use(codes[0][1]); status == 200 {
		t.Error("a recovery code signed in twice")
	}
}

func TestAdminsResetTwoFactorAuthentication(t *testing.T) {
	h, app := webTest(t)
	target, _ := h.otpUser(t, "lostphone")
	if err := gh.Repositories(h.rt).User.ReplaceRecoveryCodes(h.ctx, target.ID, []string{user.HashRecoveryCode("aaaa-bbbb-cccc-dddd")}); err != nil {
		t.Fatal(err)
	}

	expectProblem(t, h.do(t, http.MethodDelete, "/api/v1/admin/users/"+h.users["admin"].ID.String()+"/twofactor", h.keys["admin"], nil), 422, "err_admin_self")
	expectProblem(t, h.do(t, http.MethodDelete, "/api/v1/admin/users/"+target.ID.String()+"/twofactor", h.keys["vera"], nil), 403, "err_forbidden")

	expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/admin/users/"+target.ID.String()+"/twofactor", h.keys["admin"], nil), 204)
	usr, err := h.reloadUser("lostphone")
	if err != nil || usr.OTPEnabled {
		t.Fatalf("two-factor authentication is still on: %v", err)
	}
	if n, cerr := gh.Repositories(h.rt).User.CountRecoveryCodes(h.ctx, target.ID); cerr != nil || n != 0 {
		t.Errorf("%d recovery codes are left: %v", n, cerr)
	}
	if n := h.adminRows(t, "admin_twofactor_reset", "lostphone", ""); n != 1 {
		t.Errorf("the reset left %d log rows, want 1", n)
	}
	expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/admin/users/"+target.ID.String()+"/twofactor", h.keys["admin"], nil), 204)
	if n := h.adminRows(t, "admin_twofactor_reset", "lostphone", ""); n != 1 {
		t.Errorf("a reset of an account without two-factor authentication was logged: %d rows", n)
	}

	second, _ := h.otpUser(t, "lostphone2")
	admin := newWebClient(t, app, "en")
	admin.signIn("admin", testPassword)
	res := admin.post("/admin/users", "/admin/users/twofactor", url.Values{"id": {second.ID.String()}})
	res.Body.Close()
	if usr, err = h.reloadUser("lostphone2"); err != nil || usr.OTPEnabled {
		t.Errorf("the web reset left two-factor authentication on: %v", err)
	}
}

func TestCredentialChangesDropAPendingAddressChange(t *testing.T) {
	h := apiTest(t)

	for _, step := range []struct {
		name   string
		change func(t *testing.T, name string)
	}{
		{"password", func(t *testing.T, name string) {
			expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/password", h.keys[name], map[string]any{
				"current_password": testPassword, "new_password": "a moved passphrase", "new_password_repeat": "a moved passphrase",
			}), 204)
		}},
		{"reset", func(t *testing.T, name string) {
			token := h.resetToken(t, name, time.Now().UTC())
			if err := logicreset.Create(h.ctx, h.rt, &logicreset.CreateInput{
				Token: token, NewPassword: "a reset passphrase", NewPasswordRepeat: "a reset passphrase",
			}, "192.0.2.120"); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(step.name, func(t *testing.T) {
			name := "dropped" + step.name
			h.signUp(t, name)
			expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/address", h.keys[name], map[string]any{
				"address": name + "@intruder.example", "current_password": testPassword,
			}), 204)
			usr, err := h.reloadUser(name)
			if err != nil || usr.EmailUnconfirmed == "" {
				t.Fatalf("the change didn't start: %v", err)
			}
			token := issueToken(t, h, usr, time.Now().UTC())

			step.change(t, name)

			if usr, err = h.reloadUser(name); err != nil || usr.EmailUnconfirmed != "" {
				t.Errorf("the pending change survived the %s change: %q, %v", step.name, usr.EmailUnconfirmed, err)
			}
			if changed, cerr := logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: token}, "notice"); changed || !errors.Is(cerr, errs.ErrEmailConfirmationTokenWrong) {
				t.Errorf("the change link still works after the %s change: %v, %v", step.name, changed, cerr)
			}
		})
	}
}

func TestAnAddressChangeEndsTheResetToken(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "leaver")

	reset := h.resetToken(t, "leaver", time.Now().UTC())
	expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/address", h.keys["leaver"], map[string]any{
		"address": "leaver@example.net", "current_password": testPassword,
	}), 204)
	usr, err := h.reloadUser("leaver")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: issueToken(t, h, usr, time.Now().UTC())}, "notice"); err != nil {
		t.Fatal(err)
	}
	if err = logicreset.Create(h.ctx, h.rt, &logicreset.CreateInput{
		Token: reset, NewPassword: "an old mailbox passphrase", NewPasswordRepeat: "an old mailbox passphrase",
	}, "192.0.2.120"); !errors.Is(err, errs.ErrPasswordResetTokenWrong) {
		t.Errorf("a reset link from before the address change = %v, want err_password_reset_token_wrong", err)
	}
}

func TestAddressChangesNeedTheSecondFactor(t *testing.T) {
	h := apiTest(t)
	usr, secret := h.otpUser(t, "factormover")
	_, key, err := logicapi.Create(h.ctx, h.rt, usr, &logicapi.CreateInput{KeyName: "factor"})
	if err != nil {
		t.Fatal(err)
	}

	expectProblem(t, h.do(t, http.MethodPut, "/api/v1/account/address", key, map[string]any{
		"address": "factormover@example.net", "current_password": testPassword,
	}), 422, "err_otp_code_wrong")
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	expectStatus(t, h.do(t, http.MethodPut, "/api/v1/account/address", key, map[string]any{
		"address": "factormover@example.net", "current_password": testPassword, "otp_code": code,
	}), 204)
}

func TestTwoFactorResetsClearTheBrake(t *testing.T) {
	h := apiTest(t)
	counted := func(id uuid.UUID) int64 {
		t.Helper()
		n, err := gh.Throttle(h.rt).Count(h.ctx, "otp:"+id.String())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	for _, name := range []string{"brakedadmin", "brakedself"} {
		usr, _ := h.otpUser(t, name)
		for range 3 {
			expectProblem(t, h.do(t, http.MethodPost, "/api/v1/session", "", map[string]any{
				"username": name, "password": testPassword, "otp_code": "000000",
			}), 401, "err_otp_code_wrong")
		}
		if n := counted(usr.ID); n == 0 {
			t.Fatalf("the wrong codes of %s weren't counted", name)
		}

		if name == "brakedadmin" {
			expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/admin/users/"+usr.ID.String()+"/twofactor", h.keys["admin"], nil), 204)
		} else {
			expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/account/twofactor", signInKey(t, h, name, usr), map[string]any{
				"current_password": testPassword,
			}), 204)
		}
		if n := counted(usr.ID); n != 0 {
			t.Errorf("%d wrong codes of %s are still counted after the reset", n, name)
		}
	}
}

func signInKey(t *testing.T, h *apiHarness, name string, usr *user.User) string {
	t.Helper()
	_, key, err := logicapi.Create(h.ctx, h.rt, usr, &logicapi.CreateInput{KeyName: name})
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestBackgroundTasksSurviveAPanic(t *testing.T) {
	h := apiTest(t)

	started := make(chan struct{})
	webhelpers.Background(h.rt, "test", func(ctx context.Context) error {
		close(started)
		panic("a task that fails badly")
	})
	<-started
	time.Sleep(100 * time.Millisecond)
}
