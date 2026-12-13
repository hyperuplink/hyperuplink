package post

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Lock(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostLock")
	if denied {
		return rerr
	}

	in := new(logicpost.ToggleInput)
	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectBack()
	}

	actorID, _ := req.Session.GetUserUUID()
	_, err = logicpost.Lock(req.Context(), r.Runtime, actorID, req.Perms(), in)
	return r.done(req, err, "post_lock_done")
}
