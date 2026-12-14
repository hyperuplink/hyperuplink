package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	logictwofactor "xn--gckvb8fzb.com/hyperuplink/logic/root/account/twofactor"
	logichealth "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/health"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

const sealedTestSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

func storedOTPSecret(t *testing.T, h *apiHarness, name string) string {
	t.Helper()
	var stored string
	if err := database.From(h.rt).QueryRow(h.ctx, `SELECT otp_secret FROM users WHERE id = $1`,
		h.users[name].ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	return stored
}

func TestTwoFactorSecretsAreStoredEncrypted(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "sealed")

	code, err := totp.GenerateCode(sealedTestSecret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = logictwofactor.Enable(h.ctx, h.rt, h.users["sealed"], sealedTestSecret, code); err != nil {
		t.Fatal(err)
	}
	if stored := storedOTPSecret(t, h, "sealed"); !logicotp.IsSealed(stored) || strings.Contains(stored, sealedTestSecret) {
		t.Fatalf("the secret was stored as %q", stored)
	}

	usr, err := h.reloadUser("sealed")
	if err != nil {
		t.Fatal(err)
	}
	next, _ := totp.GenerateCode(sealedTestSecret, time.Now().Add(30*time.Second))
	if err = logicotp.Verify(h.ctx, h.rt, usr, next); err != nil {
		t.Errorf("a code against the encrypted secret = %v", err)
	}

	db := database.From(h.rt)
	if _, err = db.Exec(h.ctx, `UPDATE users SET otp_secret = $2, otp_last_step = 0 WHERE id = $1`,
		usr.ID, sealedTestSecret); err != nil {
		t.Fatal(err)
	}
	if sealed, unreadable, err := logicotp.SealStored(h.ctx, h.rt); err != nil || sealed == 0 || len(unreadable) != 0 {
		t.Fatalf("SealStored = %d, %v, %v", sealed, unreadable, err)
	}
	if stored := storedOTPSecret(t, h, "sealed"); !logicotp.IsSealed(stored) {
		t.Fatalf("the plain secret is still %q", stored)
	}
	if usr, err = h.reloadUser("sealed"); err != nil {
		t.Fatal(err)
	}
	if err = logicotp.Verify(h.ctx, h.rt, usr, code); err != nil {
		t.Errorf("a code against the secret encrypted at startup = %v", err)
	}
}

func runtimeWithOTPKey(t *testing.T, h *apiHarness, key string) *runtime.Runtime {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(h.dir, "hyperuplink.toml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(t.TempDir(), "otpkey.toml")
	changed := regexp.MustCompile(`(?m)^OTPKey = .*$`).ReplaceAllString(string(raw), fmt.Sprintf("OTPKey = %q", key))
	if err = os.WriteFile(cfg, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	rt, err := newRuntime("file://" + cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = prepare(rt); err != nil {
		t.Fatal(err)
	}
	if err = rt.Startup(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rt.Shutdown() })
	return rt
}

func hasIssue(issues []logichealth.Issue, legend string) bool {
	for _, issue := range issues {
		if issue.LegendKey == legend {
			return true
		}
	}
	return false
}

func TestTwoFactorSecretsWithoutAKey(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "keyless")

	code, _ := totp.GenerateCode(sealedTestSecret, time.Now())
	if _, err := logictwofactor.Enable(h.ctx, h.rt, h.users["keyless"], sealedTestSecret, code); err != nil {
		t.Fatal(err)
	}
	rt := runtimeWithOTPKey(t, h, "")

	_, unreadable, err := logicotp.SealStored(h.ctx, rt)
	if err != nil || !slices.Contains(unreadable, "keyless") {
		t.Errorf("SealStored without a key over encrypted secrets = %v, %v", unreadable, err)
	}
	usr, err := h.reloadUser("keyless")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = logicotp.Open(rt, usr.ID, usr.OTPSecret); !errors.Is(err, logicotp.ErrKeyMissing) {
		t.Errorf("Open without a key = %v", err)
	}
	if plain, err := logicotp.Open(rt, usr.ID, sealedTestSecret); err != nil || plain != sealedTestSecret {
		t.Errorf("Open of a plain secret without a key = %q, %v", plain, err)
	}

	issues, err := logichealth.Issues(h.ctx, rt)
	if err != nil {
		t.Fatal(err)
	}
	if !hasIssue(issues, "health_otp_key_missing") || !hasIssue(issues, "health_otp_secrets_unreadable") {
		t.Errorf("the health page of a board without a key = %+v", issues)
	}
	if issues, _ = logichealth.Issues(h.ctx, h.rt); len(issues) != 0 {
		t.Errorf("the board with a key reports %+v", issues)
	}
}

func TestTwoFactorSecretsUnderAnotherKey(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "rekeyed")
	h.signUp(t, "readable")

	code, _ := totp.GenerateCode(sealedTestSecret, time.Now())
	for _, name := range []string{"rekeyed", "readable"} {
		if _, err := logictwofactor.Enable(h.ctx, h.rt, h.users[name], sealedTestSecret, code); err != nil {
			t.Fatal(err)
		}
	}
	other := runtimeWithOTPKey(t, h, "another-otp-key-that-is-longer-than-32-bytes")
	if _, _, err := logicotp.SealStored(h.ctx, other); !errors.Is(err, logicotp.ErrKeyWrong) {
		t.Errorf("SealStored with a key that opens no secret = %v", err)
	}

	foreign, err := logicotp.Seal(other, h.users["rekeyed"].ID, sealedTestSecret)
	if err != nil {
		t.Fatal(err)
	}
	db := database.From(h.rt)
	if _, err = db.Exec(h.ctx, `UPDATE users SET otp_enabled = true, otp_secret = $2 WHERE id = $1`,
		h.users["rekeyed"].ID, foreign); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(h.ctx, `UPDATE users SET otp_enabled = false, otp_secret = '' WHERE id = $1`, h.users["rekeyed"].ID)
	})

	if _, unreadable, err := logicotp.SealStored(h.ctx, h.rt); err != nil || !slices.Equal(unreadable, []string{"rekeyed"}) {
		t.Errorf("SealStored with one foreign secret = %v, %v", unreadable, err)
	}
	if issues, _ := logichealth.Issues(h.ctx, h.rt); !hasIssue(issues, "health_otp_secrets_unreadable") {
		t.Errorf("the health page doesn't report the unreadable secret: %+v", issues)
	}

	usr, err := h.reloadUser("rekeyed")
	if err != nil {
		t.Fatal(err)
	}
	for range 7 {
		if err = logicotp.Verify(h.ctx, h.rt, usr, code); !errors.Is(err, errs.ErrOTPSecretUnreadable) {
			t.Fatalf("a code against a secret the key can't open = %v", err)
		}
	}
}

func TestTwoFactorSecretsOfAnyLengthAreRejected(t *testing.T) {
	for _, secret := range []string{strings.Repeat("A", 80), "JBSWY3DP"} {
		if _, err := user.OTPSecretFromURL("otpauth://totp/board:vera?secret=" + secret); !errors.Is(err, errs.ErrValidation) {
			t.Errorf("a secret of %d characters = %v", len(secret), err)
		}
	}
	if secret, err := user.OTPSecretFromURL("otpauth://totp/board:vera?secret=" + sealedTestSecret); err != nil || secret != sealedTestSecret {
		t.Errorf("a secret of 32 characters = %q, %v", secret, err)
	}
}
