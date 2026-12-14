package users

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
)

// @Summary		Reset a user's two-factor authentication
// @Description	Switches two-factor authentication off for a member who lost the
// @Description	authenticator and the recovery codes, signs out the member's web
// @Description	sessions, sends the member a notice, and records the reset in the
// @Description	admin log. Administrators can't reset their own.
// @Tags			admin
// @Param			user	path	string	true	"The user UUID"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		403	{object}	problem.Problem
// @Failure		404	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/admin/users/{user}/twofactor [delete]
func (r *Route) Twofactor(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireAdmin(); ret {
		return rerr
	}

	id, ret, rerr := req.ParamUUID("user")
	if ret {
		return rerr
	}

	err = logicusers.ResetTwofactor(req.Context(), r.Runtime, req.User().ID,
		&logicusers.UserInput{ID: id.String()},
		req.Ts("twofactor_reset_subject"),
	)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
