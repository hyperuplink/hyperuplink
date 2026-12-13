package topics

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Delete a topic
// @Description	Deletes a topic together with its replies. Authors delete their topics
// @Description	while no one has replied, which is err_topic_has_replies otherwise,
// @Description	and moderators of the category delete any topic in it. A moderator
// @Description	can restore it.
// @Tags			board
// @Produce		json
// @Param			topic	path	string	true	"Topic UUID or short id"
// @Param			reason	query	string	false	"The moderator's reason, at most 256 characters"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Failure		409	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/topics/{topic} [delete]
func (r *Route) Destroy(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := &logicpost.ActionInput{Target: "topic", ID: c.Params("topic"), Reason: c.Query("reason")}
	if ret, rerr := reasonTooLong(req, in.Reason); ret {
		return rerr
	}

	_, err = logicpost.Destroy(req.Context(), r.Runtime, req.User().ID, req.Perms(), in)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
