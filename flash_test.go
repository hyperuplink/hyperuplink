package main

import (
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
)

func TestWebFlashMessagesAreEscaped(t *testing.T) {
	h := apiTest(t)
	app := h.limitedWebApp(t, func(cfg *gh.ServerConfig) { cfg.RateLimitAuth = 1 })

	wc := newWebClient(t, app, "en")
	var flash string
	for range 2 {
		res := wc.post("/session/signup", "/session/signup", url.Values{"username": {"x"}})
		res.Body.Close()
		for _, cookie := range res.Cookies() {
			if cookie.Name == "fiber_flash" && cookie.Value != "" {
				flash = cookie.Value
			}
		}
	}
	if flash == "" {
		t.Fatal("the rate-limited signup set no flash cookie")
	}

	raw, err := hex.DecodeString(flash)
	if err != nil {
		t.Fatal(err)
	}
	const markup = "<b>x</b>hijack!!"
	forged := strings.Replace(string(raw), "err_rate_limited", markup, 1)
	if forged == string(raw) {
		t.Fatal("the flash cookie doesn't hold err_rate_limited")
	}

	req := httptest.NewRequest(http.MethodGet, "/session/signup", nil)
	req.AddCookie(&http.Cookie{Name: "fiber_flash", Value: hex.EncodeToString([]byte(forged))})
	res, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body := new(strings.Builder)
	if _, err = io.Copy(body, res.Body); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body.String(), markup) {
		t.Error("a forged flash cookie put markup on the page")
	}
	if !strings.Contains(body.String(), "&lt;b&gt;x&lt;/b&gt;hijack!!") {
		t.Error("the forged flash message isn't on the page at all, so the test proves nothing")
	}
}
