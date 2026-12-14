package asyncjob_test

import (
	"testing"

	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/common"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/replynotification"
)

func TestReplyNotificationsCarryListUnsubscribe(t *testing.T) {
	n := &replynotification.ReplyNotification{
		Recipient: &common.Recipient{Username: "vera", Address: "vera@example.org", Lang: "en"},
		Subject:   "A reply",
	}
	if headers := asyncjob.Message(n).Headers; headers != nil {
		t.Errorf("a notification without an unsubscribe link has headers %v", headers)
	}

	n.SetUnsubscribe("session/unsubscribe?token=a.b")
	n.Unsubscribe.URL = "https://board.example/session/unsubscribe?token=a.b"
	if got := asyncjob.Message(n).Headers["List-Unsubscribe"]; got != "<https://board.example/session/unsubscribe?token=a.b>" {
		t.Errorf("List-Unsubscribe = %q", got)
	}

	n.Unsubscribe.URL = "https://bücher.example:8443/session/unsubscribe?token=a.b"
	if got := asyncjob.Message(n).Headers["List-Unsubscribe"]; got != "<https://xn--bcher-kva.example:8443/session/unsubscribe?token=a.b>" {
		t.Errorf("List-Unsubscribe of a Unicode host = %q", got)
	}
}
