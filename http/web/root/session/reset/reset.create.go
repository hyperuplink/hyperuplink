package reset

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicreset "xn--gckvb8fzb.com/hyperuplink/logic/root/session/reset"
)

func (r *Route) Create(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionReset")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	frm := new(logicreset.CreateInput)
	if ok := req.ValidateForm(frm, reflect.TypeOf(*frm)); !ok {
		req.Form.Set(&logicreset.CreateInput{Token: frm.Token})
		return req.Respond()
	}

	err = logicreset.Create(req.Context(), r.Runtime, frm, c.IP())
	if err != nil {
		req.Form.Set(&logicreset.CreateInput{Token: frm.Token})
	}
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	req.Flash.SetInfo(req.In.Ts("password_reset_done"))
	return req.RedirectToRouteID("SessionSignin")
}
