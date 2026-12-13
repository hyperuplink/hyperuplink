package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func TestWebMediaRouteServesOnlyPicturesAndThemeImages(t *testing.T) {
	h, app := webTest(t)

	repo := gh.Repositories(h.rt).Setting
	attachments, err := settingRepo.GetByID[setting.Attachments](h.ctx, repo, "attachments")
	if err != nil {
		t.Fatal(err)
	}
	before := attachments.JSONValue
	attachments.JSONValue.StorageProviderID = "test-local"
	attachments.JSONValue.StoragePath = "attachments"
	if err = settingRepo.Update(h.ctx, repo, attachments); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		attachments.JSONValue = before
		settingRepo.Update(h.ctx, repo, attachments)
	})
	h.enablePictures(t, true)
	t.Cleanup(func() { h.enablePictures(t, false) })

	media := filepath.Join(h.dir, "media")
	const id = "11111111-2222-4333-8444-555555555555"
	for file, body := range map[string]string{
		filepath.Join("attachments", id):           "gated",
		filepath.Join("profile-pictures", "a.png"): "picture",
		"loose.txt": "loose",
	} {
		full := filepath.Join(media, file)
		if err = os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, p := range []string{
		"/media/attachments/" + id,
		"/media//attachments/" + id,
		"/media///attachments/" + id,
		"/media/./attachments/" + id,
		"/media/x/../attachments/" + id,
		"/media/%61ttachments/" + id,
		"/media/attachments%2f" + id,
		"/media/profile-pictures/../attachments/" + id,
		"/media/profile-pictures/%252e%252e/attachments/" + id,
		"/media/profile-pictures/..%2fattachments%2f" + id,
		"/media/loose.txt",
		"/mediaprofile-pictures/a.png",
	} {
		if status, body := h.webGet(t, app, p); status != 404 || body == "gated" || body == "loose" {
			t.Errorf("GET %s = %d %q, want 404", p, status, body)
		}
	}

	if status, body := h.webGet(t, app, "/media/profile-pictures/a.png"); status != 200 || body != "picture" {
		t.Errorf("a profile picture = %d %q, want it served", status, body)
	}

	if status, body := h.webGet(t, app, "/media/profile-pictures/missing.png"); status != 404 || strings.Contains(body, "missing.png") {
		t.Errorf("a missing picture = %d %q, want a bare 404", status, body)
	}
}
