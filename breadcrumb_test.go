package main

import (
	"strings"
	"testing"

	"xn--gckvb8fzb.com/glides/services/database"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
)

func TestWebBreadcrumbsEscapeNamesAndUsernames(t *testing.T) {
	h, app := webTest(t)

	topic := h.topics["help"]
	const marker = `<script>breadcrumb()</script>`
	if _, err := database.From(h.rt).Exec(h.ctx,
		`UPDATE topics SET name = $1 WHERE id = $2`, marker, topic.ID,
	); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		database.From(h.rt).Exec(h.ctx, `UPDATE topics SET name = $1 WHERE id = $2`, topic.Name, topic.ID)
	})

	if status, body := h.webGet(t, app, "/~nobody-at-all"); status != 404 || strings.Contains(body, "template") {
		t.Errorf("an unknown profile = %d: %.120s", status, body)
	}

	status, body := h.webGet(t, app, "/_support/help/"+topic.Slug)
	if status != 200 {
		t.Fatalf("topic page = %d", status)
	}
	if strings.Contains(body, marker) {
		t.Error("the topic page renders the topic name as markup")
	}

	const name = "crumb&quot;"
	if _, err := logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
		Username:       name,
		Email:          "crumb@example.org",
		Password:       testPassword,
		PasswordRepeat: testPassword,
	}, logicsession.SignUpOptions{Activate: true}); err != nil {
		t.Fatal(err)
	}

	status, body = h.webGet(t, app, "/~"+name)
	if status != 200 {
		t.Fatalf("profile page = %d: %.300s", status, body)
	}
	if !strings.Contains(body, `>~crumb&amp;quot;</a>`) {
		t.Error("the profile page doesn't escape the username in its breadcrumb")
	}
}
