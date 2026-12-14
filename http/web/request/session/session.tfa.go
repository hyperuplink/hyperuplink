package session

import (
	"strconv"

	"github.com/gofiber/fiber/v3/middleware/session"
)

const (
	pending2FAProviderKey = "pending_2fa_provider"
	pending2FAUserIDKey   = "pending_2fa_user_id"
	pending2FAAttemptsKey = "pending_2fa_attempts"
	pending2FACredentials = "pending_2fa_credentials"
)

func (s *Session) SetPending2FA(authProvider, userID string, credentials string) {
	sess := session.FromContext(s.c)
	if sess == nil {
		return
	}
	sess.Set(pending2FAProviderKey, authProvider)
	sess.Set(pending2FAUserIDKey, userID)
	sess.Set(pending2FACredentials, credentials)
	sess.Delete(pending2FAAttemptsKey)
}

func (s *Session) GetPending2FA() (userID string, authProvider string, credentials string, ok bool) {
	sess := session.FromContext(s.c)
	if sess == nil {
		return "", "", "", false
	}

	uid, uok := sess.Get(pending2FAUserIDKey).(string)
	prov, pok := sess.Get(pending2FAProviderKey).(string)
	cred, cok := sess.Get(pending2FACredentials).(string)
	if !uok || !pok || !cok || uid == "" || prov == "" || cred == "" {
		return "", "", "", false
	}

	return uid, prov, cred, true
}

func (s *Session) ClearPending2FA() {
	sess := session.FromContext(s.c)
	if sess == nil {
		return
	}
	sess.Delete(pending2FAProviderKey)
	sess.Delete(pending2FAUserIDKey)
	sess.Delete(pending2FACredentials)
	sess.Delete(pending2FAAttemptsKey)
}

func (s *Session) IncrementPending2FAAttempts() int {
	sess := session.FromContext(s.c)
	if sess == nil {
		return 0
	}

	var n int
	if v, ok := sess.Get(pending2FAAttemptsKey).(string); ok {
		n, _ = strconv.Atoi(v)
	}
	n++
	sess.Set(pending2FAAttemptsKey, strconv.Itoa(n))

	return n
}
