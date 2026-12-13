package main

import (
	"strings"
	"testing"

	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func TestWebThemeStylesheetEscapesTheBackground(t *testing.T) {
	h, app := webTest(t)

	repo := gh.Repositories(h.rt).Setting
	theme, err := settingRepo.GetByID[setting.Theme](h.ctx, repo, "theme")
	if err != nil {
		t.Fatal(err)
	}
	before := theme.JSONValue
	t.Cleanup(func() {
		theme.JSONValue = before
		if err := settingRepo.Update(h.ctx, repo, theme); err != nil {
			t.Error(err)
		}
	})

	status, body := h.webGet(t, app, "/theme.css")
	if status != 200 || strings.TrimSpace(body) != "" {
		t.Fatalf("theme.css without a background = %d %q", status, body)
	}

	theme.JSONValue.CustomBackground = "bg\")}</style><b>\n\fx.gif"
	theme.JSONValue.ThemeStorageProviderID = "test-local"
	if err = settingRepo.Update(h.ctx, repo, theme); err != nil {
		t.Fatal(err)
	}

	status, body = h.webGet(t, app, "/theme.css")
	if status != 200 || !strings.Contains(body, "--desktop-bg: url(\"") {
		t.Fatalf("theme.css with a background = %d %q", status, body)
	}
	for _, raw := range []string{`bg")`, "</style>", "\n\f", "\fx.gif"} {
		if strings.Contains(body, raw) {
			t.Errorf("theme.css has the unescaped %q: %q", raw, body)
		}
	}

	_, page := h.webGet(t, app, "/")
	if !strings.Contains(page, `theme.css?v=`) {
		t.Error("the page doesn't link theme.css")
	}
}
