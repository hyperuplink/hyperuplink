package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/web"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
)

func (h *apiHarness) limitedWebApp(t *testing.T, mutate func(*gh.ServerConfig)) *fiber.App {
	t.Helper()

	cfg, err := gh.WebConfigFrom(h.rt.Config())
	if err != nil {
		t.Fatal(err)
	}
	cfg.RateLimitAuth, cfg.RateLimitPost, cfg.RateLimitSearch, cfg.RateLimitSignup = 2, 2, 2, 2
	if mutate != nil {
		mutate(&cfg)
	}

	srv, err := web.New(h.rt, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = srv.Startup(); err != nil {
		t.Fatal(err)
	}

	return srv.App()
}

func expectLimited(t *testing.T, res *http.Response, what string) {
	t.Helper()

	res.Body.Close()
	if res.StatusCode != 303 || res.Header.Get(fiber.HeaderRetryAfter) == "" {
		t.Errorf("%s past its limit = %d, Retry-After %q, want 303 with Retry-After",
			what, res.StatusCode, res.Header.Get(fiber.HeaderRetryAfter))
	}
	flashed := false
	for _, cookie := range res.Cookies() {
		flashed = flashed || cookie.Name == "fiber_flash"
	}
	if !flashed {
		t.Errorf("%s past its limit sets no flash message", what)
	}
}

func TestWebLimitsSignInPostingAndSearch(t *testing.T) {
	h := apiTest(t)
	app := h.limitedWebApp(t, nil)

	member := newWebClient(t, app, "en")
	member.signIn("vera", testPassword)
	for i := range 3 {
		res := member.post("/search", "/search", url.Values{"q": {"hello"}})
		if i < 2 {
			res.Body.Close()
			continue
		}
		expectLimited(t, res, "a member's post")
	}

	guest := newWebClient(t, app, "en")
	for i := range 3 {
		res := guest.do(http.MethodGet, "/search?q=limited", nil)
		if i < 2 {
			res.Body.Close()
			continue
		}
		expectLimited(t, res, "search")
	}

	wc := newWebClient(t, app, "en")
	limited := false
	for i := range 3 {
		res := wc.post("/session/signin", "/session/signin", url.Values{
			"username": {"limitprobe"},
			"password": {"wrong-password"},
		})
		if res.Header.Get(fiber.HeaderRetryAfter) == "" {
			res.Body.Close()
			if limited || i == 2 {
				t.Errorf("sign-in %d wasn't limited", i+1)
			}
			continue
		}
		if i == 0 {
			t.Error("the first sign-in was limited")
		}
		expectLimited(t, res, "sign-in")
		limited = true
		break
	}
}

func TestWebLimitsCountEachClientAddressBehindTheProxy(t *testing.T) {
	h := apiTest(t)
	app := h.limitedWebApp(t, func(cfg *gh.ServerConfig) {
		cfg.ProxyHeader = "X-Real-IP"
		cfg.EnableIPValidation = true
		cfg.TrustProxy = true
		cfg.TrustProxies = []string{"0.0.0.0"}
		cfg.RateLimitSearch = 1
	})

	search := func(address string) *http.Response {
		req := httptest.NewRequest(http.MethodGet, "/search?q=proxied", nil)
		req.Header.Set("X-Real-IP", address)
		res, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	if res := search("192.0.2.10"); res.StatusCode != 200 {
		t.Fatalf("the first search of an address = %d", res.StatusCode)
	}
	expectLimited(t, search("192.0.2.10"), "a second search of one address")
	if res := search("192.0.2.20"); res.StatusCode != 200 {
		t.Errorf("another address shares the first one's counter: %d", res.StatusCode)
	}
}

func TestSignInWaitsAfterRepeatedFailuresFromOneAddress(t *testing.T) {
	h := apiTest(t)

	signUpPending(t, h, "hammered", "hammered@example.org")
	usr, err := h.reloadUser("hammered")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = database.Exec(h.ctx, database.From(h.rt),
		`UPDATE users SET confirmed_at = NOW() WHERE id = $1`, usr.ID); err != nil {
		t.Fatal(err)
	}
	if usr, err = h.reloadUser("hammered"); err != nil {
		t.Fatal(err)
	}

	check := func(username, pw, address string, want error) {
		t.Helper()
		_, err := logicsession.CheckPassword(h.ctx, h.rt, username, pw, address)
		if want == nil && err != nil || want != nil && !errors.Is(err, want) {
			t.Errorf("%s from %s = %v, want %v", username, address, err, want)
		}
	}

	check("hammered", testPassword, "192.0.2.51", nil)
	check("hammered", testPassword, "2001:db8:1:3::1", nil)

	for range 5 {
		check("Hammered", "wrong-password", "192.0.2.50", errs.ErrUsernamePasswordWrong)
	}
	check("hammered", testPassword, "192.0.2.50", errs.ErrRateLimited)
	check("hammered", testPassword, "192.0.2.51", nil)
	check("hammered", testPassword, "192.0.2.50", errs.ErrRateLimited)
	check("hammered", testPassword, "::ffff:192.0.2.50", errs.ErrRateLimited)

	for range 5 {
		check("hammered", "wrong-password", "2001:db8:1:2::1", errs.ErrUsernamePasswordWrong)
	}
	check("hammered", testPassword, "2001:db8:1:2::99", errs.ErrRateLimited)
	check("hammered", testPassword, "2001:db8:1:3::1", nil)

	for range 5 {
		check("nobody-here", "wrong-password", "192.0.2.52", errs.ErrUsernamePasswordWrong)
	}
	check("nobody-here", "wrong-password", "192.0.2.52", errs.ErrRateLimited)

	after, err := h.reloadUser("hammered")
	if err != nil {
		t.Fatal(err)
	}
	if !after.UpdatedAt.Time.Equal(usr.UpdatedAt.Time) || after.SignInFailedAttempts != 0 {
		t.Errorf("sign-ins wrote to users: updated_at %v -> %v", usr.UpdatedAt.Time, after.UpdatedAt.Time)
	}

	time.Sleep(1100 * time.Millisecond)
	check("hammered", testPassword, "192.0.2.50", nil)
	for range 4 {
		check("hammered", "wrong-password", "192.0.2.50", errs.ErrUsernamePasswordWrong)
	}
	check("hammered", testPassword, "192.0.2.50", nil)
}

func TestWebLimitsSessionsOpenedForGuests(t *testing.T) {
	h := apiTest(t)
	app := h.limitedWebApp(t, func(cfg *gh.ServerConfig) {
		cfg.ProxyHeader = "X-Real-IP"
		cfg.EnableIPValidation = true
		cfg.TrustProxy = true
		cfg.TrustProxies = []string{"0.0.0.0"}
		cfg.RateLimitAuth = 1
	})

	open := func(path string, cookie string) int {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Real-IP", "192.0.2.80")
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: "__hyperuplink_session", Value: cookie})
		}
		res, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}

	for i := range 4 {
		want := http.StatusOK
		if i == 3 {
			want = http.StatusTooManyRequests
		}
		if status := open("/session/signin", ""); status != want {
			t.Errorf("fresh sign-in page %d = %d, want %d", i+1, status, want)
		}
	}
	if status := open("/session/signin", "made-up"); status != http.StatusTooManyRequests {
		t.Errorf("a made-up session cookie got past the guest limit: %d", status)
	}
	if status := open("/", "made-up"); status != http.StatusOK {
		t.Errorf("the index with a made-up cookie = %d", status)
	}
}

func TestWebLimitsSignupsPerHour(t *testing.T) {
	h := apiTest(t)
	app := h.limitedWebApp(t, func(cfg *gh.ServerConfig) {
		cfg.ProxyHeader = "X-Real-IP"
		cfg.EnableIPValidation = true
		cfg.TrustProxy = true
		cfg.TrustProxies = []string{"0.0.0.0"}
		cfg.RateLimitAuth = 100
		cfg.RateLimitSignup = 2
	})

	cookies := map[string]string{}
	send := func(method, path string, form url.Values) *http.Response {
		t.Helper()
		var body io.Reader
		if form != nil {
			body = strings.NewReader(form.Encode())
		}
		req := httptest.NewRequest(method, path, body)
		req.Header.Set("X-Real-IP", "192.0.2.90")
		if form != nil {
			req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationForm)
		}
		for name, value := range cookies {
			req.AddCookie(&http.Cookie{Name: name, Value: value})
		}
		res, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		for _, cookie := range res.Cookies() {
			cookies[cookie.Name] = cookie.Value
		}
		return res
	}

	for i := range 3 {
		res := send(http.MethodGet, "/session/signup", nil)
		page, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		token := csrfField.FindSubmatch(page)
		if token == nil {
			t.Fatalf("signup page %d has no CSRF token", i+1)
		}
		res = send(http.MethodPost, "/session/signup", url.Values{
			"_csrf":    {string(token[1])},
			"username": {fmt.Sprintf("hourly%d", i)},
		})
		if i < 2 {
			res.Body.Close()
			if res.Header.Get(fiber.HeaderRetryAfter) != "" {
				t.Errorf("signup %d was limited", i+1)
			}
			continue
		}
		expectLimited(t, res, "a third signup within the hour")
	}
}
