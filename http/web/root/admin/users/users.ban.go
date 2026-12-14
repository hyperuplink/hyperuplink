package users

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Ban(c fiber.Ctx) (err error) {
	myRoute := route.For("AdminUsersBan")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.AdminRole,
	); ret {
		return rerr
	}

	in := new(logicusers.BanInput)
	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectBack()
	}

	actorID, _ := req.Session.GetUserUUID()
	view, err := logicusers.Ban(req.Context(), r.Runtime, actorID, req.Perms(), in)
	if ret, rerr := req.RedirectBackOnError(err); ret {
		return rerr
	}

	req.Flash.SetInfo(req.In.Ts("user_banned"))
	if view.Post != nil {
		return req.RedirectToRoute(route.For("Moderation"))
	}
	return req.RedirectToRoute(route.For("AdminUsers"))
}
