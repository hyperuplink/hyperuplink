package user

import (
	"sort"
	"testing"
)

func TestCommonPasswords(t *testing.T) {
	if n := CommonPasswordCount(); n < 60000 {
		t.Fatalf("the embedded list has %d entries", n)
	}
	if !sort.StringsAreSorted(commonPasswords()) {
		t.Fatal("the embedded list isn't sorted")
	}
	for _, pw := range []string{"password1", "Password1", "qwerty123", "12345678", "iloveyou"} {
		if !IsCommonPassword(pw) {
			t.Errorf("%q isn't common", pw)
		}
	}
	for _, pw := range []string{"correct horse battery staple", "hyperhyper!", "Zq8#vL2m!wP4"} {
		if IsCommonPassword(pw) {
			t.Errorf("%q is common", pw)
		}
	}
	if !WeakPassword("Vera2026x", "vera2026x") || !WeakPassword("My Board", "MyBoard") || WeakPassword("unrelated phrase here", "vera") {
		t.Error("WeakPassword doesn't compare with the names it's given")
	}
}
