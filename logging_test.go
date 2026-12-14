package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/database"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/api"
	"xn--gckvb8fzb.com/hyperuplink/http/web"
)

func loggedRuntime(t *testing.T, h *apiHarness, level string) (*runtime.Runtime, string) {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(t.TempDir(), level+".toml")
	if err = os.WriteFile(cfgPath, []byte(strings.Replace(string(raw), `Level = "error"`, `Level = "`+level+`"`, 1)), 0o600); err != nil {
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

	return rt, logPath
}

func loggedWebApp(t *testing.T, h *apiHarness, level string) (*fiber.App, string) {
	t.Helper()

	rt, logPath := loggedRuntime(t, h, level)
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
	return srv.App(), logPath
}

func loggedAPIApp(t *testing.T, h *apiHarness, level string) (*fiber.App, string) {
	t.Helper()

	rt, logPath := loggedRuntime(t, h, level)
	apicfg, err := gh.APIConfigFrom(rt.Config())
	if err != nil {
		t.Fatal(err)
	}
	srv, err := api.New(rt, apicfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = srv.Startup(); err != nil {
		t.Fatal(err)
	}
	return srv.App(), logPath
}

func TestDebugLogsHoldNoPassword(t *testing.T) {
	h := apiTest(t)

	app, logPath := loggedWebApp(t, h, "debug")
	wc := newWebClient(t, app, "en")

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
		res, err := app.Test(req)
		if err != nil {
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

func requestLevels(t *testing.T, logPath string) map[string]string {
	t.Helper()

	file, err := os.Open(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	levels := map[string]string{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		var line struct {
			Level   string `json:"level"`
			Request struct {
				Path string `json:"path"`
			} `json:"request"`
		}
		if json.Unmarshal(scanner.Bytes(), &line) == nil && line.Request.Path != "" {
			levels[line.Request.Path] = line.Level
		}
	}
	return levels
}

func TestRequestLogLevelsFollowTheStatus(t *testing.T) {
	h := apiTest(t)

	for _, server := range []struct {
		name  string
		build func(*testing.T, *apiHarness, string) (*fiber.App, string)
		ok    string
		fails string
	}{
		{"web", loggedWebApp, "/", "/no-such-page"},
		{"api", loggedAPIApp, "/api/v1", "/api/v1/account"},
	} {
		for level, want := range map[string]map[string]string{
			"info": {server.ok: "INFO", server.fails: "WARN"},
			"warn": {server.ok: "", server.fails: "WARN"},
		} {
			app, logPath := server.build(t, h, level)
			for _, path := range []string{server.ok, server.fails} {
				res, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
				if err != nil {
					t.Fatal(err)
				}
				res.Body.Close()
			}

			got := requestLevels(t, logPath)
			for path, wantLevel := range want {
				if got[path] != wantLevel {
					t.Errorf("%s at level %s: %s is logged at %q, want %q", server.name, level, path, got[path], wantLevel)
				}
			}
		}
	}
}

func TestWebPagesWithAnInternalErrorAnswer5xx(t *testing.T) {
	h := apiTest(t)

	rt, logPath := loggedRuntime(t, h, "warn")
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
	if err = database.From(rt).Shutdown(); err != nil {
		t.Fatal(err)
	}

	res, err := srv.App().Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("the index without a database = %d, want 503", res.StatusCode)
	}
	if level := requestLevels(t, logPath)["/"]; level != "ERROR" {
		t.Errorf("the request line is at %q, want ERROR", level)
	}
}
