package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	redisstorage "github.com/gofiber/storage/redis/v3"
	"xn--gckvb8fzb.com/glides/services/database"
	webredis "xn--gckvb8fzb.com/hyperuplink/services/redisstorage"
)

func (h *apiHarness) redisKeys(t *testing.T) int64 {
	t.Helper()

	storage, err := webredis.New(h.rt.Config())
	if err != nil {
		t.Fatal(err)
	}
	conn := storage.(*redisstorage.Storage).Conn()
	size, err := conn.DBSize(context.Background()).Result()
	if err != nil {
		t.Fatal(err)
	}

	return size
}

func TestWebGuestPageViewsStoreNoSession(t *testing.T) {
	h, app := webTest(t)

	topic := h.topics["help"]
	before := h.redisKeys(t)
	for _, p := range []string{
		"/",
		"/_support",
		"/_support/help",
		"/_support/help/" + topic.Slug,
		"/~vera",
		"/docs/manual/",
		"/static/css/hyperuplink.css",
		"/",
		"/_support/help",
		"/static/css/reset.css",
	} {
		if status, _ := h.webGet(t, app, p); status != 200 {
			t.Errorf("GET %s = %d", p, status)
		}
	}
	if after := h.redisKeys(t); after != before {
		t.Errorf("ten cookieless page views stored %d Redis keys", after-before)
	}

	before = h.redisKeys(t)
	for i := range 10 {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: "__hyperuplink_session", Value: fmt.Sprintf("forged-%d-%d", i, time.Now().UnixNano())})
		res, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Errorf("GET / with an unknown session cookie = %d", res.StatusCode)
		}
	}
	if after := h.redisKeys(t); after != before {
		t.Errorf("ten page views with unknown session cookies stored %d Redis keys", after-before)
	}

	before = h.redisKeys(t)
	for range 10 {
		req := httptest.NewRequest(http.MethodPost, "/session/signin", strings.NewReader("username=vera&password=x"))
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationForm)
		res, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("a cookieless sign-in post = %d, want 403", res.StatusCode)
		}
	}
	if after := h.redisKeys(t); after != before {
		t.Errorf("ten cookieless posts stored %d Redis keys", after-before)
	}

	wc := newWebClient(t, app, "en")
	if status, _ := wc.get("/session/signin"); status != 200 {
		t.Fatalf("sign-in page = %d", status)
	}
	if wc.cookies["__hyperuplink_session"] == "" {
		t.Error("the sign-in page set no session, which its form's token needs")
	}

	res := wc.do(http.MethodPost, "/session/signin", url.Values{
		"username": {"vera"},
		"password": {testPassword},
	})
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("a sign-in without a CSRF token = %d, want 403", res.StatusCode)
	}
}

func TestWebSignInStartsANewSession(t *testing.T) {
	_, app := webTest(t)

	wc := newWebClient(t, app, "en")
	if status, _ := wc.get("/session/signin"); status != 200 {
		t.Fatalf("sign-in page = %d", status)
	}
	anonymous := wc.cookies["__hyperuplink_session"]

	wc.signIn("vera", testPassword)
	if signedIn := wc.cookies["__hyperuplink_session"]; signedIn == "" || signedIn == anonymous {
		t.Errorf("the sign-in kept the session id %q", anonymous)
	}
}

func TestWebSignOutNeedsAPostWithAToken(t *testing.T) {
	_, app := webTest(t)

	wc := newWebClient(t, app, "en")
	wc.signIn("vera", testPassword)

	res := wc.do(http.MethodGet, "/session/signout", nil)
	res.Body.Close()
	if status, _ := wc.get("/account"); status != 200 {
		t.Fatalf("GET /session/signout ended the session: /account = %d", status)
	}

	res = wc.do(http.MethodPost, "/session/signout", url.Values{})
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("a sign-out without a CSRF token = %d, want 403", res.StatusCode)
	}

	res = wc.post("/account", "/session/signout", url.Values{})
	res.Body.Close()
	if status, _ := wc.get("/account"); status == 200 {
		t.Error("the sign-out form didn't end the session")
	}
}

func TestWebRequestsOfAnyMethodWithoutACookieStoreNoSession(t *testing.T) {
	h, app := webTest(t)

	before := h.redisKeys(t)
	for _, path := range []string{"/", "/session/signin"} {
		for _, method := range []string{
			http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
			http.MethodOptions, http.MethodTrace, "QUERY", "PROPFIND",
		} {
			res, err := app.Test(httptest.NewRequest(method, path, nil),
				fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode < 400 {
				t.Errorf("%s %s without a cookie = %d", method, path, res.StatusCode)
			}
			for _, cookie := range res.Cookies() {
				if cookie.Name == "__hyperuplink_session" {
					t.Errorf("%s %s without a cookie set a session cookie", method, path)
				}
			}
		}
	}
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		res, err := app.Test(httptest.NewRequest(method, "/", nil),
			fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Errorf("%s / = %d", method, res.StatusCode)
		}
	}
	if after := h.redisKeys(t); after != before {
		t.Errorf("cookieless requests of other methods stored %d Redis keys", after-before)
	}
}

func TestWebAVanishedUsersBrowserCanSignInAgain(t *testing.T) {
	h, app := webTest(t)

	h.signUp(t, "vanishing")
	wc := newWebClient(t, app, "en")
	wc.signIn("vanishing", testPassword)
	if _, err := database.From(h.rt).Exec(h.ctx,
		`UPDATE users SET banned_at = NOW() WHERE username = 'vanishing'`); err != nil {
		t.Fatal(err)
	}

	res := wc.post("/session/signin", "/session/signin", url.Values{
		"username": {"vera"},
		"password": {testPassword},
	})
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Errorf("signing in from the browser of a banned account = %d, want the redirect of a sign-in", res.StatusCode)
	}
}
