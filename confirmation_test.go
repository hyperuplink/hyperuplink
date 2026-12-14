package main

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicapi "xn--gckvb8fzb.com/hyperuplink/logic/root/account/api"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	logicconfirm "xn--gckvb8fzb.com/hyperuplink/logic/root/session/confirm"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (wc *webClient) post(page string, action string, form url.Values) *http.Response {
	wc.t.Helper()

	status, body := wc.get(page)
	if status != 200 {
		wc.t.Fatalf("GET %s = %d", page, status)
	}
	token := csrfField.FindStringSubmatch(body)
	if token == nil {
		wc.t.Fatalf("%s has no CSRF token", page)
	}
	form.Set("_csrf", token[1])

	return wc.do(http.MethodPost, action, form)
}

func signUpPending(t *testing.T, h *apiHarness, name string, address string) *user.User {
	t.Helper()

	usr, err := logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
		Username:       name,
		Email:          address,
		Password:       testPassword,
		PasswordRepeat: testPassword,
	}, logicsession.SignUpOptions{})
	if err != nil {
		t.Fatalf("sign up %s: %v", name, err)
	}

	return usr
}

func issueToken(t *testing.T, h *apiHarness, usr *user.User, at time.Time) string {
	t.Helper()

	token, err := usr.NewEmailConfirmationToken(at)
	if err != nil {
		t.Fatal(err)
	}
	if err = gh.Repositories(h.rt).User.SetEmailConfirmation(h.ctx, usr); err != nil {
		t.Fatal(err)
	}

	return token
}

func TestWebResendNeverSignsIn(t *testing.T) {
	_, app := webTest(t)

	wc := newWebClient(t, app, "en")
	res := wc.post("/session/confirm/resend", "/session/confirm/resend", url.Values{
		"address": {"admin@example.org"},
	})
	res.Body.Close()
	if res.StatusCode != 302 && res.StatusCode != 303 {
		t.Fatalf("resend = %d, want a redirect", res.StatusCode)
	}

	status, body := wc.get("/account")
	if status == 200 && strings.Contains(body, `class="username">admin<`) {
		t.Fatal("the resend form signed the guest in as admin")
	}
	if status != 302 && status != 303 {
		t.Errorf("GET /account after the resend = %d, want the redirect of a guest", status)
	}
}

func TestResendIssuesATokenOnlyForPendingAccounts(t *testing.T) {
	h := apiTest(t)

	pending := signUpPending(t, h, "resender", "resender@example.org")
	if pending.EmailConfirmationToken != "" {
		t.Fatal("signup stored a token before any message was sent")
	}

	in := &logicconfirm.ResendInput{Address: "Resender@Example.org"}
	if err := logicconfirm.Resend(h.ctx, h.rt, in, "subject", "session/confirm"); err != nil {
		t.Fatalf("resend: %v", err)
	}
	usr, err := h.reloadUser("resender")
	if err != nil {
		t.Fatal(err)
	}
	if len(usr.EmailConfirmationToken) != 64 || !usr.EmailConfirmationSentAt.Valid {
		t.Fatalf("the pending account got no hashed token: %q", usr.EmailConfirmationToken)
	}
	first := usr.EmailConfirmationToken

	if err = logicconfirm.Resend(h.ctx, h.rt, in, "subject", "session/confirm"); err != nil {
		t.Fatalf("second resend: %v", err)
	}
	if usr, err = h.reloadUser("resender"); err != nil {
		t.Fatal(err)
	}
	if usr.EmailConfirmationToken != first {
		t.Error("a second resend within the interval issued a new token")
	}

	if err = logicconfirm.Resend(h.ctx, h.rt, &logicconfirm.ResendInput{Address: "vera@example.org"}, "subject", "session/confirm"); err != nil {
		t.Fatalf("resend for a confirmed account: %v", err)
	}
	if vera, verr := h.reloadUser("vera"); verr != nil || vera.EmailConfirmationToken != "" {
		t.Errorf("the resend touched a confirmed account: %v", verr)
	}

	if err = logicconfirm.Resend(h.ctx, h.rt, &logicconfirm.ResendInput{Address: "nobody@example.org"}, "subject", "session/confirm"); err != nil {
		t.Errorf("an unknown address got an answer of its own: %v", err)
	}
}

func TestConfirmationTokenWorksOnceAndExpires(t *testing.T) {
	h := apiTest(t)

	usr := signUpPending(t, h, "confirmer", "confirmer@example.org")
	token := issueToken(t, h, usr, time.Now().UTC())

	if _, err := logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: token}, "notice"); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	confirmed, err := h.reloadUser("confirmer")
	if err != nil {
		t.Fatal(err)
	}
	if !confirmed.IsConfirmed() || confirmed.Email != "confirmer@example.org" ||
		confirmed.EmailUnconfirmed != "" || confirmed.EmailConfirmationToken != "" {
		t.Fatalf("the account isn't confirmed: email %q, pending %q", confirmed.Email, confirmed.EmailUnconfirmed)
	}

	if _, err = logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: token}, "notice"); !errors.Is(err, errs.ErrEmailConfirmationTokenWrong) {
		t.Errorf("a second use of the token = %v, want %v", err, errs.ErrEmailConfirmationTokenWrong)
	}

	late := signUpPending(t, h, "latecomer", "latecomer@example.org")
	expired := issueToken(t, h, late, time.Now().UTC().Add(-user.ConfirmationTokenTTL-time.Minute))
	if _, err = logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: expired}, "notice"); !errors.Is(err, errs.ErrEmailConfirmationTokenWrong) {
		t.Errorf("an expired token = %v, want %v", err, errs.ErrEmailConfirmationTokenWrong)
	}
}

func TestWebConfirmationDoesNotSignIn(t *testing.T) {
	h, app := webTest(t)

	usr := signUpPending(t, h, "webconfirm", "webconfirm@example.org")
	token := issueToken(t, h, usr, time.Now().UTC())

	wc := newWebClient(t, app, "en")
	res := wc.post("/session/confirm?token="+url.QueryEscape(token), "/session/confirm", url.Values{
		"token": {token},
	})
	res.Body.Close()
	if res.StatusCode != 302 && res.StatusCode != 303 {
		t.Fatalf("confirm = %d, want a redirect", res.StatusCode)
	}
	if location := res.Header.Get("Location"); !strings.Contains(location, "session/signin") {
		t.Errorf("confirm redirects to %q, want the sign-in page", location)
	}

	if status, _ := wc.get("/account"); status != 302 && status != 303 {
		t.Errorf("GET /account after confirming = %d, want the redirect of a guest", status)
	}

	confirmed, err := h.reloadUser("webconfirm")
	if err != nil || !confirmed.IsConfirmed() {
		t.Errorf("the web confirmation didn't confirm the account: %v", err)
	}
}

func TestWebConfirmPageEscapesTheToken(t *testing.T) {
	_, app := webTest(t)

	wc := newWebClient(t, app, "en")
	status, body := wc.get("/session/confirm?token=" + url.QueryEscape(`"><script>alert(1)</script>`))
	if status != 200 {
		t.Fatalf("confirm page = %d", status)
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Error("the confirmation page reflects the token unescaped")
	}
}

func TestSignInRejectsUnconfirmedAccounts(t *testing.T) {
	h := apiTest(t)

	signUpPending(t, h, "unconfirmed", "unconfirmed@example.org")

	if _, err := logicsession.CheckPassword(h.ctx, h.rt, "unconfirmed", testPassword, "192.0.2.61"); !errors.Is(err, errs.ErrAccountUnconfirmed) {
		t.Errorf("CheckPassword = %v, want %v", err, errs.ErrAccountUnconfirmed)
	}

	res := h.do(t, http.MethodPost, "/api/v1/session", "", map[string]any{
		"username": "unconfirmed",
		"password": testPassword,
		"name":     "test",
	})
	expectProblem(t, res, 403, "err_account_unconfirmed")

	if _, err := logicsession.CheckPassword(h.ctx, h.rt, "unconfirmed", "wrong-password", "192.0.2.61"); !errors.Is(err, errs.ErrUsernamePasswordWrong) {
		t.Errorf("a wrong password for an unconfirmed account = %v, want %v", err, errs.ErrUsernamePasswordWrong)
	}
}

func TestSignUpNeverGrantsTheAdministratorRole(t *testing.T) {
	h := apiTest(t)

	raw, err := os.ReadFile(filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(t.TempDir(), "promote.toml")
	promoted := strings.Replace(string(raw), "[Users]\n", "[Users]\nPromoteAdmin = [\"boss@example.org\"]\n", 1)
	if err = os.WriteFile(cfg, []byte(promoted), 0o600); err != nil {
		t.Fatal(err)
	}
	rt, err := newRuntime("file://" + cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(rt); err != nil {
		t.Fatal(err)
	}
	if err = rt.Startup(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rt.Shutdown() })

	for i, address := range []string{"boss@example.org", "Boss@Example.org"} {
		usr, serr := logicsession.SignUp(h.ctx, rt, &logicsession.SignUpInput{
			Username:       []string{"boss", "bigboss"}[i],
			Email:          address,
			Password:       testPassword,
			PasswordRepeat: testPassword,
		}, logicsession.SignUpOptions{Activate: true})
		if i == 1 {
			var fe *logicsession.FieldError
			if !errors.As(serr, &fe) || fe.Field != "email" {
				t.Errorf("a capitalization of a taken address = %v, want a field error on email", serr)
			}
			continue
		}
		if serr != nil {
			t.Fatalf("sign up %s: %v", address, serr)
		}
		if usr.Role != user.UserRole {
			t.Errorf("signing up with %s gave the role %q", address, usr.Role)
		}
	}
}

func TestAdminConfirmMovesThePendingAddress(t *testing.T) {
	h := apiTest(t)

	usr := signUpPending(t, h, "adminconfirmed", "adminconfirmed@example.org")
	if err := logicusers.Confirm(h.ctx, h.rt, h.users["admin"].ID, &logicusers.UserInput{ID: usr.ID.String()}); err != nil {
		t.Fatal(err)
	}

	confirmed, err := h.reloadUser("adminconfirmed")
	if err != nil {
		t.Fatal(err)
	}
	if !confirmed.IsConfirmed() || confirmed.Email != "adminconfirmed@example.org" || confirmed.EmailUnconfirmed != "" {
		t.Errorf("after the admin's confirm: email %q, pending %q, confirmed %v",
			confirmed.Email, confirmed.EmailUnconfirmed, confirmed.IsConfirmed())
	}
}

func TestCleanupDeletesOnlyUnreferencedStalePendingSignups(t *testing.T) {
	h := apiTest(t)

	stale := signUpPending(t, h, "stalesignup", "stalesignup@example.org")
	issueToken(t, h, stale, time.Now().UTC().Add(-logicsession.PendingSignupLifetime-time.Hour))
	fresh := signUpPending(t, h, "freshsignup", "freshsignup@example.org")
	issueToken(t, h, fresh, time.Now().UTC())

	staleAdmin, err := logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
		Username:       "staleadmin",
		Email:          "staleadmin@example.org",
		Password:       testPassword,
		PasswordRepeat: testPassword,
	}, logicsession.SignUpOptions{Role: user.AdminRole})
	if err != nil {
		t.Fatal(err)
	}
	issueToken(t, h, staleAdmin, time.Now().UTC().Add(-logicsession.PendingSignupLifetime-time.Hour))

	staleKeeper := signUpPending(t, h, "stalekeeper", "stalekeeper@example.org")
	issueToken(t, h, staleKeeper, time.Now().UTC().Add(-logicsession.PendingSignupLifetime-time.Hour))
	if _, _, err = logicapi.Create(h.ctx, h.rt, staleKeeper, &logicapi.CreateInput{KeyName: "kept"}); err != nil {
		t.Fatal(err)
	}

	if err = logicsession.CleanupPendingSignups(h.ctx, h.rt); err != nil {
		t.Fatal(err)
	}

	withDeleted := common.QueryOptions{WithBanned: true, WithDeleted: true, Limit: 1}
	if _, err = gh.Repositories(h.rt).User.GetByUsername(h.ctx, "stalesignup", withDeleted); !errors.Is(err, errs.ErrNoRows) {
		t.Errorf("the stale pending signup is still in the table: %v", err)
	}
	for _, kept := range []string{"freshsignup", "staleadmin", "stalekeeper", "vera"} {
		if _, err = h.reloadUser(kept); err != nil {
			t.Errorf("the cleanup removed %s: %v", kept, err)
		}
	}
}

func TestConfirmationTokensAreIssuedOnce(t *testing.T) {
	h := apiTest(t)

	usr := signUpPending(t, h, "racer", "racer@example.org")
	now := time.Now().UTC()

	var wg sync.WaitGroup
	var issued atomic.Int32
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := gh.Repositories(h.rt).User.IssueConfirmationToken(h.ctx,
				usr.ID, user.HashToken(strconv.Itoa(i)), now, now.Add(-logicconfirm.ResendInterval))
			if err != nil {
				t.Error(err)
			}
			if ok {
				issued.Add(1)
			}
		}()
	}
	wg.Wait()
	if issued.Load() != 1 {
		t.Errorf("20 concurrent issues gave %d tokens, want 1", issued.Load())
	}

	token := issueToken(t, h, usr, time.Now().UTC())
	if _, err := logicconfirm.Create(h.ctx, h.rt, &logicconfirm.CreateInput{Token: token}, "notice"); err != nil {
		t.Fatal(err)
	}
	later := time.Now().UTC().Add(time.Hour)
	if ok, err := gh.Repositories(h.rt).User.IssueConfirmationToken(h.ctx, usr.ID, "x", later, later); err != nil || ok {
		t.Errorf("a token was issued for a confirmed account: %v, %v", ok, err)
	}
	if confirmed, err := h.reloadUser("racer"); err != nil || !confirmed.IsConfirmed() {
		t.Errorf("issuing a token undid the confirmation: %v", err)
	}
}

func TestAddressLookupIgnoresCase(t *testing.T) {
	h := apiTest(t)

	usr, err := gh.Repositories(h.rt).User.GetByEmail(h.ctx, "VERA@Example.org", queryOne())
	if err != nil || usr.Username != "vera" {
		t.Errorf("looking up vera's address in capitals = %v", err)
	}
}

func TestPendingAccountsHaveNoConfirmedAddress(t *testing.T) {
	h := apiTest(t)

	signUpPending(t, h, "silentreader", "silentreader@example.org")

	count, err := database.Value[int64](h.ctx, database.From(h.rt),
		`SELECT COUNT(*) FROM users
		WHERE username = 'silentreader' AND email = ''
		AND email_unconfirmed = 'silentreader@example.org'`,
	)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("the pending account's address isn't kept apart from email: %d rows", count)
	}
}
