package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/github"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func oauthIdentity(email string, nick string) logicsession.OAuthIdentity {
	return logicsession.OAuthIdentity{Provider: "github", Email: email, NickName: nick, Verified: true}
}

func TestOAuthLinksOnlyConfirmedAccountsInGoodStanding(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "oauthmember")
	db := database.From(h.rt)

	usr, err := logicsession.OAuthSignIn(h.ctx, h.rt, oauthIdentity("OAuthMember@example.org", "whatever"), "en")
	if err != nil || usr.ID != h.users["oauthmember"].ID {
		t.Fatalf("a verified address of a confirmed member = %v, %v", usr, err)
	}

	if _, err = db.Exec(h.ctx, `UPDATE users SET banned_at = NOW() WHERE id = $1`, h.users["oauthmember"].ID); err != nil {
		t.Fatal(err)
	}
	if _, err = logicsession.OAuthSignIn(h.ctx, h.rt, oauthIdentity("oauthmember@example.org", "x"), "en"); !errors.Is(err, errs.ErrAccountBanned) {
		t.Errorf("the address of a banned member = %v", err)
	}

	squatter := signUpPending(t, h, "squatter", "owner@example.org")
	owner, err := logicsession.OAuthSignIn(h.ctx, h.rt, oauthIdentity("owner@example.org", "Owner"), "en")
	if err != nil {
		t.Fatal(err)
	}
	if owner.ID == squatter.ID || owner.Username != "Owner" || !owner.IsConfirmed() || owner.Email != "owner@example.org" {
		t.Errorf("the address of a pending signup gave %+v", owner)
	}

	unverified := oauthIdentity("someone@example.org", "x")
	unverified.Verified = false
	if _, err = logicsession.OAuthSignIn(h.ctx, h.rt, unverified, "en"); !errors.Is(err, errs.ErrOAuthEmailUnverified) {
		t.Errorf("an unverified address = %v", err)
	}
	if _, err = logicsession.OAuthSignIn(h.ctx, h.rt, oauthIdentity("", "x"), "en"); !errors.Is(err, errs.ErrOAuthNoEmail) {
		t.Errorf("no address = %v", err)
	}

	reserved, err := logicsession.OAuthSignIn(h.ctx, h.rt, oauthIdentity("admin-at-github@example.org", "sysop"), "en")
	if err != nil || reserved.Username == "sysop" {
		t.Errorf("a reserved nickname gave %v, %v", reserved, err)
	}
	repo := gh.Repositories(h.rt).Setting
	system, err := settingRepo.GetByID[setting.System](h.ctx, repo, "system")
	if err != nil {
		t.Fatal(err)
	}
	originalName := system.JSONValue.Name
	t.Cleanup(func() {
		system.JSONValue.Name = originalName
		if err := settingRepo.Update(h.ctx, repo, system); err != nil {
			t.Error(err)
		}
	})
	system.JSONValue.Name = "Telnet Lounge"
	if err = settingRepo.Update(h.ctx, repo, system); err != nil {
		t.Fatal(err)
	}
	named, err := logicsession.OAuthSignIn(h.ctx, h.rt, oauthIdentity("board-name@example.org", "TelnetLounge"), "en")
	if err != nil || strings.EqualFold(named.Username, "telnetlounge") {
		t.Errorf("the board's name as nickname gave %v, %v", named, err)
	}
}

func TestOAuthCreatesNoEmailAccountOnABoardOfJIDs(t *testing.T) {
	h := apiTest(t)
	repo := gh.Repositories(h.rt).Setting
	stored, err := settingRepo.GetByID[setting.Auth](h.ctx, repo, "auth")
	if err != nil {
		t.Fatal(err)
	}
	original := stored.JSONValue
	t.Cleanup(func() {
		stored.JSONValue = original
		if err := settingRepo.Update(h.ctx, repo, stored); err != nil {
			t.Error(err)
		}
	})
	stored.JSONValue.AddressType = setting.JID
	if err = settingRepo.Update(h.ctx, repo, stored); err != nil {
		t.Fatal(err)
	}

	if _, err = logicsession.OAuthSignIn(h.ctx, h.rt, oauthIdentity("jidboard@example.org", "x"), "en"); !errors.Is(err, errs.ErrOAuthAddressNotAllowed) {
		t.Errorf("a new email account on a board of JIDs = %v", err)
	}
}

func TestOAuthVerificationByProvider(t *testing.T) {
	for _, c := range []struct {
		provider string
		raw      map[string]any
		want     bool
	}{
		{"google", map[string]any{"email_verified": true}, true},
		{"google", map[string]any{"verified_email": "true"}, true},
		{"google", map[string]any{"email_verified": false}, false},
		{"facebook", nil, false},
		{"slack", nil, false},
		{"reddit", nil, false},
	} {
		if got, err := logicsession.OAuthEmailVerified(context.Background(), c.provider, "member@example.org", "", c.raw); err != nil || got != c.want {
			t.Errorf("%s %v = %v, %v", c.provider, c.raw, got, err)
		}
	}
}

func TestOAuthBeginIgnoresAStateFromTheRequest(t *testing.T) {
	_, app := webTest(t)
	goth.UseProviders(github.New("test-client", "test-secret", "http://localhost/session/github/callback"))
	t.Cleanup(goth.ClearProviders)

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/session/github?state=chosen-by-someone-else&provider=google", nil))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil || location.Host != "github.com" {
		t.Fatalf("the begin handler redirected to %q (%d)", res.Header.Get("Location"), res.StatusCode)
	}
	if state := location.Query().Get("state"); state == "" || state == "chosen-by-someone-else" {
		t.Errorf("the provider got the state %q", state)
	}
}
