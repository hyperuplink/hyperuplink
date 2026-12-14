package provider

import (
	"github.com/gofiber/fiber/v3"
	goth_fiber "github.com/shareed2k/goth_fiber/v2"
)

func (r *Route) Show(c fiber.Ctx) (err error) {
	c.Request().URI().QueryArgs().Del("state")
	c.Request().URI().QueryArgs().Del("provider")
	return goth_fiber.BeginAuthHandler(c)
}
