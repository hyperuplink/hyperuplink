package password

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicpassword "xn--gckvb8fzb.com/hyperuplink/logic/root/account/password"
)

// @Summary		Change the password
// @Description	The current password has to be sent with the new one and its
// @Description	repetition, and an account with two-factor authentication adds
// @Description	the current code. The change signs out every web session of the
// @Description	account, and revoke_keys revokes every key except the one of the
// @Description	request.
// @Tags			account
// @Accept			json
// @Param			request	body	logicpassword.UpdateInput	true	"The current and the new password"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Failure		429	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/account/password [put]
func (r *Route) Update(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(logicpassword.UpdateInput)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	keep := uuid.Nil
	if key := request.PrincipalFrom(c).Key; key != nil {
		keep = key.ID
	}

	err = logicpassword.Update(req.Context(), r.Runtime, req.User(), in, keep)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
