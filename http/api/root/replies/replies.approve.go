package replies

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	"xn--gckvb8fzb.com/hyperuplink/http/notify"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Approve a held reply
// @Description	Publishes a reply that waits for approval as the first post of a new account. Moderators only.
// @Tags			moderation
// @Accept			json
// @Produce		json
// @Param			reply	path	string						true	"Reply UUID or short id"
// @Param			request	body	replies.ReplyModerationBody	false	"The moderator's reason"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Failure		409	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/replies/{reply}/approve [post]
func (r *Route) Approve(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(ReplyModerationBody)
	if ret, rerr := bindOptional(req, c, in); ret {
		return rerr
	}

	p, err := logicpost.Approve(req.Context(), r.Runtime, req.User().ID, req.Perms(),
		&logicpost.ActionInput{Target: "reply", ID: c.Params("reply"), Reason: in.Reason})
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	notify.Approved(req.Context(), r.Runtime, p, req.Ts("reply_notification_subject"))

	return req.RespondNoContent()
}
