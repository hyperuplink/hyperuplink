package users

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
	r.Path = route.For("AdminUsers").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Get("", r.Index).Name("index")
		base.Post("/confirm", r.Confirm).Name("confirm")
		base.Get("/"+route.For("AdminUsersBan").Pathname(), r.BanShow).Name("ban.show")
		base.Post("/"+route.For("AdminUsersBan").Pathname(), r.Ban).Name("ban")
		base.Post("/unban", r.Unban).Name("unban")
		base.Post("/"+route.For("AdminUsersTwofactor").Pathname(), r.Twofactor).Name("twofactor")
		base.Post("/delete", r.Delete).Name("delete")
	}, r.Path+".")

	return r, nil
}
