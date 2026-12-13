package post

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Destroy(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostDelete")
	if denied {
		return rerr
	}

	in := new(logicpost.ActionInput)
	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectBack()
	}

	actorID, _ := req.Session.GetUserUUID()
	p, err := logicpost.Destroy(req.Context(), r.Runtime, actorID, req.Perms(), in)
	if ret, rerr := req.RedirectBackOnError(err); ret {
		return rerr
	}

	req.Flash.SetInfo(req.In.Ts("post_deleted"))
	if p.IsTopic() {
		return req.RedirectTo(p.ForumPath())
	}
	return req.RedirectTo(p.TopicPath())
}
