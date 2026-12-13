package topics

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Move a topic
// @Description	Moves the topic into the forum named by forum_id, which needs a new slug when the target forum has a topic with the same one. The moderator needs the moderate level in both categories.
// @Tags			moderation
// @Accept			json
// @Produce		json
// @Param			topic	path	string					true	"Topic UUID or short id"
// @Param			request	body	topics.MoveBody	true	"The target forum and the moderator's reason"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/topics/{topic}/move [post]
func (r *Route) Move(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(MoveBody)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	_, err = logicpost.Move(req.Context(), r.Runtime, req.User().ID, req.Perms(),
		&logicpost.MoveInput{Target: "topic", ID: c.Params("topic"), ForumID: in.ForumID, Reason: in.Reason})
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
