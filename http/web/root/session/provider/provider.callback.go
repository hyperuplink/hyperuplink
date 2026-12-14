package provider

import (
	"github.com/gofiber/fiber/v3"
	goth_fiber "github.com/shareed2k/goth_fiber/v2"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (r *Route) CallbackShow(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionProviderCallback")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(user.GuestRole); ret {
		return rerr
	}

	failed := func(err error) error {
		req.Session.Reset()
		req.Flash.SetError(err)
		return req.RedirectToRouteID("SessionSignin")
	}

	c.Request().URI().QueryArgs().Del("provider")
	gothUser, err := goth_fiber.CompleteUserAuth(c,
		goth_fiber.CompleteUserAuthOptions{ShouldLogout: false},
	)
	if err != nil {
		r.Runtime.Warn("oauth", "complete auth failed", "error", err)
		return failed(errs.ErrOAuthFailed)
	}

	verified, err := logicsession.OAuthEmailVerified(req.Context(),
		gothUser.Provider, gothUser.Email, gothUser.AccessToken, gothUser.RawData)
	if err != nil {
		r.Runtime.Warn("oauth", "the provider's address could not be checked", "provider", gothUser.Provider, "error", err)
		return failed(errs.ErrOAuthFailed)
	}

	usr, err := logicsession.OAuthSignIn(req.Context(), r.Runtime, logicsession.OAuthIdentity{
		Provider: gothUser.Provider,
		Email:    gothUser.Email,
		NickName: gothUser.NickName,
		Name:     gothUser.Name,
		Verified: verified,
	}, req.In.Lang())
	if err != nil {
		r.Runtime.Warn("oauth", "sign-in rejected", "provider", gothUser.Provider, "error", err)
		return failed(err)
	}

	if usr.OTPEnabled {
		if err = req.Session.Reset(); err != nil {
			return req.RespondError(err)
		}
		req.Session.SetPending2FA(gothUser.Provider, usr.ID.String(), usr.CredentialsStamp())
		return req.RedirectToRouteID("SessionTwofactor")
	}

	if err = req.Session.Set(gothUser.Provider, usr.ID.String(), usr.CredentialsStamp()); err != nil {
		req.Session.Reset()
		return req.RespondError(err)
	}

	return req.RedirectToRoot()
}
