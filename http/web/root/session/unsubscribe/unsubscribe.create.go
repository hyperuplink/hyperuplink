package unsubscribe

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicunsubscribe "xn--gckvb8fzb.com/hyperuplink/logic/root/session/unsubscribe"
)

func (r *Route) Create(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionUnsubscribe")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	frm := new(logicunsubscribe.CreateInput)
	if ok := req.ValidateForm(frm, reflect.TypeOf(*frm)); !ok {
		req.SetData("invalid", true)
		return req.Respond()
	}

	if err = logicunsubscribe.Create(req.Context(), r.Runtime, frm); err != nil {
		if ret, rerr := req.RespondOnError(err); ret {
			return rerr
		}
	}

	if frm.Scope == logicunsubscribe.ScopeAll {
		req.Flash.SetInfo(req.In.Ts("unsubscribe_all_done"))
	} else {
		req.Flash.SetInfo(req.In.Ts("unsubscribe_topic_done"))
	}
	return req.RedirectToRoot()
}
