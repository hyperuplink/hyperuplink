package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGitHubAddressMustBeListedAsVerified(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"email": "Public@Example.org", "primary": false, "verified": false},
			{"email": "primary@example.org", "primary": true, "verified": true},
			{"email": "other@example.org", "primary": false, "verified": true}
		]`))
	}))
	defer srv.Close()

	for email, want := range map[string]bool{
		"public@example.org":  false,
		"PRIMARY@example.org": true,
		"other@example.org":   true,
		"absent@example.org":  false,
	} {
		got, err := gitHubEmailVerified(context.Background(), srv.URL, "token-1", email)
		if err != nil || got != want {
			t.Errorf("%s = %v, %v, want %v", email, got, err, want)
		}
	}
	if auth != "Bearer token-1" {
		t.Errorf("the request sent %q", auth)
	}

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer failing.Close()
	if got, err := gitHubEmailVerified(context.Background(), failing.URL, "t", "primary@example.org"); got || err == nil {
		t.Errorf("a failed request = %v, %v", got, err)
	}
}
