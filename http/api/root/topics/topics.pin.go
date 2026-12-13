package topics

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

// @Summary		Pin or unpin a topic
// @Description	Pins the topic to the top of its forum with on set to true and unpins it with false. Moderators only.
// @Tags			moderation
// @Accept			json
// @Produce		json
// @Param			topic	path	string					true	"Topic UUID or short id"
// @Param			request	body	topics.ToggleBody	true	"The new state and the moderator's reason"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/topics/{topic}/pin [post]
func (r *Route) Pin(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(ToggleBody)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	_, err = logicpost.Pin(req.Context(), r.Runtime, req.User().ID, req.Perms(),
		&logicpost.ToggleInput{Target: "topic", ID: c.Params("topic"), On: in.On, Reason: in.Reason})
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
