package confirm

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicconfirm "xn--gckvb8fzb.com/hyperuplink/logic/root/session/confirm"
)

func (r *Route) ConfirmShow(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionConfirm")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	if token := c.Query("token"); token != "" {
		req.Form.Set(&logicconfirm.CreateInput{Token: token})
	}

	return req.Respond()
}
