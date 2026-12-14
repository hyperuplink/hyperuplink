package confirm

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicconfirm "xn--gckvb8fzb.com/hyperuplink/logic/root/session/confirm"
)

func (r *Route) ConfirmCreate(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionConfirm")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	frm := new(logicconfirm.CreateInput)
	if ok := req.ValidateForm(frm, reflect.TypeOf(*frm)); !ok {
		return req.Respond()
	}

	changed, err := logicconfirm.Create(req.Context(), r.Runtime, frm, req.In.Ts("email_changed_subject"))
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	if changed {
		req.Flash.SetInfo(req.In.Ts("address_change_confirmed"))
		if _, signedIn := req.Session.GetUserID(); signedIn {
			return req.RedirectToRouteID("AccountAddress")
		}
		return req.RedirectToRouteID("SessionSignin")
	}

	req.Flash.SetInfo(req.In.Ts("confirm_success"))
	return req.RedirectToRouteID("SessionSignin")
}
