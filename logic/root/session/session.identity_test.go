package session

import "testing"

func TestNormalizeJID(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		ok       bool
	}{
		{"User@Example.ORG", "user@example.org", true},
		{"juliet@example.com.", "juliet@example.com", true},
		{"ｊｕｌｉｅｔ@example.com", "juliet@example.com", true},
		{"user@example.org/phone", "", false},
		{"a b@example.org", "", false},
		{"two@at@example.org", "", false},
		{"<x>@example.org", "", false},
		{"@example.org", "", false},
		{"user@", "", false},
	} {
		got, ok := NormalizeJID(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("NormalizeJID(%q) = %q, %v, want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestUsernameRules(t *testing.T) {
	for _, name := range []string{"vera", "Vera.B", "a1", "x-y_z", "0day"} {
		if !ValidUsername(name) {
			t.Errorf("%q isn't valid", name)
		}
	}
	for _, name := range []string{"a", "_x", "-x", "a b", "a<b", "ѕysop", "toolongtoolongtoolongtoolongtoolong"} {
		if ValidUsername(name) {
			t.Errorf("%q is valid", name)
		}
	}
	for _, name := range []string{"Admin", "SYSOP", "deleted-1234", "exampleboard"} {
		if !ReservedUsername(name, "Example Board") {
			t.Errorf("%q isn't reserved", name)
		}
	}
	if ReservedUsername("vera", "Example Board") {
		t.Error("vera is reserved")
	}
}
