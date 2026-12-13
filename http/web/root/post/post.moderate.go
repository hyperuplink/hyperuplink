package post

import (
	"github.com/gofiber/fiber/v3"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Moderate(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostModerate")
	if denied {
		return rerr
	}

	actorID, _ := req.Session.GetUserUUID()
	view, err := logicpost.Moderate(req.Context(), r.Runtime, actorID, req.Perms(), locator(c))
	if ret, rerr := req.RedirectToRootOnError(err); ret {
		return rerr
	}

	req.SetData("post", view.Post)
	req.SetData("revisions", view.Revisions)
	req.SetData("forums", view.Forums)
	req.SetData("open_reports", view.OpenReports)

	return req.Respond()
}
