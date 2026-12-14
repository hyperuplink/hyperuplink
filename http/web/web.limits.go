package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/session"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/web/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request/flash"
)

const (
	guestSessionsPerAuth = 3
	limitWindow          = time.Minute
	limitPrefix          = "ratelimit:web:"
)

func limitPath(c fiber.Ctx) string {
	return strings.ToLower(strings.Trim(c.Path(), "/"))
}

func sessionUserID(c fiber.Ctx) string {
	sess := session.FromContext(c)
	if sess == nil {
		return ""
	}
	userID, _ := sess.Get("user_id").(string)
	return userID
}

func authLimitPaths() map[string]bool {
	paths := map[string]bool{}
	for _, id := range []string{
		"SessionSignin",
		"SessionSignup",
		"SessionConfirm",
		"SessionConfirmResend",
		"SessionTwofactor",
		"SessionForgot",
		"SessionReset",
		"SessionUnsubscribe",
	} {
		paths[strings.ToLower(route.For(id).AsURL())] = true
	}
	return paths
}

func limitReached(c fiber.Ctx) error {
	_, _, relRoot := helpers.GetPaths(c)
	return c.Redirect().
		With(string(flash.ErrorFlash), errs.ErrRateLimited.Error()).
		Status(fiber.StatusSeeOther).
		To(relRoot + strings.TrimLeft(c.Path(), "/"))
}

func (srv *Web) guestSessionLimiter(opensGuestSession func(c fiber.Ctx) bool) fiber.Handler {
	return limiter.New(limiter.Config{
		Storage:    srv.storage,
		Expiration: limitWindow,
		Next: func(c fiber.Ctx) bool {
			return srv.cfg.RateLimitAuth <= 0 || !opensGuestSession(c)
		},
		MaxFunc: func(c fiber.Ctx) int { return guestSessionsPerAuth * srv.cfg.RateLimitAuth },
		KeyGenerator: func(c fiber.Ctx) string {
			return limitPrefix + "guest:" + gh.AddressKey(c.IP())
		},
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).SendString(http.StatusText(fiber.StatusTooManyRequests))
		},
	})
}

func (srv *Web) limiters() []any {
	authPaths := authLimitPaths()
	searchPath := strings.ToLower(route.For("Search").AsURL())

	isAuth := func(c fiber.Ctx) bool {
		return c.Method() == fiber.MethodPost && authPaths[limitPath(c)]
	}
	signupPaths := map[string]bool{
		strings.ToLower(route.For("SessionSignup").AsURL()):        true,
		strings.ToLower(route.For("SessionConfirmResend").AsURL()): true,
		strings.ToLower(route.For("SessionForgot").AsURL()):        true,
	}

	return []any{
		limiter.New(limiter.Config{
			Storage:    srv.storage,
			Expiration: time.Hour,
			Next: func(c fiber.Ctx) bool {
				return srv.cfg.RateLimitSignup <= 0 ||
					c.Method() != fiber.MethodPost ||
					!signupPaths[limitPath(c)]
			},
			MaxFunc: func(c fiber.Ctx) int { return srv.cfg.RateLimitSignup },
			KeyGenerator: func(c fiber.Ctx) string {
				return limitPrefix + "signup:" + gh.AddressKey(c.IP())
			},
			LimitReached: limitReached,
		}),
		limiter.New(limiter.Config{
			Storage:    srv.storage,
			Expiration: limitWindow,
			Next: func(c fiber.Ctx) bool {
				return srv.cfg.RateLimitAuth <= 0 || !isAuth(c)
			},
			MaxFunc: func(c fiber.Ctx) int { return srv.cfg.RateLimitAuth },
			KeyGenerator: func(c fiber.Ctx) string {
				return limitPrefix + "auth:" + gh.AddressKey(c.IP()) + ":" + limitPath(c)
			},
			LimitReached: limitReached,
		}),
		limiter.New(limiter.Config{
			Storage:    srv.storage,
			Expiration: limitWindow,
			Next: func(c fiber.Ctx) bool {
				return srv.cfg.RateLimitPost <= 0 ||
					c.Method() != fiber.MethodPost ||
					sessionUserID(c) == ""
			},
			MaxFunc: func(c fiber.Ctx) int { return srv.cfg.RateLimitPost },
			KeyGenerator: func(c fiber.Ctx) string {
				return limitPrefix + "post:" + sessionUserID(c)
			},
			LimitReached: limitReached,
		}),
		limiter.New(limiter.Config{
			Storage:    srv.storage,
			Expiration: limitWindow,
			Next: func(c fiber.Ctx) bool {
				return srv.cfg.RateLimitSearch <= 0 ||
					c.Method() != fiber.MethodGet ||
					limitPath(c) != searchPath ||
					strings.TrimSpace(c.Query("q")) == ""
			},
			MaxFunc: func(c fiber.Ctx) int { return srv.cfg.RateLimitSearch },
			KeyGenerator: func(c fiber.Ctx) string {
				if userID := sessionUserID(c); userID != "" {
					return limitPrefix + "search:user:" + userID
				}
				return limitPrefix + "search:ip:" + gh.AddressKey(c.IP())
			},
			LimitReached: limitReached,
		}),
	}
}
