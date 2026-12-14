package otp

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestSealedSecretsOpenOnlyForTheirRowAndKey(t *testing.T) {
	key := strings.Repeat("k", MinKeyLength)
	id, other := uuid.New(), uuid.New()
	secret := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

	sealed, err := seal(key, id, secret)
	if err != nil {
		t.Fatal(err)
	}
	if !IsSealed(sealed) || strings.Contains(sealed, secret) || len(sealed) > 128 {
		t.Fatalf("sealed = %q", sealed)
	}
	if again, _ := seal(key, id, secret); again == sealed {
		t.Error("two seals of one secret are equal")
	}

	if opened, err := open(key, id, sealed); err != nil || opened != secret {
		t.Errorf("open = %q, %v", opened, err)
	}
	if _, err := open(key, other, sealed); !errors.Is(err, ErrSecretUnsealed) {
		t.Errorf("open for another row = %v", err)
	}
	if _, err := open(strings.Repeat("x", MinKeyLength), id, sealed); !errors.Is(err, ErrSecretUnsealed) {
		t.Errorf("open with another key = %v", err)
	}
	if _, err := open(key, id, sealedPrefix+"AAAA"); !errors.Is(err, ErrSecretMalformed) {
		t.Errorf("open of a short value = %v", err)
	}
	if err := CheckKey(strings.Repeat("k", MinKeyLength-1)); !errors.Is(err, ErrKeyTooShort) {
		t.Errorf("a short key = %v", err)
	}
}
