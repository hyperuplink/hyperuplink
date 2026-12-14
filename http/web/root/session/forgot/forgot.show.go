package forgot

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
)

func (r *Route) Show(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionForgot")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	return req.Respond()
}
