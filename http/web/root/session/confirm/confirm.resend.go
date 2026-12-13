package confirm

import (
	"errors"
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	logicconfirm "xn--gckvb8fzb.com/hyperuplink/logic/root/session/confirm"
)

func (r *Route) ConfirmResendShow(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionConfirmResend")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	return req.Respond()
}

func (r *Route) ConfirmResendCreate(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionConfirmResend")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	frm := new(logicconfirm.ResendInput)
	if ok := req.ValidateForm(frm, reflect.TypeOf(*frm)); !ok {
		return req.Respond()
	}

	err = logicconfirm.Resend(req.Context(), r.Runtime, frm,
		req.In.Ts("signup_confirmation_subject"),
		route.For("SessionConfirm").AsURL(),
	)
	if err != nil {
		var fe *logicsession.FieldError
		if errors.As(err, &fe) {
			req.Flash.SetErrorsMap(map[string]error{fe.Field: fe.Err})
			req.Form.Set(frm)
			return req.Respond()
		}
		if ret, rerr := req.RespondOnError(err); ret {
			return rerr
		}
	}

	req.Flash.SetInfo(req.In.Ts("confirm_resend_sent"))
	return req.RedirectToRouteID("SessionConfirm")
}
