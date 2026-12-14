package users

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) BanShow(c fiber.Ctx) (err error) {
	myRoute := route.For("AdminUsersBan")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.AdminRole,
	); ret {
		return rerr
	}

	view, err := logicusers.BanShow(req.Context(), r.Runtime, req.Perms(), &logicusers.BanInput{
		ID:     c.Query("user"),
		Target: c.Query("target"),
		Post:   c.Query("post"),
	})
	if ret, rerr := req.RedirectBackOnError(err); ret {
		return rerr
	}

	req.SetData("banned", view.User)
	req.SetData("post", view.Post)

	return req.Respond()
}
