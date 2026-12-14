package session

import (
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/http/api/problem"
	"xn--gckvb8fzb.com/hyperuplink/http/api/request"
	"xn--gckvb8fzb.com/hyperuplink/http/api/view"
	logicaccount "xn--gckvb8fzb.com/hyperuplink/logic/root/account"
	logicapi "xn--gckvb8fzb.com/hyperuplink/logic/root/account/api"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
)

const keyNameLayout = "2006-01-02 15:04"

// @Summary		Sign in
// @Description	Exchanges a username and a password for an API key. An account
// @Description	with two-factor authentication has to send the current code in
// @Description	otp_code, or one of its recovery codes in recovery_code, which
// @Description	works once; without either the problem code is err_otp_required,
// @Description	so a client can ask for the code in a second step. The key is named
// @Description	after name, or after the time of the sign-in, and its secret is
// @Description	returned once, in token. The key expires after the days in
// @Description	session_key_days of the discovery document, and a sign-in revokes
// @Description	the account's oldest sign-in keys beyond the five newest. A
// @Description	password that matches an account under the name it had before the
// @Description	board renamed it returns err_username_renamed with the new name in
// @Description	detail. Accounts that signed up through an OAuth provider have no
// @Description	password and obtain their keys on the board instead.
// @Tags			session
// @Accept			json
// @Produce		json
// @Param			request	body		session.SignInBody	true	"The credentials and an optional key name"
// @Success		201		{object}	object{token=string,key=view.Key,user=view.Account}
// @Failure		401		{object}	problem.Problem
// @Failure		422		{object}	problem.Problem
// @Failure		429		{object}	problem.Problem
// @Router			/session [post]
func (r *Route) Create(c fiber.Ctx) (err error) {
	req := request.New(r, c)

	in := new(SignInBody)
	if ret, rerr := req.BindJSON(in); ret {
		return rerr
	}

	usr, err := logicsession.SignIn(req.Context(), r.Runtime, &in.SignInInput, c.IP())
	if errors.Is(err, errs.ErrOTPCodeWrong) || errors.Is(err, errs.ErrRecoveryCodeWrong) {
		return req.RespondProblem(problem.WithStatus(fiber.StatusUnauthorized, err))
	}
	var wait *logicsession.WaitError
	if errors.As(err, &wait) {
		c.Set(fiber.HeaderRetryAfter, strconv.Itoa(wait.Seconds()))
	}
	var renamed *logicsession.RenamedError
	if errors.As(err, &renamed) {
		p := problem.From(err)
		p.Detail = renamed.Username
		return req.RespondProblem(p)
	}
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	name := in.Name
	if name == "" {
		name = "API " + time.Now().UTC().Format(keyNameLayout)
	}

	key, secret, err := logicapi.CreateSignIn(req.Context(), r.Runtime, usr, name)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	acc, err := logicaccount.Show(req.Context(), r.Runtime, usr)
	if ret, rerr := req.RespondOnError(err); ret {
		return rerr
	}

	return req.RespondCreated(fiber.Map{
		"token": secret,
		"key":   view.KeyFrom(key),
		"user":  req.Views().Account(usr, acc.Groups, acc.Profile),
	})
}
