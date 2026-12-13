package moderation

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/runtime"
)

type Route struct {
	route.RouteController
}

func New(
	rt *runtime.Runtime,
	router fiber.Router,
) (*Route, error) {
	r := new(Route)

	r.Runtime = rt
	r.Router = router
	r.Path = route.For("Moderation").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Get("", r.Index).Name("index")
		base.Get("/"+route.For("ModerationLog").Pathname(), r.Log).Name("log")
	}, r.Path+".")

	return r, nil
}

func page(c fiber.Ctx) int {
	p, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || p < 1 {
		return 1
	}
	return p
}
