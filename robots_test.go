package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExternalLinksInPostsGetRelValues(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "rel")

	res := h.do(t, http.MethodPost, "/api/v1/topics", h.keys["vera"], map[string]any{
		"forum_id": b.outside.String(), "name": "Links of all kinds",
		"text": "[out](https://example.org/a) and <https://example.net/b> and [in](/_general)",
	})
	expectStatus(t, res, 201)
	html := object(t, res.JSON(t), "topic")["html"].(string)
	if n := strings.Count(html, `rel="nofollow ugc noopener"`); n != 2 {
		t.Errorf("%d links carry the rel values, want 2: %s", n, html)
	}
	if !strings.Contains(html, `<a href="/_general">in</a>`) {
		t.Errorf("a link on the board got the rel values: %s", html)
	}
}

func TestSearchEnginesStayOutOfPrivatePages(t *testing.T) {
	_, app := webTest(t)

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	for _, line := range []string{"User-agent: *", "Disallow: /session", "Disallow: /search", "Disallow: /account", "Disallow: /admin"} {
		if !strings.Contains(string(body), line) {
			t.Errorf("robots.txt lacks %q:\n%s", line, body)
		}
	}

	for path, want := range map[string]string{
		"/session/signin": "noindex",
		"/search":         "noindex",
		"/":               "",
	} {
		res, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if got := res.Header.Get("X-Robots-Tag"); got != want {
			t.Errorf("X-Robots-Tag of %s = %q, want %q", path, got, want)
		}
	}
}

func TestPlaceholdersAreGone(t *testing.T) {
	_, app := webTest(t)

	wc := newWebClient(t, app, "en")
	wc.signIn("vera", testPassword)
	for path, gone := range map[string]string{
		"/new":               "Save draft",
		"/":                  "rss-badge",
		"/account/twofactor": "Passkeys",
	} {
		status, page := wc.get(path)
		if status != 200 {
			t.Fatalf("%s = %d", path, status)
		}
		if strings.Contains(page, gone) {
			t.Errorf("%s still shows %q", path, gone)
		}
	}
}
