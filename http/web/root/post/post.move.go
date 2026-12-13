package post

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Move(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostMove")
	if denied {
		return rerr
	}

	in := new(logicpost.MoveInput)
	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectBack()
	}

	actorID, _ := req.Session.GetUserUUID()
	_, err = logicpost.Move(req.Context(), r.Runtime, actorID, req.Perms(), in)
	return r.done(req, err, "post_move_done")
}
