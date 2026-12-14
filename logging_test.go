package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/web"
)

func TestDebugLogsHoldNoPassword(t *testing.T) {
	h := apiTest(t)

	raw, err := os.ReadFile(filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(t.TempDir(), "debug.toml")
	if err = os.WriteFile(cfgPath, []byte(strings.Replace(string(raw), `Level = "error"`, `Level = "debug"`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(t.TempDir(), "board.log")
	logFile, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = logFile
	rt, err := newRuntime("file://" + cfgPath)
	os.Stdout = stdout
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		rt.Shutdown()
		logFile.Close()
	})
	if err = prepare(rt); err != nil {
		t.Fatal(err)
	}
	if err = rt.Startup(); err != nil {
		t.Fatal(err)
	}

	webcfg, err := gh.WebConfigFrom(rt.Config())
	if err != nil {
		t.Fatal(err)
	}
	srv, err := web.New(rt, webcfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = srv.Startup(); err != nil {
		t.Fatal(err)
	}
	wc := newWebClient(t, srv.App(), "en")

	const secret = "a-very-distinct-hunter2-passphrase"
	res := wc.post("/session/signup", "/session/signup", url.Values{
		"username": {"logcheck"}, "email": {"logcheck@example.org"},
		"password": {secret}, "password_repeat": {secret},
	})
	res.Body.Close()
	res = wc.post("/session/signin", "/session/signin", url.Values{
		"username": {"vera"}, "password": {secret},
	})
	res.Body.Close()

	const resetToken, confirmToken = "distinct-reset-token-in-a-link", "distinct-confirm-token-in-a-referer"
	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/session/reset?token="+resetToken, nil),
		httptest.NewRequest(http.MethodGet, "/", nil),
	} {
		req.Header.Set("Referer", "https://board.example/session/confirm?token="+confirmToken)
		if res, err = srv.App().Test(req); err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	}

	logged, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(logged), `"level":"DEBUG"`) {
		t.Fatalf("the runtime logged no debug line, the test proves nothing: %d bytes", len(logged))
	}
	if strings.Contains(string(logged), secret) {
		t.Errorf("the debug log holds the password")
	}
	for _, token := range []string{resetToken, confirmToken} {
		if strings.Contains(string(logged), token) {
			t.Errorf("the log holds the token %s", token)
		}
	}
	if !strings.Contains(string(logged), "token=[redacted]") {
		t.Errorf("the log has no redacted request line")
	}
}
