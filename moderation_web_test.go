package main

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicactivity "xn--gckvb8fzb.com/hyperuplink/logic/helpers/activity"
	logicattachments "xn--gckvb8fzb.com/hyperuplink/logic/helpers/attachments"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

var revisionField = regexp.MustCompile(`name="revision" value="(\d+)"`)

func (b *modBoard) topicPage() string {
	return "/_mod-" + b.name + "/modforum-" + b.name + "/" + b.topic.Slug
}

func TestWebEditingAPost(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "webedit")
	edit := "/post/edit?target=topic&id=" + b.topic.ShortID

	juno := newWebClient(t, app, "en")
	juno.signIn("juno", testPassword)
	if status, body := juno.get(edit); status == 200 && strings.Contains(body, `name="revision"`) {
		t.Error("a member without the moderate level got the edit form of someone else's topic")
	}

	vera := newWebClient(t, app, "en")
	vera.signIn("vera", testPassword)
	status, body := vera.get(edit)
	if status != 200 {
		t.Fatalf("the author's edit form = %d", status)
	}
	revision := revisionField.FindStringSubmatch(body)
	if revision == nil || revision[1] != "0" {
		t.Fatalf("the edit form has no revision 0: %v", revision)
	}

	form := url.Values{
		"target": {"topic"}, "id": {b.topic.ShortID}, "revision": {"0"},
		"name": {"Edited on the web"}, "text": {"Text edited on the web."},
	}
	res := vera.post(edit, "/post/edit", form)
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther || !strings.Contains(res.Header.Get("Location"), "#post-"+b.topic.ShortID) {
		t.Errorf("saving the edit = %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	if _, page := vera.get(b.topicPage()); !strings.Contains(page, "Text edited on the web.") || !strings.Contains(page, `class="edited lowered"`) {
		t.Error("the topic page doesn't show the edited text and the edited marker")
	}

	form.Set("text", "A stale save.")
	res = vera.post(edit, "/post/edit", form)
	stale, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(stale), "A stale save.") ||
		!strings.Contains(string(stale), `name="revision" value="1"`) || !strings.Contains(string(stale), "in the meantime") {
		t.Errorf("a stale save = %d, want the form again with the member's text, the current revision and the message", res.StatusCode)
	}
	if n := h.revisions(t, "topic_id", b.topic.ID); n != 1 {
		t.Errorf("topic revisions = %d, want 1", n)
	}
}

func TestWebModerationQueueAndActions(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "webmod")

	juno := newWebClient(t, app, "en")
	juno.signIn("juno", testPassword)
	res := juno.post("/report?target=topic&id="+b.topic.ShortID, "/report", url.Values{
		"target": {"topic"}, "id": {b.topic.ShortID}, "report_type": {"1"},
	})
	res.Body.Close()

	if status, body := juno.get("/moderation"); status == 200 && strings.Contains(body, b.topic.Name[:10]) {
		t.Error("a member without the moderate level sees the queue")
	}
	guest := newWebClient(t, app, "en")
	if status, _ := guest.get("/moderation"); status == 200 {
		t.Error("a guest sees the queue")
	}

	mod := newWebClient(t, app, "en")
	mod.signIn(b.moderator, testPassword)
	status, body := mod.get("/moderation")
	if status != 200 || !strings.Contains(body, "post/moderate?target=topic&id="+b.topic.ShortID) {
		t.Fatalf("the moderator's queue = %d and doesn't list the report", status)
	}

	moderate := "/post/moderate?target=topic&id=" + b.topic.ShortID
	if status, _ := mod.get(moderate); status != 200 {
		t.Fatalf("the moderation page = %d", status)
	}
	if status, body := juno.get(moderate); status == 200 && strings.Contains(body, "formaction") {
		t.Error("a member without the moderate level got the moderation page")
	}

	res = mod.post(moderate, "/post/lock", url.Values{
		"target": {"topic"}, "id": {b.topic.ShortID}, "on": {"true"}, "reason": {"cooling off"},
	})
	res.Body.Close()
	if _, page := juno.get(b.topicPage()); !strings.Contains(page, "This topic is locked") || strings.Contains(page, `id="reply"`) {
		t.Error("the locked topic shows no notice or still has the reply form")
	}

	res = mod.post(moderate, "/post/dismiss", url.Values{"target": {"topic"}, "id": {b.topic.ShortID}})
	res.Body.Close()
	if _, body := mod.get("/moderation"); strings.Contains(body, "post/moderate?target=topic&id="+b.topic.ShortID) {
		t.Error("the dismissed report is still in the open queue")
	}
	if _, body := mod.get("/moderation?resolved=1"); !strings.Contains(body, "Dismissed") {
		t.Error("the resolved queue doesn't show the dismissal")
	}

	if status, body := mod.get("/moderation/log"); status != 200 || !strings.Contains(body, "cooling off") || !strings.Contains(body, "Locked a topic") {
		t.Errorf("the moderation log = %d and lacks the lock", status)
	}

	deletePage := "/post/delete?target=reply&id=" + b.reply.String()
	res = mod.post(deletePage, "/post/delete", url.Values{"target": {"reply"}, "id": {b.reply.String()}, "reason": {"duplicate"}})
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Errorf("deleting a reply = %d", res.StatusCode)
	}
	if _, page := juno.get(b.topicPage()); strings.Contains(page, "A reply by juno.") {
		t.Error("the deleted reply is still on the topic page")
	}
}

func TestDeletedPostsHideTheirAttachmentsAndSearchHidesSpam(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "attach")
	h.enableAttachments(t, true)
	t.Cleanup(func() { h.enableAttachments(t, false) })

	res := h.upload(t, h.keys["juno"], map[string]string{"proof.txt": "attachment of " + time.Now().Format(time.RFC3339Nano)})
	expectStatus(t, res, 201)
	attID := items(t, res.JSON(t), "attachments")[0]["id"].(string)
	res = h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["juno"], map[string]any{
		"text": "Quokkaneedle evidence attached.", "attachment_ids": []string{attID},
	})
	expectStatus(t, res, 201)
	replyID := object(t, res.JSON(t), "reply")["id"].(string)

	expectStatus(t, h.get(t, "/api/v1/attachments/"+attID, h.keys["vera"]), 200)
	search := func() int {
		res := h.get(t, "/api/v1/search?q=quokkaneedle", h.keys["vera"])
		expectStatus(t, res, 200)
		return len(items(t, res.JSON(t), "results"))
	}
	if n := search(); n != 1 {
		t.Fatalf("search before the spam flag = %d results", n)
	}

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/replies/"+replyID+"/spam", h.keys[b.moderator], nil), 204)
	if n := search(); n != 0 {
		t.Errorf("search after the spam flag = %d results", n)
	}
	expectProblem(t, h.get(t, "/api/v1/attachments/"+attID, h.keys["vera"]), 404, "no_rows")
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/replies/"+replyID+"/restore", h.keys[b.moderator], nil), 204)

	expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/replies/"+replyID, h.keys[b.moderator], nil), 204)
	expectProblem(t, h.get(t, "/api/v1/attachments/"+attID, h.keys["vera"]), 404, "no_rows")
	if status, _ := h.webGet(t, app, "/attachment/"+attID); status != 404 {
		t.Errorf("the web route serves the deleted post's attachment: %d", status)
	}

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/replies/"+replyID+"/restore", h.keys[b.moderator], nil), 204)
	expectStatus(t, h.get(t, "/api/v1/attachments/"+attID, h.keys["vera"]), 200)
}

func TestCleanupsKeepRecentRevisionsAndDeletedPostsFiles(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "cleanup")
	db := database.From(h.rt)

	expectStatus(t, h.do(t, http.MethodPatch, "/api/v1/topics/"+b.topic.ID.String(), h.keys["vera"], map[string]any{
		"revision": 0, "text": "A newer text.",
	}), 200)
	if _, err := db.Exec(h.ctx, `INSERT INTO post_revisions (topic_id, revision, text, created_at)
		VALUES ($1, 99, 'ancient', now() - interval '40 days')`, b.topic.ID); err != nil {
		t.Fatal(err)
	}

	repo := gh.Repositories(h.rt).Setting
	sys, err := settingRepo.GetByID[setting.System](h.ctx, repo, "system")
	if err != nil {
		t.Fatal(err)
	}
	before := sys.JSONValue.RevisionRetentionDays
	t.Cleanup(func() {
		sys.JSONValue.RevisionRetentionDays = before
		if err := settingRepo.Update(h.ctx, repo, sys); err != nil {
			t.Error(err)
		}
	})

	if err = logicactivity.CleanupRevisions(h.ctx, h.rt); err != nil {
		t.Fatal(err)
	}
	if n := h.revisions(t, "topic_id", b.topic.ID); n != 2 {
		t.Errorf("revisions with retention 0 = %d, want both kept", n)
	}

	sys.JSONValue.RevisionRetentionDays = 30
	if err = settingRepo.Update(h.ctx, repo, sys); err != nil {
		t.Fatal(err)
	}
	if err = logicactivity.CleanupRevisions(h.ctx, h.rt); err != nil {
		t.Fatal(err)
	}
	if n := h.revisions(t, "topic_id", b.topic.ID); n != 1 {
		t.Errorf("revisions with retention 30 = %d, want the ancient one gone", n)
	}

	insert := func() uuid.UUID {
		t.Helper()
		id := uuid.New()
		if _, err := db.Exec(h.ctx, `INSERT INTO attachments (id, author_id, filename, mime_type, checksum, created_at)
			VALUES ($1, $2, 'kept.txt', 'text/plain', $3, now() - interval '60 days')`,
			id, h.users["vera"].ID, id.String()); err != nil {
			t.Fatal(err)
		}
		return id
	}
	recent, old := insert(), insert()
	short := "old-" + uuid.NewString()[:8]
	extra, err := database.Value[uuid.UUID](h.ctx, db, `INSERT INTO topics (short_id, name, slug, forum_id, author_id, text, html, attachment_ids, deleted_at)
		VALUES ($1, 'Old deletion', $2, $3, $4, 'x', 'x', ARRAY[$5::uuid], now() - interval '40 days') RETURNING id`,
		short, short, b.forum, h.users["vera"].ID, old)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(h.ctx, `UPDATE topics SET attachment_ids = ARRAY[$2::uuid], deleted_at = now() - interval '2 days'
		WHERE id = $1`, b.topic.ID, recent); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(h.ctx, `DELETE FROM topics WHERE id = $1`, extra); err != nil {
			t.Error(err)
		}
		if _, err := db.Exec(h.ctx, `DELETE FROM attachments WHERE id = ANY($1)`, []uuid.UUID{recent, old}); err != nil {
			t.Error(err)
		}
	})

	if err = logicattachments.CleanupOrphans(h.ctx, h.rt); err != nil {
		t.Fatal(err)
	}
	for id, kept := range map[uuid.UUID]bool{recent: true, old: false} {
		n, err := database.Value[int](h.ctx, db, `SELECT COUNT(*)::int FROM attachments WHERE id = $1`, id)
		if err != nil {
			t.Fatal(err)
		}
		if (n == 1) != kept {
			t.Errorf("attachment of a post deleted %s kept = %v, want %v",
				map[bool]string{true: "2 days ago", false: "40 days ago"}[kept], n == 1, kept)
		}
	}
}
