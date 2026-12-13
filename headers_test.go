package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestWebSendsSecurityHeadersAndNoCORS(t *testing.T) {
	h, app := webTest(t)

	topic := h.topics["help"]
	for _, p := range []string{
		"/",
		"/_support/help/" + topic.Slug,
		"/static/css/hyperuplink.css",
		"/theme.css",
	} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Header.Set(fiber.HeaderOrigin, "https://elsewhere.example")
		res, err := app.Test(req, fiber.TestConfig{Timeout: testTimeout, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()

		csp := res.Header.Get(fiber.HeaderContentSecurityPolicy)
		for _, want := range []string{"script-src 'none'", "style-src 'self'", "frame-ancestors 'none'", "img-src 'self' data:"} {
			if !strings.Contains(csp, want) {
				t.Errorf("GET %s: CSP %q lacks %q", p, csp, want)
			}
		}
		for header, want := range map[string]string{
			fiber.HeaderReferrerPolicy:      "same-origin",
			fiber.HeaderXContentTypeOptions: "nosniff",
			fiber.HeaderXFrameOptions:       "DENY",
			"Cross-Origin-Opener-Policy":    "same-origin",
		} {
			if got := res.Header.Get(header); got != want {
				t.Errorf("GET %s: %s = %q, want %q", p, header, got, want)
			}
		}
		if acao := res.Header.Get(fiber.HeaderAccessControlAllowOrigin); acao != "" {
			t.Errorf("GET %s: Access-Control-Allow-Origin = %q", p, acao)
		}
		if strings.HasSuffix(p, ".css") {
			continue
		}
		page := string(body)
		if strings.Contains(page, "style=") || strings.Contains(page, "<style") {
			t.Errorf("GET %s renders an inline style, which the CSP blocks", p)
		}
	}
}
