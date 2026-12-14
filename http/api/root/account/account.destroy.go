package account

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicdeletion "xn--gckvb8fzb.com/hyperuplink/logic/root/account/deletion"
)

// @Summary		Delete the account
// @Description	Deletes the signed-in user's account after the current password,
// @Description	and the current code for an account with two-factor
// @Description	authentication. The account is renamed to deleted- and the first
// @Description	twelve hex digits of its id, loses its address, signature,
// @Description	picture, sessions and keys, and its username can't be registered
// @Description	again. With delete_posts its topics and replies are deleted as
// @Description	well, together with other members' replies in its topics.
// @Tags			account
// @Accept			json
// @Param			request	body	logicdeletion.DestroyInput	true	"The current password and whether the posts go too"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		409	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Failure		429	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/account [delete]
func (r *Route) Destroy(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(logicdeletion.DestroyInput)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	err = logicdeletion.Destroy(req.Context(), r.Runtime, req.User(), in)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
