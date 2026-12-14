package targets

import (
	"xn--gckvb8fzb.com/glides/worker/targets/email"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/emailchange"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/passwordreset"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/signupconfirmation"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/emailchanged"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/emailchangerequested"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/replynotification"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/signupattempt"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/twofactorreset"
)

func registerEmail(t *email.Email) {
	t.Handle(asyncjob.Confirmation, asyncjob.Signup, email.HandlerFor(
		t, asyncjob.Message[*signupconfirmation.SignupConfirmation],
	))
	t.Handle(asyncjob.Notification, asyncjob.Reply, email.HandlerFor(
		t, asyncjob.Message[*replynotification.ReplyNotification],
	))
	t.Handle(asyncjob.Notification, asyncjob.SignupAttempt, email.HandlerFor(
		t, asyncjob.Message[*signupattempt.SignupAttempt],
	))
	t.Handle(asyncjob.Confirmation, asyncjob.PasswordReset, email.HandlerFor(
		t, asyncjob.Message[*passwordreset.PasswordReset],
	))
	t.Handle(asyncjob.Confirmation, asyncjob.EmailChange, email.HandlerFor(
		t, asyncjob.Message[*emailchange.EmailChange],
	))
	t.Handle(asyncjob.Notification, asyncjob.EmailChanged, email.HandlerFor(
		t, asyncjob.Message[*emailchanged.EmailChanged],
	))
	t.Handle(asyncjob.Notification, asyncjob.EmailChangeRequested, email.HandlerFor(
		t, asyncjob.Message[*emailchangerequested.EmailChangeRequested],
	))
	t.Handle(asyncjob.Notification, asyncjob.TwofactorReset, email.HandlerFor(
		t, asyncjob.Message[*twofactorreset.TwofactorReset],
	))
}
