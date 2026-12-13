package replies

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/runtime"
)

type Route struct {
	route.RouteController
}

type ReplyCreateBody struct {
	Text          string   `json:"text" validate:"required,min=1,max=65536"`
	ParentID      string   `json:"parent_id" validate:"omitempty,uuid"`
	AttachmentIDs []string `json:"attachment_ids" validate:"omitempty,max=4,dive,uuid"`
}

func New(
	rt *runtime.Runtime,
	router fiber.Router,
) (*Route, error) {
	r := new(Route)

	r.Runtime = rt
	r.Router = router
	r.Path = route.For("APIV1TopicReplies").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Get("", r.Index).Name("index")
		base.Post("", r.Create).Name("create")
	}, r.Path+".")

	return r, nil
}
