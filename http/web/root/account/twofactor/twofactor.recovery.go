package twofactor

import (
	"errors"
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logictwofactor "xn--gckvb8fzb.com/hyperuplink/logic/root/account/twofactor"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Recovery(c fiber.Ctx) (err error) {
	myRoute := route.For("AccountTwofactor")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.UserRole,
		user.AdminRole,
	); ret {
		return rerr
	}

	var usr *user.User
	usr, err = req.GetUser()
	if ret, rerr := req.RedirectToRouteOnError(err, myRoute); ret {
		return rerr
	}

	frm := new(logictwofactor.RecoveryInput)
	if ok := req.ValidateForm(frm, reflect.TypeOf(*frm)); !ok {
		return req.RedirectToRoute(myRoute)
	}

	codes, err := logictwofactor.Recovery(req.Context(), r.Runtime, usr, frm)
	if errors.Is(err, errs.ErrPasswordWrong) || errors.Is(err, errs.ErrRateLimited) {
		req.Flash.SetError(err)
		return req.RedirectToRoute(myRoute)
	}
	if ret, rerr := req.RedirectToRouteOnError(err, myRoute); ret {
		return rerr
	}

	req.SetData("user", usr)
	req.SetData("recovery_codes", codes)
	req.SetData("recovery_left", len(codes))
	return req.Respond()
}
