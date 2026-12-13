package main

import (
	"strings"
	"testing"

	"xn--gckvb8fzb.com/glides/services/database"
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
	if _, err := database.From(h.rt).Exec(h.ctx,
		`INSERT INTO users (username, role, password, email, email_unconfirmed, confirmed_at) VALUES ($1, 'user', 'x', 'crumb@example.org', '', NOW())`,
		name,
	); err != nil {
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

func TestWebErrorsShowNoInternalText(t *testing.T) {
	h, app := webTest(t)

	if _, err := database.From(h.rt).Exec(h.ctx,
		`INSERT INTO users (username, role, password, email, confirmed_at) VALUES ('brokenrow', 'user', 'x', 'brokenrow@example.org', NOW())`,
	); err != nil {
		t.Fatal(err)
	}

	status, body := h.webGet(t, app, "/~brokenrow")
	if status != 500 {
		t.Fatalf("a profile that fails to load = %d", status)
	}
	for _, leak := range []string{"scan", "template", "email_unconfirmed", "NULL"} {
		if strings.Contains(body, leak) {
			t.Errorf("the error page shows %q: %.200s", leak, body)
		}
	}
}
