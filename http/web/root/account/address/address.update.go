package address

import (
	"errors"
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicaddress "xn--gckvb8fzb.com/hyperuplink/logic/root/account/address"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Update(c fiber.Ctx) (err error) {
	myRoute := route.For("AccountAddress")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.UserRole,
		user.AdminRole,
	); ret {
		return rerr
	}

	frm := new(logicaddress.UpdateInput)
	if ok := req.ValidateForm(frm, reflect.TypeOf(*frm)); !ok {
		return req.RedirectToRoute(myRoute)
	}

	var usr *user.User
	usr, err = req.GetUser()
	if ret, rerr := req.RedirectToRouteOnError(err, myRoute); ret {
		return rerr
	}

	err = logicaddress.Update(req.Context(), r.Runtime, usr, frm,
		req.In.Ts("email_change_subject"),
		req.In.Ts("email_change_requested_subject"),
		route.For("SessionConfirm").AsURL(),
	)
	var fe *logicsession.FieldError
	if errors.As(err, &fe) || errors.Is(err, errs.ErrValidation) ||
		errors.Is(err, errs.ErrPasswordWrong) || errors.Is(err, errs.ErrRateLimited) ||
		errors.Is(err, errs.ErrOTPCodeWrong) {
		req.Flash.SetError(err)
		return req.RedirectToRoute(myRoute)
	}
	if ret, rerr := req.RedirectToRouteOnError(err, myRoute); ret {
		return rerr
	}

	req.Flash.SetInfo(req.In.Ts("address_change_sent"))
	return req.RedirectToRoute(myRoute)
}
