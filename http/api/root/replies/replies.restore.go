package replies

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Restore a reply
// @Description	Brings back a deleted reply or one marked as spam, and closes its open reports. Moderators only.
// @Tags			moderation
// @Accept			json
// @Produce		json
// @Param			reply	path	string						true	"Reply UUID or short id"
// @Param			request	body	replies.ReplyModerationBody	false	"The moderator's reason"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/replies/{reply}/restore [post]
func (r *Route) Restore(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(ReplyModerationBody)
	if ret, rerr := bindOptional(req, c, in); ret {
		return rerr
	}

	_, err = logicpost.Restore(req.Context(), r.Runtime, req.User().ID, req.Perms(),
		&logicpost.ActionInput{Target: "reply", ID: c.Params("reply"), Reason: in.Reason})
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
