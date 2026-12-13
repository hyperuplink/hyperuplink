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

	err = logicconfirm.Create(req.Context(), r.Runtime, frm)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	req.Flash.SetInfo(req.In.Ts("confirm_success"))
	return req.RedirectToRouteID("SessionSignin")
}
