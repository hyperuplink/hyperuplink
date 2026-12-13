package replies

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Delete a reply
// @Description	Deletes a reply. Replies to it stay and show no parent. Authors delete
// @Description	their replies, and moderators of the category delete any reply in it.
// @Tags			board
// @Produce		json
// @Param			reply	path	string	true	"Reply UUID or short id"
// @Param			reason	query	string	false	"The moderator's reason, at most 256 characters"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/replies/{reply} [delete]
func (r *Route) Destroy(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := &logicpost.ActionInput{Target: "reply", ID: c.Params("reply"), Reason: c.Query("reason")}
	if ret, rerr := reasonTooLong(req, in.Reason); ret {
		return rerr
	}

	_, err = logicpost.Destroy(req.Context(), r.Runtime, req.User().ID, req.Perms(), in)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
