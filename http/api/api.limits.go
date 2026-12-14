package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/api/problem"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
)

const (
	limitWindow    = time.Minute
	limitKeyPrefix = "ratelimit:"
)

func (srv *API) limitFor(c fiber.Ctx) int {
	if request.PrincipalFrom(c).IsGuest() {
		return srv.cfg.RateLimitGuest
	}

	return srv.cfg.RateLimitUser
}

func limitKey(c fiber.Ctx) string {
	if p := request.PrincipalFrom(c); p.Key != nil {
		return limitKeyPrefix + "key:" + p.Key.ID.String()
	}

	return limitKeyPrefix + "ip:" + gh.AddressKey(c.IP())
}

func addressKey(c fiber.Ctx) string {
	return limitKeyPrefix + "address:" + gh.AddressKey(c.IP())
}

func (srv *API) addressLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Storage:    srv.storage,
		Expiration: limitWindow,
		Next: func(c fiber.Ctx) bool {
			return srv.cfg.RateLimitAddress <= 0
		},
		MaxFunc: func(c fiber.Ctx) int {
			return srv.cfg.RateLimitAddress
		},
		KeyGenerator: addressKey,
		LimitReached: limitReached,
	})
}

func limitReached(c fiber.Ctx) error {
	return problem.Respond(c, problem.From(errs.ErrRateLimited))
}

func authKey(c fiber.Ctx) string {
	var body struct {
		Username string `json:"username"`
	}
	username := "-"
	if json.Unmarshal(c.Body(), &body) == nil && body.Username != "" {
		sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(body.Username))))
		username = hex.EncodeToString(sum[:])
	}

	return limitKeyPrefix + "auth:" + gh.AddressKey(c.IP()) + ":" + username
}

func (srv *API) authLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Storage:    srv.storage,
		Expiration: limitWindow,
		Next: func(c fiber.Ctx) bool {
			return c.Method() != fiber.MethodPost || srv.cfg.RateLimitAuth <= 0
		},
		MaxFunc: func(c fiber.Ctx) int {
			return srv.cfg.RateLimitAuth
		},
		KeyGenerator: authKey,
		LimitReached: limitReached,
	})
}

func (srv *API) limiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Storage:    srv.storage,
		Expiration: limitWindow,
		Next: func(c fiber.Ctx) bool {
			return srv.limitFor(c) <= 0
		},
		MaxFunc:      srv.limitFor,
		KeyGenerator: limitKey,
		LimitReached: limitReached,
	})
}
