package user

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/hyperuplink/errs"
)

const (
	ConfirmationTokenBytes = 32
	ConfirmationTokenTTL   = 24 * time.Hour
)

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func HashUsername(username string) string {
	return HashToken(strings.ToLower(username))
}

func DeletedUsername(id uuid.UUID) string {
	return "deleted-" + strings.ReplaceAll(id.String(), "-", "")[:12]
}

func (m *User) SetEmailConfirmationSentAt(t time.Time) {
	m.EmailConfirmationSentAt.Time = t
	m.EmailConfirmationSentAt.Valid = !t.IsZero()
}

func (m *User) SetEmailConfirmedAt(t time.Time) {
	m.EmailConfirmedAt.Time = t
	m.EmailConfirmedAt.Valid = !t.IsZero()
}

func (m *User) ClearEmailConfirmedAt() {
	m.EmailConfirmedAt.Time = time.Time{}
	m.EmailConfirmedAt.Valid = false
}

func (m *User) SetEmailForConfirmation(email string) {
	m.EmailUnconfirmed = email
	m.EmailConfirmationToken = ""
	m.ClearEmailConfirmedAt()
}

func (m *User) NewEmailConfirmationToken(now time.Time) (token string, err error) {
	b, err := m.generateRandomBytes(ConfirmationTokenBytes)
	if err != nil {
		return "", err
	}

	token = base64.RawURLEncoding.EncodeToString(b)
	m.EmailConfirmationToken = HashToken(token)
	m.SetEmailConfirmationSentAt(now)

	return token, nil
}

func (m *User) ConfirmEmailWithToken(token string, now time.Time) error {
	if m.EmailConfirmationToken == "" ||
		m.EmailUnconfirmed == "" ||
		!m.EmailConfirmationSentAt.Valid ||
		now.Sub(m.EmailConfirmationSentAt.Time) > ConfirmationTokenTTL ||
		subtle.ConstantTimeCompare(
			[]byte(m.EmailConfirmationToken),
			[]byte(HashToken(token)),
		) != 1 {
		return errs.ErrEmailConfirmationTokenWrong
	}

	m.ConfirmEmail(now)

	return nil
}

func (m *User) ConfirmEmail(now time.Time) {
	if m.EmailUnconfirmed != "" {
		m.Email = m.EmailUnconfirmed
		m.EmailIsJID = m.EmailUnconfirmedIsJID
		m.EmailUnconfirmed = ""
		m.EmailUnconfirmedIsJID = false
	}
	m.EmailConfirmationToken = ""
	m.SetEmailConfirmedAt(now)

	if !m.IsConfirmed() {
		m.SetConfirmedAt(now)
	}
}

func (m *User) IsConfirmed() bool {
	return m.ConfirmedAt.Valid && !m.ConfirmedAt.Time.IsZero()
}

func (m *User) SetEmailIsJID() {
	m.EmailIsJID = true
	m.EmailUnconfirmedIsJID = true
}
