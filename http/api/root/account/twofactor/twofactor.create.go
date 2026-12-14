package twofactor

import (
	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/http/api/problem"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	logictwofactor "xn--gckvb8fzb.com/hyperuplink/logic/root/account/twofactor"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

// @Summary		Enable two-factor authentication
// @Description	Turns two-factor authentication on with the otpauth URL of an
// @Description	enrollment and a code generated from it, which proves that the
// @Description	authenticator holds the secret. The response holds ten recovery
// @Description	codes, each of which signs in once instead of a code, and they're
// @Description	never shown again.
// @Tags			account
// @Accept			json
// @Param			request	body	twofactor.EnableBody	true	"The otpauth URL and a current code"
// @Produce		json
// @Success		200	{object}	object{recovery_codes=[]string}
// @Failure		401	{object}	problem.Problem
// @Failure		409	{object}	problem.Problem
// @Failure		422	{object}	problem.Problem
// @Security		BearerAuth
// @Router			/account/twofactor [post]
func (r *Route) Create(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	if ret, rerr := req.RequireUser(); ret {
		return rerr
	}

	in := new(EnableBody)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	secret, err := user.OTPSecretFromURL(in.OTPURL)
	if err != nil {
		return req.RespondProblem(problem.Validation(map[string][]string{"otp_url": {"url"}}))
	}

	codes, err := logictwofactor.Enable(req.Context(), r.Runtime, req.User(), secret, in.OTPCode)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.Respond(fiber.Map{"recovery_codes": codes})
}
