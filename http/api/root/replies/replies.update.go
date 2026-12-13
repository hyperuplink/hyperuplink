package replies

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Edit a reply
// @Description	Changes the text or the attachments of a reply. revision is the
// @Description	reply's revision the client last read, and a save against a newer one
// @Description	is err_post_edited_meanwhile. Fields that are left out keep their
// @Description	value. Authors edit their replies while they may write and the topic
// @Description	isn't locked, and moderators of the category edit any reply in it.
// @Tags			board
// @Accept			json
// @Produce		json
// @Param			reply	path		string					true	"Reply UUID or short id"
// @Param			request	body		replies.ReplyUpdateBody	true	"The changes"
// @Success		200		{object}	object{reply=view.Reply}
// @Failure		401		{object}	problem.Problem
// @Failure		403		{object}	problem.Problem
// @Failure		404		{object}	problem.Problem
// @Failure		409		{object}	problem.Problem
// @Failure		422		{object}	problem.Problem
// @Security		BearerAuth
// @Router			/replies/{reply} [patch]
func (r *Route) Update(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(ReplyUpdateBody)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	loc := logicpost.Locator{Target: "reply", ID: c.Params("reply")}
	current, err := logicpost.Edit(req.Context(), r.Runtime, req.User().ID, req.Perms(), loc)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	update := &logicpost.UpdateInput{
		Target:   "reply",
		ID:       current.ID.String(),
		Revision: *in.Revision,
		Text:     current.Text,
		Reason:   in.Reason,
	}
	if in.Text != nil {
		update.Text = *in.Text
	}

	p, err := logicpost.Update(req.Context(), r.Runtime, req.User().ID, req.Perms(), update,
		func(cur []uuid.UUID) ([]uuid.UUID, error) {
			if in.AttachmentIDs == nil {
				return cur, nil
			}
			return attachmentIDs(*in.AttachmentIDs)
		},
	)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	fresh, err := logicpost.Resolve(req.Context(), r.Runtime, req.Perms(),
		logicpost.Locator{Target: "reply", ID: p.ID.String()})
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	m := req.Views()
	m.PrefetchAttachments(fresh.AttachmentIDs)

	return req.Respond(fiber.Map{
		"reply": m.Reply(fresh.Reply, fresh.Topic.CategorySlug, fresh.Topic.ForumSlug, fresh.Topic.Slug),
	})
}
