package main

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"xn--gckvb8fzb.com/hyperuplink/errs"
	logicreport "xn--gckvb8fzb.com/hyperuplink/logic/root/report"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
)

func TestReportsOfUnreadablePostsAreNotFound(t *testing.T) {
	h, app := webTest(t)

	topic := h.topics["help"]
	h.setDefaultPermission(t, permission.LevelNone)

	vera, err := h.reloadUser("vera")
	if err != nil {
		t.Fatal(err)
	}
	perms := h.perms(vera)

	if _, err = logicreport.ResolvePost(h.ctx, h.rt, perms, "topic", topic.ShortID); !errors.Is(err, errs.ErrNoRows) {
		t.Errorf("resolving an unreadable topic = %v, want %v", err, errs.ErrNoRows)
	}

	res := h.do(t, http.MethodPost, "/api/v1/reports", h.keys["vera"], map[string]any{
		"target": "topic",
		"id":     topic.ShortID,
		"reason": "spam",
	})
	expectStatus(t, res, 404)

	wc := newWebClient(t, app, "en")
	wc.signIn("vera", testPassword)
	status, body := wc.get("/report?target=topic&id=" + topic.ShortID)
	if status == 200 && strings.Contains(body, topic.Text) {
		t.Error("the report form shows the text of an unreadable topic")
	}

	admin, err := h.reloadUser("admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = logicreport.ResolvePost(h.ctx, h.rt, h.perms(admin), "topic", topic.ShortID); err != nil {
		t.Errorf("an administrator can't resolve the topic: %v", err)
	}
}
