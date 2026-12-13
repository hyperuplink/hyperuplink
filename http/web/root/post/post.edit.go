package post

import (
	"github.com/gofiber/fiber/v3"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Edit(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostEdit")
	if denied {
		return rerr
	}

	actorID, _ := req.Session.GetUserUUID()
	p, err := logicpost.Edit(req.Context(), r.Runtime, actorID, req.Perms(), locator(c))
	if ret, rerr := req.RedirectToRootOnError(err); ret {
		return rerr
	}

	req.SetData("post", p)
	req.SetData("can_moderate", p.CanModerate(req.Perms()))

	return req.Respond()
}
