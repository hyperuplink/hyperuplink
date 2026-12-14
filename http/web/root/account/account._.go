package account

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root/account/address"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root/account/api"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root/account/deletion"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root/account/notifications"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root/account/password"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root/account/profile"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root/account/settings"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root/account/twofactor"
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
	r.Path = route.For("Account").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Get("", r.Index).Name("index")

		accountProfileRoute, err := profile.New(r.Runtime, base)
		r.Runtime.NilOrDie(err)
		r.Routes = append(r.Routes, accountProfileRoute)

		accountSettingsRoute, err := settings.New(r.Runtime, base)
		r.Runtime.NilOrDie(err)
		r.Routes = append(r.Routes, accountSettingsRoute)

		accountAddressRoute, err := address.New(r.Runtime, base)
		r.Runtime.NilOrDie(err)
		r.Routes = append(r.Routes, accountAddressRoute)

		accountPasswordRoute, err := password.New(r.Runtime, base)
		r.Runtime.NilOrDie(err)
		r.Routes = append(r.Routes, accountPasswordRoute)

		accountTwofactorRoute, err := twofactor.New(r.Runtime, base)
		r.Runtime.NilOrDie(err)
		r.Routes = append(r.Routes, accountTwofactorRoute)

		accountAPIRoute, err := api.New(r.Runtime, base)
		r.Runtime.NilOrDie(err)
		r.Routes = append(r.Routes, accountAPIRoute)

		accountDeletionRoute, err := deletion.New(r.Runtime, base)
		r.Runtime.NilOrDie(err)
		r.Routes = append(r.Routes, accountDeletionRoute)

		accountNotificationsRoute, err := notifications.New(r.Runtime, base)
		r.Runtime.NilOrDie(err)
		r.Routes = append(r.Routes, accountNotificationsRoute)
	}, r.Path+".")

	return r, nil
}
