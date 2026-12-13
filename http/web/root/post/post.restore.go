package post

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Restore(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostRestore")
	if denied {
		return rerr
	}

	in := new(logicpost.ActionInput)
	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectBack()
	}

	actorID, _ := req.Session.GetUserUUID()
	_, err = logicpost.Restore(req.Context(), r.Runtime, actorID, req.Perms(), in)
	return r.done(req, err, "post_restore_done")
}
