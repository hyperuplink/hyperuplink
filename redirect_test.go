package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestWebBackRedirectsStayOnTheBoard(t *testing.T) {
	_, app := webTest(t)

	wc := newWebClient(t, app, "en")
	wc.signIn("vera", testPassword)
	_, body := wc.get("/account")
	token := csrfField.FindStringSubmatch(body)
	if token == nil {
		t.Fatal("/account has no CSRF token")
	}

	for _, referer := range []string{
		"http://example.com//evil.example/x",
		"http://example.com/\\evil.example/x",
		"https://evil.example/x",
	} {
		form := url.Values{"_csrf": {token[1]}}
		req := httptest.NewRequest(http.MethodPost, "/account/settings/view/nonexistent", strings.NewReader(form.Encode()))
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationForm)
		req.Header.Set(fiber.HeaderReferer, referer)
		for name, value := range wc.cookies {
			req.AddCookie(&http.Cookie{Name: name, Value: value})
		}

		res, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()

		location := res.Header.Get(fiber.HeaderLocation)
		if res.StatusCode/100 != 3 {
			t.Errorf("Referer %q: status %d, want a redirect", referer, res.StatusCode)
			continue
		}
		if strings.HasPrefix(location, "//") || strings.HasPrefix(location, "/\\") || strings.Contains(location, "evil.example") {
			t.Errorf("Referer %q redirects to %q", referer, location)
		}
	}
}
