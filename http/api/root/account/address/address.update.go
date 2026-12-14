package address

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logicaddress "xn--gckvb8fzb.com/hyperuplink/logic/root/account/address"
)

// @Summary		Change the address
// @Description	Sends a confirmation link to the new address, together with the
// @Description	current password. The address in email changes once the link's
// @Description	token is confirmed on the board, and until then the new one is
// @Description	email_unconfirmed. An address that another account holds gets the
// @Description	same answer without a message. address_is_jid marks the address as
// @Description	a JID where the board accepts both kinds, and an account with
// @Description	two-factor authentication adds the current code in otp_code. The
// @Description	current address gets a notice of the request.
// @Tags			account
// @Accept			json
// @Param			request	body	logicaddress.UpdateInput	true	"The new address and the current password"
// @Success		204
// @Failure		401	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Failure		429	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/account/address [put]
func (r *Route) Update(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(logicaddress.UpdateInput)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	err = logicaddress.Update(req.Context(), r.Runtime, req.User(), in,
		req.Ts("email_change_subject"),
		req.Ts("email_change_requested_subject"),
		route.For("SessionConfirm").AsURL(),
	)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondNoContent()
}
