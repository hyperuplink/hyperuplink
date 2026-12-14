package moderation

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request/site"
	logicmoderation "xn--gckvb8fzb.com/hyperuplink/logic/root/moderation"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) Index(c fiber.Ctx) (err error) {
	myRoute := route.For("Moderation")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.UserRole,
		user.AdminRole,
	); ret {
		return rerr
	}

	resolved := c.Query("resolved") == "1"
	active := req.Page()
	queue, err := logicmoderation.Index(req.Context(), r.Runtime, req.Perms(), resolved, active)
	if ret, rerr := req.RedirectToRootOnError(err); ret {
		return rerr
	}

	req.Site.SetPager(site.NewPager(queue.Pages, logicmoderation.PerPage, active))
	req.SetData("reports", queue.Reports)
	req.SetData("held_topics", queue.HeldTopics)
	req.SetData("held_replies", queue.HeldReplies)
	req.SetData("resolved", resolved)
	req.SetData("total", int(queue.Total))

	return req.Respond()
}
