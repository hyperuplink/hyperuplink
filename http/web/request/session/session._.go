package session

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type Session struct {
	c           fiber.Ctx
	currentUser *user.User
}

func New(c fiber.Ctx) *Session {
	s := new(Session)
	s.c = c

	return s
}

func (s *Session) GetID() string {
	sess := session.FromContext(s.c)
	if sess == nil {
		return ""
	}
	return sess.ID()
}

func (s *Session) Set(authProvider string, userId string, credentials string) error {
	sess := session.FromContext(s.c)
	if sess == nil {
		return errs.ErrInternal
	}

	if err := sess.Reset(); err != nil {
		return err
	}

	sess.Set("auth_provider", authProvider)
	sess.Set("user_id", userId)
	sess.Set("credentials", credentials)

	return nil
}

func (s *Session) GetCredentials() (string, bool) {
	sess := session.FromContext(s.c)
	if sess == nil {
		return "", false
	}
	stamp, ok := sess.Get("credentials").(string)
	return stamp, ok && stamp != ""
}

func (s *Session) Current(usr *user.User) bool {
	stamp, ok := s.GetCredentials()
	return ok && stamp == usr.CredentialsStamp()
}

func (s *Session) SetCredentials(credentials string) {
	if sess := session.FromContext(s.c); sess != nil {
		sess.Set("credentials", credentials)
	}
}

func (s *Session) GetProvider() (string, bool) {
	sess := session.FromContext(s.c)
	if sess == nil {
		return "", false
	}

	authProvider := sess.Get("auth_provider")
	if authProvider == nil || authProvider.(string) == "" {
		return "", false
	}

	return authProvider.(string), true
}

func (s *Session) GetUserID() (string, bool) {
	sess := session.FromContext(s.c)
	if sess == nil {
		return "", false
	}

	userID := sess.Get("user_id")

	if userID == nil || userID.(string) == "" {
		return "", false
	}

	return userID.(string), true
}

func (s *Session) GetUserUUID() (uuID uuid.UUID, ok bool) {
	var userID string
	var err error

	if userID, ok = s.GetUserID(); !ok {
		return uuID, false
	}

	if uuID, err = uuid.Parse(userID); err != nil {
		return uuID, false
	}

	return uuID, true
}

func (s *Session) Reset() error {
	sess := session.FromContext(s.c)
	if sess == nil {
		return nil
	}

	return sess.Reset()
}

func (s *Session) Forget() {
	sess := session.FromContext(s.c)
	if sess == nil {
		return
	}

	sess.Delete("user_id")
	sess.Delete("auth_provider")
	sess.Delete("credentials")
}

func (s *Session) Destroy() error {
	sess := session.FromContext(s.c)
	if sess == nil {
		return nil
	}

	return sess.Destroy()
}

func (s *Session) IsLoggedIn() bool {
	if _, ok := s.GetUserID(); !ok {
		return false
	}

	return true
}

func (s *Session) SetSignupShownAt(at time.Time) {
	if sess := session.FromContext(s.c); sess != nil {
		sess.Set("signup_shown_at", strconv.FormatInt(at.UnixMilli(), 10))
	}
}

func (s *Session) GetSignupShownAt() (time.Time, bool) {
	sess := session.FromContext(s.c)
	if sess == nil {
		return time.Time{}, false
	}
	raw, ok := sess.Get("signup_shown_at").(string)
	if !ok {
		return time.Time{}, false
	}
	ms, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	return time.UnixMilli(ms), true
}

func (s *Session) ClearSignupShownAt() {
	if sess := session.FromContext(s.c); sess != nil {
		sess.Delete("signup_shown_at")
	}
}
