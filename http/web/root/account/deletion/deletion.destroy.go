package deletion

import (
	"errors"
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicdeletion "xn--gckvb8fzb.com/hyperuplink/logic/root/account/deletion"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Destroy(c fiber.Ctx) (err error) {
	myRoute := route.For("AccountDeletion")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.UserRole,
		user.AdminRole,
	); ret {
		return rerr
	}

	frm := new(logicdeletion.DestroyInput)
	if ok := req.ValidateForm(frm, reflect.TypeOf(*frm)); !ok {
		return req.RedirectToRoute(myRoute)
	}

	var usr *user.User
	usr, err = req.GetUser()
	if ret, rerr := req.RedirectToRouteOnError(err, myRoute); ret {
		return rerr
	}

	err = logicdeletion.Destroy(req.Context(), r.Runtime, usr, frm)
	if errors.Is(err, errs.ErrPasswordWrong) || errors.Is(err, errs.ErrOTPCodeWrong) ||
		errors.Is(err, errs.ErrRateLimited) || errors.Is(err, errs.ErrLastAdmin) {
		req.Flash.SetError(err)
		return req.RedirectToRoute(myRoute)
	}
	if ret, rerr := req.RedirectToRouteOnError(err, myRoute); ret {
		return rerr
	}

	req.Session.Forget()
	req.Flash.SetInfo(req.In.Ts("account_deleted"))
	return req.RedirectToRoot()
}
