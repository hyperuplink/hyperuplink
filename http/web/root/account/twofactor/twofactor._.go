package twofactor

import (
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
	r.Path = route.For("AccountTwofactor").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Get("", r.Index).Name("show")
		base.Post("enable", r.Enable).Name("enable")
		base.Post("disable", r.Disable).Name("disable")
		base.Post("/"+route.For("AccountTwofactorRecovery").Pathname(), r.Recovery).Name("recovery")
	}, r.Path+".")

	return r, nil
}
