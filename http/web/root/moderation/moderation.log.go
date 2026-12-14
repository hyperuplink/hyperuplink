package moderation

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request/site"
	logicmoderation "xn--gckvb8fzb.com/hyperuplink/logic/root/moderation"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Log(c fiber.Ctx) (err error) {
	myRoute := route.For("ModerationLog")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.UserRole,
		user.AdminRole,
	); ret {
		return rerr
	}

	active := req.Page()
	log, err := logicmoderation.Log(req.Context(), r.Runtime, req.Perms(), active)
	if ret, rerr := req.RedirectToRootOnError(err); ret {
		return rerr
	}

	req.Site.SetPager(site.NewPager(log.Pages, logicmoderation.PerPage, active))
	req.SetData("entries", log.Entries)

	return req.Respond()
}
