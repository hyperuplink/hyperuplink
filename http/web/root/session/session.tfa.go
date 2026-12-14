package session

import (
	"errors"
	"reflect"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

const maxTfaAttempts = 5

type TfaForm struct {
	OTPCode      string `form:"otp_code" validate:"omitempty,numeric,len=6"`
	RecoveryCode string `form:"recovery_code" validate:"omitempty,max=32"`
}

func (r *Route) TfaShow(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionTwofactor")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(user.GuestRole); ret {
		return rerr
	}

	if _, _, _, ok := req.Session.GetPending2FA(); !ok {
		return req.RedirectToRoute(route.For("SessionSignin"))
	}

	return req.Respond()
}

func (r *Route) TfaCreate(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionTwofactor")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(user.GuestRole); ret {
		return rerr
	}

	userID, provider, credentials, ok := req.Session.GetPending2FA()
	if !ok {
		return req.RedirectToRoute(route.For("SessionSignin"))
	}

	frm := new(TfaForm)
	if ok := req.ValidateForm(frm, reflect.TypeOf(*frm)); !ok {
		return req.RedirectToRoute(myRoute)
	}

	var usr *user.User
	usr, err = gh.Repositories(r.Runtime).User.GetByID(req.Context(),
		userID,
		common.QueryOptions{
			WithBanned:  false,
			WithSpammed: false,
			WithDeleted: false,
			Limit:       1,
		},
	)
	if err != nil || credentials != usr.CredentialsStamp() {
		req.Session.ClearPending2FA()
		req.Flash.SetError(errs.ErrUsernamePasswordWrong)
		return req.RedirectToRoute(route.For("SessionSignin"))
	}

	if usr.OTPEnabled {
		var verr error
		switch {
		case frm.RecoveryCode != "":
			verr = logicotp.VerifyRecovery(req.Context(), r.Runtime, usr, frm.RecoveryCode)
		case frm.OTPCode != "":
			verr = logicotp.Verify(req.Context(), r.Runtime, usr, frm.OTPCode)
		default:
			req.Flash.SetError(errs.ErrOTPRequired)
			return req.RedirectToRoute(myRoute)
		}
		if verr != nil {
			if !errors.Is(verr, errs.ErrRateLimited) &&
				req.Session.IncrementPending2FAAttempts() >= maxTfaAttempts {
				req.Session.ClearPending2FA()
				req.Flash.SetError(errs.ErrOTPTooManyAttempts)
				return req.RedirectToRoute(route.For("SessionSignin"))
			}
			req.Flash.SetError(verr)
			return req.RedirectToRoute(myRoute)
		}
	}

	if err := req.Session.Set(provider, usr.ID.String(), usr.CredentialsStamp()); err != nil {
		req.Session.Reset()
		return req.RespondError(err)
	}

	req.Session.ClearPending2FA()

	return req.RedirectToRoot()
}
