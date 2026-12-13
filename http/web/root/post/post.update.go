package post

import (
	"errors"
	"net/url"
	"reflect"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/http/web/helpers"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func (r *Route) Update(c fiber.Ctx) (err error) {
	req, denied, rerr := r.request(c, "PostEdit")
	if denied {
		return rerr
	}

	in := new(logicpost.UpdateInput)
	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.RedirectBack()
	}

	actorID, _ := req.Session.GetUserUUID()
	p, err := logicpost.Update(req.Context(), r.Runtime, actorID, req.Perms(), in,
		func(current []uuid.UUID) ([]uuid.UUID, error) {
			added, aerr := helpers.ProcessAttachments(r.Runtime, c, actorID)
			if aerr != nil {
				return nil, aerr
			}
			return append(kept(c, current), added...), nil
		},
	)
	if errors.Is(err, errs.ErrPostEditedMeanwhile) {
		current, cerr := logicpost.Edit(req.Context(), r.Runtime, actorID, req.Perms(),
			logicpost.Locator{Target: in.Target, ID: in.ID})
		if cerr == nil {
			current.Name, current.Text = in.Name, in.Text
			req.Flash.SetError(err)
			req.SetData("post", current)
			req.SetData("can_moderate", current.CanModerate(req.Perms()))
			return req.Respond()
		}
	}
	if err != nil {
		if errors.Is(err, errs.ErrNoRows) || errors.Is(err, errs.ErrForbidden) {
			return req.RedirectToRoot()
		}
		req.Flash.SetError(err)
		return req.RedirectTo("post/edit?" + url.Values{"target": {in.Target}, "id": {in.ID}}.Encode())
	}

	req.Flash.SetInfo(req.In.Ts("post_edited"))
	return req.RedirectTo(p.Path())
}
