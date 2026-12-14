package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"mime/multipart"
	"testing"

	"github.com/gofiber/template/html/v3"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicthemes "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/board/themes"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func uploadedFile(t *testing.T, name string, data []byte) *multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	form, err := multipart.NewReader(&buf, w.Boundary()).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { form.RemoveAll() })
	return form.File["file"][0]
}

func TestThemeImagesRejectSVG(t *testing.T) {
	h := apiTest(t)
	repo := gh.Repositories(h.rt).Setting

	stored, err := settingRepo.GetByID[setting.Theme](h.ctx, repo, "theme")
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
	stored.JSONValue.ThemeStorageProviderID = "test-local"
	stored.JSONValue.CustomBanner = ""
	if err = settingRepo.Update(h.ctx, repo, stored); err != nil {
		t.Fatal(err)
	}

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	err = logicthemes.UploadImage(h.ctx, h.rt, logicthemes.Banner, uploadedFile(t, "banner.svg", svg))
	if !errors.Is(err, errs.ErrBannerFormatNotAllowed) {
		t.Errorf("an SVG banner = %v", err)
	}

	var pngData bytes.Buffer
	if err = png.Encode(&pngData, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	if err = logicthemes.UploadImage(h.ctx, h.rt, logicthemes.Banner, uploadedFile(t, "banner.png", pngData.Bytes())); err != nil {
		t.Errorf("a PNG banner = %v", err)
	}
}

func TestViewsGetNoEnvironmentFunctions(t *testing.T) {
	_, app := webTest(t)

	engine, ok := app.Config().Views.(*html.Engine)
	if !ok {
		t.Fatalf("the views engine is %T", app.Config().Views)
	}
	for _, name := range []string{"env", "expandenv", "getHostByName", "randBytes"} {
		if _, found := engine.Funcmap[name]; found {
			t.Errorf("views get %s", name)
		}
	}
	if _, found := engine.Funcmap["safeHTML"]; !found {
		t.Error("the board's own functions are missing")
	}
}

func TestBadPageNumbersFallBackToTheFirstPage(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "pages")

	wc := newWebClient(t, app, "en")
	wc.signIn("admin", testPassword)
	for _, path := range []string{
		"/search?q=board&page=abc",
		"/search?q=board&page=99999999999999999999",
		"/search?q=board&page=9223372036854775807",
		"/_mod-pages/modforum-pages?page=9223372036854775807",
		"/_mod-pages/modforum-pages/" + b.topic.Slug + "?page=9223372036854775807",
		"/admin/logs?page=9223372036854775807",
		"/moderation?page=9223372036854775807",
		"/_mod-pages/modforum-pages?page=abc",
		"/_mod-pages/modforum-pages/" + b.topic.Slug + "?page=abc",
		"/admin/logs?page=abc",
		"/moderation?page=abc",
	} {
		if status, _ := wc.get(path); status != 200 {
			t.Errorf("%s = %d, want 200", path, status)
		}
	}
}
