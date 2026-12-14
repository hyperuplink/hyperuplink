package topics

import (
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/http/api/problem"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	"xn--gckvb8fzb.com/hyperuplink/http/api/root/topics/replies"
	"xn--gckvb8fzb.com/hyperuplink/http/api/root/topics/votes"
	logicnewpost "xn--gckvb8fzb.com/hyperuplink/logic/root/newpost"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

type Route struct {
	route.RouteController
}

type TopicUpdateBody struct {
	Revision      *int      `json:"revision" validate:"required"`
	Name          *string   `json:"name" validate:"omitempty,min=1,max=78"`
	Text          *string   `json:"text" validate:"omitempty,min=1,max=65536"`
	AttachmentIDs *[]string `json:"attachment_ids" validate:"omitempty,max=4,dive,uuid"`
	Reason        string    `json:"reason" validate:"omitempty,max=256"`
}

type ModerationBody struct {
	Reason string `json:"reason" validate:"omitempty,max=256"`
}

type ToggleBody struct {
	On     bool   `json:"on"`
	Reason string `json:"reason" validate:"omitempty,max=256"`
}

type MoveBody struct {
	ForumID string `json:"forum_id" validate:"required,uuid"`
	Reason  string `json:"reason" validate:"omitempty,max=256"`
}

type TopicCreateBody struct {
	logicnewpost.CreateInput
	AttachmentIDs []string `json:"attachment_ids" validate:"omitempty,max=4,dive,uuid"`
}

func New(
	rt *runtime.Runtime,
	router fiber.Router,
) (*Route, error) {
	r := new(Route)

	r.Runtime = rt
	r.Router = router
	r.Path = route.For("APIV1Topics").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Get("", r.Index).Name("index")
		base.Post("", r.Create).Name("create")

		base.Route("/"+route.For("APIV1Topic").Pathname(), func(member fiber.Router) {
			member.Get("", r.Show).Name("show")
			member.Patch("", r.Update).Name("update")
			member.Delete("", r.Destroy).Name("destroy")
			member.Post("/"+route.For("APIV1TopicRestore").Pathname(), r.Restore).Name("restore")
			member.Post("/"+route.For("APIV1TopicSpam").Pathname(), r.Spam).Name("spam")
			member.Post("/"+route.For("APIV1TopicApprove").Pathname(), r.Approve).Name("approve")
			member.Post("/"+route.For("APIV1TopicDismiss").Pathname(), r.Dismiss).Name("dismiss")
			member.Post("/"+route.For("APIV1TopicLock").Pathname(), r.Lock).Name("lock")
			member.Post("/"+route.For("APIV1TopicPin").Pathname(), r.Pin).Name("pin")
			member.Post("/"+route.For("APIV1TopicMove").Pathname(), r.Move).Name("move")

			repliesRoute, err := replies.New(r.Runtime, member)
			r.Runtime.NilOrDie(err)
			r.Routes = append(r.Routes, repliesRoute)

			votesRoute, err := votes.New(r.Runtime, member)
			r.Runtime.NilOrDie(err)
			r.Routes = append(r.Routes, votesRoute)
		}, "topic.")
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

func locator(c fiber.Ctx) logicpost.Locator {
	return logicpost.Locator{Target: "topic", ID: c.Params("topic")}
}

func reasonTooLong(req *request.Request, reason string) (bool, error) {
	if utf8.RuneCountInString(reason) > 256 {
		return true, req.RespondProblem(problem.Validation(map[string][]string{"reason": {"max"}}))
	}
	return false, nil
}
