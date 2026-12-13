package confirm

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
	r.Path = route.For("SessionConfirm").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Get("/",
			r.ConfirmShow).Name("confirm.show")
		base.Post("/",
			r.ConfirmCreate).Name("confirm.create")

		base.Get("/"+route.For("SessionConfirmResend").Pathname(),
			r.ConfirmResendShow).Name("confirm.resend.show")
		base.Post("/"+route.For("SessionConfirmResend").Pathname(),
			r.ConfirmResendCreate).Name("confirm.resend.create")
	}, r.Path+".")

	return r, nil
}
