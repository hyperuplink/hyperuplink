package api

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicapi "xn--gckvb8fzb.com/hyperuplink/logic/root/account/api"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Create(c fiber.Ctx) (err error) {
	myRoute := route.For("AccountAPI")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.UserRole,
		user.AdminRole,
	); ret {
		return rerr
	}

	in := new(logicapi.CreateInput)

	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectToRoute(myRoute)
	}

	usr, err := req.GetUser()
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}
	userID := usr.ID

	var secret string
	_, secret, err = logicapi.Create(req.Context(), r.Runtime, usr, in)
	if ret, rerr := req.RespondOnError(err); ret == true {
		return rerr
	}

	keys, err := logicapi.List(req.Context(), r.Runtime, userID)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	req.SetData("apikeys", keys)
	req.SetData("created_secret", secret)

	return req.Respond()
}
