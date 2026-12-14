package unsubscribe

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicunsubscribe "xn--gckvb8fzb.com/hyperuplink/logic/root/session/unsubscribe"
)

func (r *Route) Show(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionUnsubscribe")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	token := c.Query("token")
	view, err := logicunsubscribe.Show(req.Context(), r.Runtime, token)
	if err != nil {
		req.SetData("invalid", true)
		return req.Respond()
	}

	req.SetData("token", token)
	req.SetData("unsubscribe", view)
	return req.Respond()
}
