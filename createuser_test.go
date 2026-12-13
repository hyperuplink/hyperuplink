package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func TestCreateUserStoresTheMatchedLocale(t *testing.T) {
	h := apiTest(t)

	rt, err := newRuntime("file://" + filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err = createUser(rt, `{"username":"cliuser","email":"cliuser@example.org","password":"hyperhyper!","language":"de-AT"}`); err != nil {
		t.Fatalf("createUser: %v", err)
	}

	usr, err := h.reloadUser("cliuser")
	if err != nil {
		t.Fatalf("the created user can't be loaded: %v", err)
	}
	if usr.Language != "de" {
		t.Errorf("language = %q, want de", usr.Language)
	}
	if !usr.ConfirmedAt.Valid {
		t.Error("the created user isn't activated")
	}
}

func TestCreateUserInputStaysOffTheCommandLine(t *testing.T) {
	if _, err := readCreateUserInput(`{"username":"x"}`, strings.NewReader("")); err == nil {
		t.Error("inline JSON was accepted as an argument")
	}

	dir := t.TempDir()
	open := filepath.Join(dir, "open.json")
	if err := os.WriteFile(open, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readCreateUserInput(open, strings.NewReader("")); err == nil {
		t.Error("a file readable by others was accepted")
	}

	private := filepath.Join(dir, "private.json")
	if err := os.WriteFile(private, []byte(`{"username":"y"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := readCreateUserInput(private, strings.NewReader("")); err != nil || got != `{"username":"y"}` {
		t.Errorf("a 0600 file = %q, %v", got, err)
	}

	if got, err := readCreateUserInput("-", strings.NewReader(`{"username":"z"}`)); err != nil || got != `{"username":"z"}` {
		t.Errorf("standard input = %q, %v", got, err)
	}
}

func TestCreateUserTakesARoleAndPromoteRaisesOne(t *testing.T) {
	h := apiTest(t)

	rt, err := newRuntime("file://" + filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err = createUser(rt, `{"username":"cliadmin","email":"cliadmin@example.org","password":"hyperhyper!","role":"admin"}`); err != nil {
		t.Fatalf("createUser: %v", err)
	}
	if usr, rerr := h.reloadUser("cliadmin"); rerr != nil || usr.Role != user.AdminRole {
		t.Errorf("the role argument wasn't applied: %v", rerr)
	}

	rt, err = newRuntime("file://" + filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err = createUser(rt, `{"username":"clibad","email":"clibad@example.org","password":"hyperhyper!","role":"root"}`); err == nil {
		t.Error("an unknown role was accepted")
	}

	rt, err = newRuntime("file://" + filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err = createUser(rt, `{"username":"clipromoted","email":"clipromoted@example.org","password":"hyperhyper!"}`); err != nil {
		t.Fatalf("createUser: %v", err)
	}
	rt, err = newRuntime("file://" + filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err = promoteUser(rt, "clipromoted"); err != nil {
		t.Fatalf("promoteUser: %v", err)
	}
	if usr, rerr := h.reloadUser("clipromoted"); rerr != nil || usr.Role != user.AdminRole {
		t.Errorf("-promote didn't raise the role: %v", rerr)
	}
}

func TestPromoteConfirmsAPendingAccount(t *testing.T) {
	h := apiTest(t)

	signUpPending(t, h, "pendingboss", "pendingboss@example.org")

	rt, err := newRuntime("file://" + filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err = promoteUser(rt, "pendingboss"); err != nil {
		t.Fatal(err)
	}

	usr, err := h.reloadUser("pendingboss")
	if err != nil {
		t.Fatal(err)
	}
	if usr.Role != user.AdminRole || !usr.IsConfirmed() || usr.Email != "pendingboss@example.org" {
		t.Errorf("after -promote: role %q, confirmed %v, email %q", usr.Role, usr.IsConfirmed(), usr.Email)
	}
}
