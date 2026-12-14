package notifications

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicnotifications "xn--gckvb8fzb.com/hyperuplink/logic/root/account/notifications"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Update(c fiber.Ctx) (err error) {
	myRoute := route.For("AccountNotifications")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.UserRole,
		user.AdminRole,
	); ret {
		return rerr
	}

	in := new(logicnotifications.UpdateInput)
	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectBack()
	}

	usr, err := req.GetUser()
	if ret, rerr := req.RedirectBackOnError(err); ret {
		return rerr
	}

	err = logicnotifications.Update(req.Context(), r.Runtime, usr, in)
	if ret, rerr := req.RedirectBackOnError(err); ret {
		return rerr
	}

	if in.On {
		req.Flash.SetInfo(req.In.Ts("topic_notifications_on"))
	} else {
		req.Flash.SetInfo(req.In.Ts("topic_notifications_off"))
	}
	return req.RedirectBack()
}
