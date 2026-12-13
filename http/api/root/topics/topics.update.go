package topics

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Edit a topic
// @Description	Changes the name, the text or the attachments of a topic. revision is
// @Description	the topic's revision the client last read, and a save against a newer
// @Description	one is err_post_edited_meanwhile. Fields that are left out keep their
// @Description	value, and attachment_ids replaces the list when it's given. Authors
// @Description	edit their topics while they may write and the topic isn't locked,
// @Description	and moderators of the category edit any topic in it.
// @Tags			board
// @Accept			json
// @Produce		json
// @Param			topic	path		string					true	"Topic UUID or short id"
// @Param			request	body		topics.TopicUpdateBody	true	"The changes"
// @Success		200		{object}	object{topic=view.Topic}
// @Failure		401		{object}	problem.Problem
// @Failure		403		{object}	problem.Problem
// @Failure		404		{object}	problem.Problem
// @Failure		409		{object}	problem.Problem
// @Failure		422		{object}	problem.Problem
// @Security		BearerAuth
// @Router			/topics/{topic} [patch]
func (r *Route) Update(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(TopicUpdateBody)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	current, err := logicpost.Edit(req.Context(), r.Runtime, req.User().ID, req.Perms(), locator(c))
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	update := &logicpost.UpdateInput{
		Target:   "topic",
		ID:       current.ID.String(),
		Revision: *in.Revision,
		Name:     current.Name,
		Text:     current.Text,
		Reason:   in.Reason,
	}
	if in.Name != nil {
		update.Name = *in.Name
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
		logicpost.Locator{Target: "topic", ID: p.ID.String()})
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	m := req.Views()
	m.PrefetchAttachments(fresh.AttachmentIDs)

	return req.Respond(fiber.Map{"topic": m.Topic(fresh.Topic)})
}
