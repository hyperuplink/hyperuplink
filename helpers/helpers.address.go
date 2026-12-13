package helpers

import (
	"crypto/sha256"
	"encoding/hex"
	"net/netip"
	"strings"
)

func AddressKey(ip string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		sum := sha256.Sum256([]byte(ip))
		return "raw:" + hex.EncodeToString(sum[:])
	}

	addr = addr.WithZone("").Unmap()
	if addr.Is4() {
		return addr.String()
	}

	return netip.PrefixFrom(addr, 64).Masked().String()
}
