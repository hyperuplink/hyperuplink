package session

import (
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/gofiber/fiber/v3"

	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/web/request"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	repoSetting "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func (r *Route) SignUpShow(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionSignup")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(user.GuestRole); ret {
		return rerr
	}

	settingAuth, err := repoSetting.GetByID[setting.Auth](req.Context(), gh.Repositories(r.Runtime).Setting, "auth")
	if ret, rerr := req.RespondOnError(err); ret == true {
		return rerr
	}
	req.SetData("setting_auth", &settingAuth.JSONValue)
	req.Session.SetSignupShownAt(time.Now())

	return req.Respond()
}

func (r *Route) SignUpCreate(c fiber.Ctx) (err error) {
	myRoute := route.For("SessionSignup")
	req := request.New(r, c, myRoute,
		[]string{"base"}, myRoute.AsURL(),
		myRoute.AsTitle())

	if ret, rerr := req.AccessControl(
		user.GuestRole,
	); ret {
		return rerr
	}

	settingAuth, err := repoSetting.GetByID[setting.Auth](req.Context(), gh.Repositories(r.Runtime).Setting, "auth")
	if ret, rerr := req.RespondOnError(err); ret == true {
		return rerr
	}
	req.SetData("setting_auth", &settingAuth.JSONValue)

	in := new(logicsession.SignUpInput)

	if ok := req.ValidateForm(in, reflect.TypeOf(*in)); !ok {
		return req.Respond()
	}

	if c.FormValue(honeypotField) != "" {
		isJID := settingAuth.JSONValue.AddressType == setting.JID ||
			(settingAuth.JSONValue.AddressType == setting.EmailAndJID && in.EmailIsJID)
		r.Runtime.Info("signup", "honeypot filled", "address", gh.AddressKey(c.IP()))
		return r.signUpDone(req, &user.User{EmailIsJID: isJID})
	}

	if minTime := request.SignupMinTime(c); minTime > 0 {
		if shown, ok := req.Session.GetSignupShownAt(); !ok || time.Since(shown) < minTime {
			req.Session.SetSignupShownAt(time.Now())
			req.Flash.SetError(errs.ErrSignupTooFast)
			req.Form.Set(in)
			return req.Respond()
		}
		req.Session.ClearSignupShownAt()
	}

	if in.PasswordRepeat == "" {
		req.Flash.SetErrorsMap(map[string]error{
			"password_repeat": fmt.Errorf("%w_passwordrepeat_required", errs.ErrValidation),
		})
		req.Form.Set(in)
		return req.Respond()
	}

	in.Language = req.In.Lang()

	usr, err := logicsession.SignUp(req.Context(), r.Runtime, in, logicsession.SignUpOptions{Activate: false})
	if errors.Is(err, logicsession.ErrAddressTaken) {
		if nerr := logicsession.SendSignupAttemptNotice(req.Context(), r.Runtime,
			usr.EmailUnconfirmed,
			req.In.Ts("signup_attempt_subject"),
			route.For("SessionSignin").AsURL(),
		); nerr != nil {
			r.Runtime.Error("signup", "the owner of a taken address could not be notified", "error", nerr)
		}
		return r.signUpDone(req, usr)
	}
	if err != nil {
		var fe *logicsession.FieldError
		if errors.As(err, &fe) {
			req.Flash.SetErrorsMap(map[string]error{fe.Field: fe.Err})
			req.Form.Set(in)
			return req.Respond()
		}
		if ret, rerr := req.RespondOnError(err); ret == true {
			return rerr
		}
	}

	err = logicsession.SendSignupConfirmation(
		req.Context(),
		r.Runtime,
		usr,
		req.In.Ts("signup_confirmation_subject"),
		route.For("SessionConfirm").AsURL(),
		0,
	)
	if ret, rerr := req.RespondOnError(err); ret == true {
		return rerr
	}

	return r.signUpDone(req, usr)
}

const honeypotField = "homepage"

func (r *Route) signUpDone(req *request.Request, usr *user.User) error {
	if usr.EmailIsJID {
		req.Flash.SetInfo(req.In.Ts("signup_success_xmpp"))
	} else {
		req.Flash.SetInfo(req.In.Ts("signup_success"))
	}
	return req.RedirectToRouteID("SessionConfirm")
}
