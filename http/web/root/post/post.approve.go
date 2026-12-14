package post

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/notify"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Approve(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostApprove")
	if denied {
		return rerr
	}

	in := new(logicpost.ActionInput)
	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectBack()
	}

	actorID, _ := req.Session.GetUserUUID()
	p, err := logicpost.Approve(req.Context(), r.Runtime, actorID, req.Perms(), in)
	if err == nil {
		notify.Approved(req.Context(), r.Runtime, p, req.In.Ts("reply_notification_subject"))
	}
	return r.done(req, err, "post_approve_done")
}
