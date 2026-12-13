package helpers

import (
	"strings"
	"testing"
)

func TestAddressKey(t *testing.T) {
	for in, want := range map[string]string{
		"192.0.2.10":           "192.0.2.10",
		" 192.0.2.10 ":         "192.0.2.10",
		"::ffff:192.0.2.10":    "192.0.2.10",
		"2001:db8:1:2::1":      "2001:db8:1:2::/64",
		"2001:db8:1:2:ffff::9": "2001:db8:1:2::/64",
		"2001:db8:1:3::1":      "2001:db8:1:3::/64",
		"fe80::1%eth0":         "fe80::/64",
		"::1":                  "::/64",
	} {
		if got := AddressKey(in); got != want {
			t.Errorf("AddressKey(%q) = %q, want %q", in, got, want)
		}
	}

	raw := AddressKey("10.0.0.1, " + strings.Repeat("x", 4096))
	if !strings.HasPrefix(raw, "raw:") || len(raw) != len("raw:")+64 {
		t.Errorf("an unparsable value = %q", raw)
	}
}
