package users

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Twofactor(c fiber.Ctx) (err error) {
	myRoute := route.For("AdminUsers")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.AdminRole,
	); ret {
		return rerr
	}

	in := new(logicusers.UserInput)

	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectToRoute(myRoute)
	}

	actorID, _ := req.Session.GetUserUUID()
	err = logicusers.ResetTwofactor(req.Context(), r.Runtime, actorID, in, req.In.Ts("twofactor_reset_subject"))
	if ret, rerr := req.RedirectBackOnError(err); ret {
		return rerr
	}

	return req.RedirectBack()
}
