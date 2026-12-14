package replies

import (
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/http/api/problem"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
)

type Route struct {
	route.RouteController
}

type ReplyUpdateBody struct {
	Revision      *int      `json:"revision" validate:"required"`
	Text          *string   `json:"text" validate:"omitempty,min=1,max=65536"`
	AttachmentIDs *[]string `json:"attachment_ids" validate:"omitempty,max=4,dive,uuid"`
	Reason        string    `json:"reason" validate:"omitempty,max=256"`
}

type ReplyModerationBody struct {
	Reason string `json:"reason" validate:"omitempty,max=256"`
}

func New(
	rt *runtime.Runtime,
	router fiber.Router,
) (*Route, error) {
	r := new(Route)

	r.Runtime = rt
	r.Router = router
	r.Path = route.For("APIV1Replies").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Route("/"+route.For("APIV1Reply").Pathname(), func(member fiber.Router) {
			member.Get("", r.Show).Name("show")
			member.Patch("", r.Update).Name("update")
			member.Delete("", r.Destroy).Name("destroy")
			member.Post("/"+route.For("APIV1ReplyRestore").Pathname(), r.Restore).Name("restore")
			member.Post("/"+route.For("APIV1ReplySpam").Pathname(), r.Spam).Name("spam")
			member.Post("/"+route.For("APIV1ReplyApprove").Pathname(), r.Approve).Name("approve")
			member.Post("/"+route.For("APIV1ReplyDismiss").Pathname(), r.Dismiss).Name("dismiss")
		}, "reply.")
	}, r.Path+".")

	return r, nil
}

func bindOptional(req *request.Request, c fiber.Ctx, in any) (bool, error) {
	if len(c.Body()) == 0 {
		return false, nil
	}
	return req.BindJSON(in)
}

func attachmentIDs(raw []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, errs.ErrAttachmentNotFound
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func reasonTooLong(req *request.Request, reason string) (bool, error) {
	if utf8.RuneCountInString(reason) > 256 {
		return true, req.RespondProblem(problem.Validation(map[string][]string{"reason": {"max"}}))
	}
	return false, nil
}
