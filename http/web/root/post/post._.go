package post

import (
	"slices"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

const keepField = "keep_attachments"

type Route struct {
	route.RouteController
}

func New(
	rt *runtime.Runtime,
	router fiber.Router,
) (*Route, error) {
	r := new(Route)

	r.Runtime = rt
	r.Router = router
	r.Path = route.For("Post").Pathname()
	r.Env = route.NewEnv()

	r.Router.Route("/"+r.Path, func(base fiber.Router) {
		base.Get("/"+route.For("PostEdit").Pathname(), r.Edit).Name("edit")
		base.Post("/"+route.For("PostEdit").Pathname(), r.Update).Name("update")
		base.Get("/"+route.For("PostDelete").Pathname(), r.Delete).Name("delete")
		base.Post("/"+route.For("PostDelete").Pathname(), r.Destroy).Name("destroy")
		base.Get("/"+route.For("PostModerate").Pathname(), r.Moderate).Name("moderate")
		base.Post("/"+route.For("PostRestore").Pathname(), r.Restore).Name("restore")
		base.Post("/"+route.For("PostSpam").Pathname(), r.Spam).Name("spam")
		base.Post("/"+route.For("PostDismiss").Pathname(), r.Dismiss).Name("dismiss")
		base.Post("/"+route.For("PostApprove").Pathname(), r.Approve).Name("approve")
		base.Post("/"+route.For("PostLock").Pathname(), r.Lock).Name("lock")
		base.Post("/"+route.For("PostPin").Pathname(), r.Pin).Name("pin")
		base.Post("/"+route.For("PostMove").Pathname(), r.Move).Name("move")
	}, r.Path+".")

	return r, nil
}

func (r *Route) request(c fiber.Ctx, id string) (req *request.Request, denied bool, err error) {
	myRoute := route.For(id)
	req = request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL()+"/index",
		myRoute.AsTitle())

	denied, err = req.AccessControl(user.UserRole, user.AdminRole)
	return req, denied, err
}

func locator(c fiber.Ctx) logicpost.Locator {
	return logicpost.Locator{Target: c.Query("target"), ID: c.Query("id")}
}

func kept(c fiber.Ctx, current []uuid.UUID) []uuid.UUID {
	var values []string
	if form, err := c.MultipartForm(); err == nil {
		values = form.Value[keepField]
	} else {
		for _, v := range c.Request().PostArgs().PeekMulti(keepField) {
			values = append(values, string(v))
		}
	}

	keep := make([]uuid.UUID, 0, len(current))
	for _, id := range current {
		if slices.Contains(values, id.String()) {
			keep = append(keep, id)
		}
	}
	return keep
}

func (r *Route) done(req *request.Request, err error, info string) error {
	if ret, rerr := req.RedirectBackOnError(err); ret {
		return rerr
	}
	req.Flash.SetInfo(req.In.Ts(info))
	return req.RedirectBack()
}
