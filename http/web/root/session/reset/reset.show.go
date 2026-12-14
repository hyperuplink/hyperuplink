package reset

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicreset "xn--gckvb8fzb.com/hyperuplink/logic/root/session/reset"
)

func (r *Route) Show(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionReset")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	if token := c.Query("token"); token != "" {
		req.Form.Set(&logicreset.CreateInput{Token: token})
	}

	return req.Respond()
}
