package topics

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Mark a topic as spam
// @Description	Hides a topic like a deletion and keeps it for review, and closes its open reports. Moderators only.
// @Tags			moderation
// @Accept			json
// @Produce		json
// @Param			topic	path	string					true	"Topic UUID or short id"
// @Param			request	body	topics.ModerationBody	false	"The moderator's reason"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/topics/{topic}/spam [post]
func (r *Route) Spam(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(ModerationBody)
	if ret, rerr := bindOptional(req, c, in); ret {
		return rerr
	}

	_, err = logicpost.Spam(req.Context(), r.Runtime, req.User().ID, req.Perms(),
		&logicpost.ActionInput{Target: "topic", ID: c.Params("topic"), Reason: in.Reason})
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
