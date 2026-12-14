package user

import (
	"crypto/subtle"
	"encoding/base64"
	"time"

	"xn--gckvb8fzb.com/hyperuplink/errs"
)

const PasswordResetTTL = time.Hour

func (m *User) NewPasswordResetToken(now time.Time) (token string, err error) {
	b, err := m.generateRandomBytes(ConfirmationTokenBytes)
	if err != nil {
		return "", err
	}

	token = base64.RawURLEncoding.EncodeToString(b)
	m.PasswordResetToken = HashToken(token)
	m.PasswordResetSentAt.Time = now
	m.PasswordResetSentAt.Valid = true

	return token, nil
}

func (m *User) CheckPasswordResetToken(token string, now time.Time) error {
	if m.PasswordResetToken == "" ||
		!m.PasswordResetSentAt.Valid ||
		now.Sub(m.PasswordResetSentAt.Time) > PasswordResetTTL ||
		subtle.ConstantTimeCompare(
			[]byte(m.PasswordResetToken),
			[]byte(HashToken(token)),
		) != 1 {
		return errs.ErrPasswordResetTokenWrong
	}
	return nil
}
