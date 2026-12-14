package main

import (
	"io"

	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/services/database"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/markup"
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
	for _, line := range []string{"User-agent: *", "Disallow: /search", "Disallow: /new", "Disallow: /post", "Disallow: /report"} {
		if !strings.Contains(string(body), line) {
			t.Errorf("robots.txt lacks %q:\n%s", line, body)
		}
	}
	for _, line := range []string{"Disallow: /session", "Disallow: /account", "Disallow: /~"} {
		if strings.Contains(string(body), line) {
			t.Errorf("robots.txt blocks %q, which keeps crawlers from seeing its noindex:\n%s", line, body)
		}
	}

	for path, want := range map[string]string{
		"/session/signin":                 "noindex",
		"/search":                         "noindex",
		"/Search?q=spam":                  "noindex",
		"/SESSION/SIGNIN":                 "noindex",
		"/~vera":                          "noindex",
		"/attachment/" + uuid.NewString(): "noindex",
		"/":                               "",
		"/_general":                       "",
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

func TestStoredPostsAreRenderedAgainOnce(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "rerender")
	db := database.From(h.rt)

	if _, err := db.Exec(h.ctx, `UPDATE topics SET text = '[old](https://old.example/)',
		html = '<p><a href="https://old.example/">old</a></p>' WHERE id = $1`, b.topic.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(h.ctx, `DELETE FROM settings WHERE id = 'markup'`); err != nil {
		t.Fatal(err)
	}

	changed, err := markup.RerenderStored(h.ctx, h.rt)
	if err != nil || changed == 0 {
		t.Fatalf("the re-render changed %d rows: %v", changed, err)
	}
	var html string
	if err = db.QueryRow(h.ctx, `SELECT html FROM topics WHERE id = $1`, b.topic.ID).Scan(&html); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, `rel="nofollow ugc noopener"`) {
		t.Errorf("the stored post wasn't rendered again: %s", html)
	}

	var version string
	if err = db.QueryRow(h.ctx, `SELECT json_value->>'version' FROM settings WHERE id = 'markup'`).Scan(&version); err != nil || version != strconv.Itoa(markup.Version) {
		t.Fatalf("the markup row has version %q: %v", version, err)
	}

	if _, err = db.Exec(h.ctx, `UPDATE topics SET html = '<p>stale</p>' WHERE id = $1`, b.topic.ID); err != nil {
		t.Fatal(err)
	}
	if changed, err = markup.RerenderStored(h.ctx, h.rt); err != nil || changed != 0 {
		t.Errorf("a second start rendered %d rows again: %v", changed, err)
	}
}

func TestRerenderKeepsAnEditMadeDuringTheWalk(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "rerender-edit")
	db := database.From(h.rt)

	if _, err := db.Exec(h.ctx, `UPDATE topics SET text = 'before the edit [x](https://old.example/)',
		html = '<p>stale</p>' WHERE id = $1`, b.topic.ID); err != nil {
		t.Fatal(err)
	}

	edited := false
	_, err := gh.Repositories(h.rt).Topic.Rerender(h.ctx, func(text string) (string, error) {
		if !edited && strings.HasPrefix(text, "before the edit") {
			edited = true
			if _, err := db.Exec(h.ctx, `UPDATE topics SET text = 'after the edit',
				html = '<p>after the edit</p>', revision = revision + 1 WHERE id = $1`, b.topic.ID); err != nil {
				return "", err
			}
		}
		return markup.Convert(text)
	})
	if err != nil || !edited {
		t.Fatalf("the walk ended with %v, edited %v", err, edited)
	}

	var html string
	if err = db.QueryRow(h.ctx, `SELECT html FROM topics WHERE id = $1`, b.topic.ID).Scan(&html); err != nil {
		t.Fatal(err)
	}
	if html != "<p>after the edit</p>" {
		t.Errorf("the re-render overwrote the edit with %s", html)
	}
}

func TestMarkupKnowsTheAttachmentRoute(t *testing.T) {
	apiTest(t)
	path := "/" + route.For("Attachment").Fill(map[string]string{"attachment": uuid.NewString()}).AsURL()
	html, err := markup.Convert("![x](" + path + ")")
	if err != nil || !strings.Contains(html, `<img src="`+path+`"`) {
		t.Errorf("the attachment route %s renders as %s, %v", path, html, err)
	}
}

func TestRemoteImagesInPostsBecomeLinks(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "images")

	res := h.do(t, http.MethodPost, "/api/v1/topics", h.keys["vera"], map[string]any{
		"forum_id": b.outside.String(), "name": "A tracking pixel",
		"text": "![pixel](https://tracker.example/p.png) and ![](/session/signout)",
	})
	expectStatus(t, res, 201)
	html := object(t, res.JSON(t), "topic")["html"].(string)
	if strings.Contains(html, "<img") {
		t.Errorf("a remote image is still an image: %s", html)
	}
	if !strings.Contains(html, `<a href="https://tracker.example/p.png" rel="nofollow ugc noopener">pixel</a>`) {
		t.Errorf("the remote image isn't a link: %s", html)
	}
}
