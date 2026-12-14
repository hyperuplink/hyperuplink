package forgot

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
	logicforgot "xn--gckvb8fzb.com/hyperuplink/logic/root/session/forgot"
)

func (r *Route) Create(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionForgot")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	frm := new(logicforgot.CreateInput)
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
	subject := req.In.Ts("password_reset_subject")
	resetPath := route.For("SessionReset").AsURL()
	helpers.Background(r.Runtime, "forgot", func(ctx context.Context) error {
		return logicforgot.Create(ctx, r.Runtime, &in, subject, resetPath)
	})

	req.Flash.SetInfo(req.In.Ts("password_reset_sent"))
	return req.RedirectToRouteID("SessionReset")
}
