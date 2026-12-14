package confirm

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/helpers"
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

	err = logicsession.ValidateAnyAddress(req.Context(), r.Runtime, frm.Address)
	var fe *logicsession.FieldError
	if errors.As(err, &fe) {
		req.Flash.SetErrorsMap(map[string]error{fe.Field: fe.Err})
		req.Form.Set(frm)
		return req.Respond()
	}
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	in := *frm
	in.Address = strings.Clone(frm.Address)
	subject := req.In.Ts("signup_confirmation_subject")
	confirmPath := route.For("SessionConfirm").AsURL()
	helpers.Background(r.Runtime, "resend", func(ctx context.Context) error {
		return logicconfirm.Resend(ctx, r.Runtime, &in, subject, confirmPath)
	})

	req.Flash.SetInfo(req.In.Ts("confirm_resend_sent"))
	return req.RedirectToRouteID("SessionConfirm")
}
