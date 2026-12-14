package twofactor

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logictwofactor "xn--gckvb8fzb.com/hyperuplink/logic/root/account/twofactor"
)

// @Summary		Replace the recovery codes
// @Description	Issues ten new recovery codes for an account with two-factor
// @Description	authentication and invalidates the earlier ones. The current
// @Description	password is required, and the codes are shown only in this
// @Description	response.
// @Tags			account
// @Accept			json
// @Produce		json
// @Param			request	body		logictwofactor.RecoveryInput	true	"The current password"
// @Success		200		{object}	object{recovery_codes=[]string}
// @Failure		401		{object}	problem.Problem
// @Failure		409		{object}	problem.Problem
// @Failure		422		{object}	problem.Problem
// @Failure		429		{object}	problem.Problem
// @Security		BearerAuth
// @Router			/account/twofactor/recovery [post]
func (r *Route) Recovery(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(logictwofactor.RecoveryInput)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	codes, err := logictwofactor.Recovery(req.Context(), r.Runtime, req.User(), in)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.Respond(fiber.Map{"recovery_codes": codes})
}
