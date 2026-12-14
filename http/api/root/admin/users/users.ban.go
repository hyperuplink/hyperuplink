package users

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
)

// @Summary		Ban a user
// @Description	Bans the user, for days days when days is above 0 and for good
// @Description	otherwise, with an optional reason that the admin log keeps. A ban
// @Description	ends the user's sessions and keys on their next request, and a
// @Description	temporary one is lifted by the board within five minutes of its end.
// @Description	Administrators can't ban themselves or the last administrator.
// @Tags			admin
// @Accept			json
// @Param			user	path	string				true	"The user UUID"
// @Param			request	body	users.BanBody	false	"The reason and the duration"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Failure		409	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/admin/users/{user}/ban [post]
func (r *Route) Ban(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireAdmin(); ret {
		return rerr
	}

	id, ret, rerr := req.ParamUUID("user")
	if ret {
		return rerr
	}

	in := new(BanBody)
	if len(c.Body()) > 0 {
		if ret, rerr := req.BindJSON(in); ret {
			return rerr
		}
	}

	_, err = logicusers.Ban(req.Context(), r.Runtime, req.User().ID, req.Perms(), &logicusers.BanInput{
		ID:     id.String(),
		Reason: in.Reason,
		Days:   in.Days,
	})
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
