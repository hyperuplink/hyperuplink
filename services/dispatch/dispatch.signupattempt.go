package dispatch

import (
	glidesdispatch "xn--gckvb8fzb.com/glides/services/dispatch"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/signupattempt"
)

func (disp *Dispatch) SignupAttempt(payload *signupattempt.SignupAttempt) (err error) {
	sys, err := disp.system()
	if err != nil {
		return err
	}

	payload.SetSystem(sys)

	return glidesdispatch.Batch(
		disp.Dispatch,
		asyncjob.Notification,
		asyncjob.SignupAttempt,
		[]*signupattempt.SignupAttempt{payload},
		asyncjob.IsJID[*signupattempt.SignupAttempt],
	)
}
