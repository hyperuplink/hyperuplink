package user

import (
	"crypto/rand"
	"encoding/base32"
	"strings"
)

const (
	RecoveryCodeCount = 10
	recoveryCodeBytes = 10
)

var recoveryEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

func NewRecoveryCodes() (codes []string, hashes []string, err error) {
	codes = make([]string, 0, RecoveryCodeCount)
	hashes = make([]string, 0, RecoveryCodeCount)
	for range RecoveryCodeCount {
		raw := make([]byte, recoveryCodeBytes)
		if _, err = rand.Read(raw); err != nil {
			return nil, nil, err
		}
		plain := strings.ToLower(recoveryEncoding.EncodeToString(raw))
		codes = append(codes, plain[0:4]+"-"+plain[4:8]+"-"+plain[8:12]+"-"+plain[12:16])
		hashes = append(hashes, HashRecoveryCode(plain))
	}
	return codes, hashes, nil
}

func NormalizeRecoveryCode(code string) string {
	var sb strings.Builder
	for _, r := range strings.ToLower(code) {
		if (r >= 'a' && r <= 'z') || (r >= '2' && r <= '7') {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func HashRecoveryCode(code string) string {
	return HashToken(NormalizeRecoveryCode(code))
}
