package post

import (
	"github.com/gofiber/fiber/v3"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Delete(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostDelete")
	if denied {
		return rerr
	}

	actorID, _ := req.Session.GetUserUUID()
	p, err := logicpost.Delete(req.Context(), r.Runtime, actorID, req.Perms(), locator(c))
	if ret, rerr := req.RedirectBackOnError(err); ret {
		return rerr
	}

	req.SetData("post", p)
	req.SetData("can_moderate", p.CanModerate(req.Perms()))

	return req.Respond()
}
