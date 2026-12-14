package dispatch

import (
	glidesdispatch "xn--gckvb8fzb.com/glides/services/dispatch"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/emailchange"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/passwordreset"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/emailchanged"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/emailchangerequested"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/twofactorreset"
)

func (disp *Dispatch) PasswordReset(payload *passwordreset.PasswordReset) (err error) {
	sys, err := disp.system()
	if err != nil {
		return err
	}
	payload.SetSystem(sys)

	return glidesdispatch.Batch(
		disp.Dispatch,
		asyncjob.Confirmation,
		asyncjob.PasswordReset,
		[]*passwordreset.PasswordReset{payload},
		asyncjob.IsJID[*passwordreset.PasswordReset],
	)
}

func (disp *Dispatch) EmailChange(payload *emailchange.EmailChange) (err error) {
	sys, err := disp.system()
	if err != nil {
		return err
	}
	payload.SetSystem(sys)

	return glidesdispatch.Batch(
		disp.Dispatch,
		asyncjob.Confirmation,
		asyncjob.EmailChange,
		[]*emailchange.EmailChange{payload},
		asyncjob.IsJID[*emailchange.EmailChange],
	)
}

func (disp *Dispatch) EmailChanged(payload *emailchanged.EmailChanged) (err error) {
	sys, err := disp.system()
	if err != nil {
		return err
	}
	payload.SetSystem(sys)

	return glidesdispatch.Batch(
		disp.Dispatch,
		asyncjob.Notification,
		asyncjob.EmailChanged,
		[]*emailchanged.EmailChanged{payload},
		asyncjob.IsJID[*emailchanged.EmailChanged],
	)
}

func (disp *Dispatch) EmailChangeRequested(payload *emailchangerequested.EmailChangeRequested) (err error) {
	sys, err := disp.system()
	if err != nil {
		return err
	}
	payload.SetSystem(sys)

	return glidesdispatch.Batch(
		disp.Dispatch,
		asyncjob.Notification,
		asyncjob.EmailChangeRequested,
		[]*emailchangerequested.EmailChangeRequested{payload},
		asyncjob.IsJID[*emailchangerequested.EmailChangeRequested],
	)
}

func (disp *Dispatch) TwofactorReset(payload *twofactorreset.TwofactorReset) (err error) {
	sys, err := disp.system()
	if err != nil {
		return err
	}
	payload.SetSystem(sys)

	return glidesdispatch.Batch(
		disp.Dispatch,
		asyncjob.Notification,
		asyncjob.TwofactorReset,
		[]*twofactorreset.TwofactorReset{payload},
		asyncjob.IsJID[*twofactorreset.TwofactorReset],
	)
}
