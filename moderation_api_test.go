package main

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logiccategories "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/board/categories"
	logicforums "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/board/forums"
	logicpermissions "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/permissions"
	logictopics "xn--gckvb8fzb.com/hyperuplink/logic/root/categories/forums/topics"
	logicmoderation "xn--gckvb8fzb.com/hyperuplink/logic/root/moderation"
	logicnewpost "xn--gckvb8fzb.com/hyperuplink/logic/root/newpost"
	logicuser "xn--gckvb8fzb.com/hyperuplink/logic/root/user"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/vtopic"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

type modBoard struct {
	name      string
	category  uuid.UUID
	other     uuid.UUID
	forum     uuid.UUID
	forum2    uuid.UUID
	outside   uuid.UUID
	topic     *vtopic.VTopic
	reply     uuid.UUID
	foreign   *vtopic.VTopic
	moderator string
}

func (h *apiHarness) modBoard(t *testing.T, name string) *modBoard {
	t.Helper()

	b := &modBoard{name: name, moderator: "mod" + name}
	var err error
	if b.category, err = logiccategories.Create(h.ctx, h.rt, &logiccategories.CreateInput{
		Name: "Moderated " + name, Slug: "mod-" + name,
	}); err != nil {
		t.Fatal(err)
	}
	if b.other, err = logiccategories.Create(h.ctx, h.rt, &logiccategories.CreateInput{
		Name: "Unmoderated " + name, Slug: "free-" + name,
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, id := range []uuid.UUID{b.category, b.other} {
			if err := logiccategories.Destroy(h.ctx, h.rt, &logiccategories.DestroyInput{ID: id.String()}); err != nil && !errors.Is(err, errs.ErrNoRows) {
				t.Error(err)
			}
		}
	})

	for _, f := range []struct {
		slug     string
		category uuid.UUID
		id       *uuid.UUID
	}{
		{"modforum-" + name, b.category, &b.forum},
		{"modforum2-" + name, b.category, &b.forum2},
		{"freeforum-" + name, b.other, &b.outside},
	} {
		if *f.id, err = logicforums.Create(h.ctx, h.rt, &logicforums.CreateInput{
			Name: f.slug, Slug: f.slug, CategoryID: f.category.String(),
		}); err != nil {
			t.Fatal(err)
		}
	}

	group := "mods-" + name
	if err = logicpermissions.GroupCreate(h.ctx, h.rt, &logicpermissions.GroupCreateInput{ID: group, Name: group}); err != nil {
		t.Fatal(err)
	}
	if err = logicpermissions.Apply(h.ctx, h.rt, &logicpermissions.ApplyInput{
		GroupID: group, CategoryID: b.category.String(), Level: permission.LevelReadWriteModerate,
	}); err != nil {
		t.Fatal(err)
	}
	h.signUp(t, b.moderator)
	if err = logicuser.UpdateMembership(h.ctx, h.rt, b.moderator, &logicuser.MembershipInput{MemberOf: []string{group}}); err != nil {
		t.Fatal(err)
	}

	vera, juno := h.users["vera"], h.users["juno"]
	if b.topic, err = logicnewpost.Create(h.ctx, h.rt, vera.ID, h.perms(vera), time.UTC, &logicnewpost.CreateInput{
		Name: "Moderated topic " + name, Text: "The first text.", ForumID: b.forum.String(), Kind: "regular",
	}, nil); err != nil {
		t.Fatal(err)
	}
	created, err := logictopics.CreateReply(h.ctx, h.rt, juno.ID, h.perms(juno), &logictopics.CreateReplyInput{
		Text: "A reply by juno.", TopicID: b.topic.ID.String(),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	b.reply = created.Reply.ID
	if b.foreign, err = logicnewpost.Create(h.ctx, h.rt, vera.ID, h.perms(vera), time.UTC, &logicnewpost.CreateInput{
		Name: "Unmoderated topic " + name, Text: "Out of reach.", ForumID: b.outside.String(), Kind: "regular",
	}, nil); err != nil {
		t.Fatal(err)
	}

	return b
}

func (h *apiHarness) moderationRows(t *testing.T, kind string, subject uuid.UUID, reason string, category uuid.UUID) int {
	t.Helper()
	n, err := database.Value[int](h.ctx, database.From(h.rt), `SELECT COUNT(*)::int FROM activities
		WHERE kind = $1 AND subject_id = $2 AND COALESCE(context->>'reason', '') = $3
		AND context->>'category_id' = $4`,
		kind, subject, reason, category.String())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func (h *apiHarness) revisions(t *testing.T, column string, id uuid.UUID) int {
	t.Helper()
	n, err := database.Value[int](h.ctx, database.From(h.rt),
		`SELECT COUNT(*)::int FROM post_revisions WHERE `+column+` = $1`, id)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAPIEditingPosts(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "edit")
	topic := "/api/v1/topics/" + b.topic.ID.String()
	reply := "/api/v1/replies/" + b.reply.String()

	expectProblem(t, h.do(t, http.MethodPatch, topic, "", map[string]any{"revision": 0, "text": "x"}), 401, "err_authentication_required")
	expectProblem(t, h.do(t, http.MethodPatch, topic, h.keys["juno"], map[string]any{"revision": 0, "text": "Hijacked."}), 403, "err_forbidden")
	expectProblem(t, h.do(t, http.MethodPatch, topic, h.keys["vera"], map[string]any{"text": "No revision."}), 422, "validation")

	res := h.do(t, http.MethodPatch, topic, h.keys["vera"], map[string]any{
		"revision": 0, "name": "Renamed by vera", "text": "The second text.",
	})
	expectStatus(t, res, 200)
	top := object(t, res.JSON(t), "topic")
	if top["name"] != "Renamed by vera" || top["text"] != "The second text." || top["revision"] != float64(1) || top["edited_at"] == nil {
		t.Errorf("edited topic = %v", top)
	}

	expectProblem(t, h.do(t, http.MethodPatch, topic, h.keys["vera"], map[string]any{
		"revision": 0, "text": "From a stale form.",
	}), 409, "err_post_edited_meanwhile")

	res = h.do(t, http.MethodPatch, topic, h.keys[b.moderator], map[string]any{
		"revision": 1, "text": "Cleaned up by a moderator.", "reason": "tone",
	})
	expectStatus(t, res, 200)
	if got := object(t, res.JSON(t), "topic"); got["name"] != "Renamed by vera" || got["revision"] != float64(2) {
		t.Errorf("topic after the moderator's edit = %v", got)
	}

	if n := h.revisions(t, "topic_id", b.topic.ID); n != 2 {
		t.Errorf("topic revisions = %d, want 2", n)
	}
	if n := h.moderationRows(t, "moderation_edit", b.topic.ID, "tone", b.category); n != 1 {
		t.Errorf("moderation rows for the moderator's edit = %d, want 1", n)
	}
	if n := h.moderationRows(t, "moderation_edit", b.topic.ID, "", b.category); n != 0 {
		t.Errorf("the author's own edit was logged %d times", n)
	}

	res = h.do(t, http.MethodPatch, reply, h.keys["juno"], map[string]any{"revision": 0, "text": "Juno corrects herself."})
	expectStatus(t, res, 200)
	if got := object(t, res.JSON(t), "reply"); got["text"] != "Juno corrects herself." || got["revision"] != float64(1) {
		t.Errorf("edited reply = %v", got)
	}
	expectProblem(t, h.do(t, http.MethodPatch, reply, h.keys["vera"], map[string]any{"revision": 1, "text": "Not mine."}), 403, "err_forbidden")

	foreign := "/api/v1/topics/" + b.foreign.ID.String()
	expectProblem(t, h.do(t, http.MethodPatch, foreign, h.keys[b.moderator], map[string]any{"revision": 0, "text": "Outside my category."}), 403, "err_forbidden")
}

func TestAPIDeletingAndRestoringPosts(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "delete")
	topic := "/api/v1/topics/" + b.topic.ID.String()
	forum := "/api/v1/forums/modforum-delete"

	forumCounts := func() (topics, replies float64) {
		t.Helper()
		res := h.get(t, forum, h.keys["admin"])
		expectStatus(t, res, 200)
		f := object(t, res.JSON(t), "forum")
		return f["topics"].(float64), f["replies"].(float64)
	}
	if topics, replies := forumCounts(); topics != 1 || replies != 1 {
		t.Fatalf("forum counts before = %v topics, %v replies", topics, replies)
	}

	expectProblem(t, h.do(t, http.MethodDelete, topic, h.keys["vera"], nil), 409, "err_topic_has_replies")
	expectProblem(t, h.do(t, http.MethodDelete, topic, h.keys["juno"], nil), 403, "err_forbidden")
	expectProblem(t, h.do(t, http.MethodDelete, topic, "", nil), 401, "err_authentication_required")

	expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/replies/"+b.reply.String(), h.keys["juno"], nil), 204)
	if topics, replies := forumCounts(); topics != 1 || replies != 0 {
		t.Errorf("forum counts after the reply's deletion = %v topics, %v replies", topics, replies)
	}

	expectStatus(t, h.do(t, http.MethodDelete, topic+"?reason=off-topic", h.keys[b.moderator], nil), 204)
	expectProblem(t, h.get(t, topic, h.keys["vera"]), 404, "no_rows")
	if topics, replies := forumCounts(); topics != 0 || replies != 0 {
		t.Errorf("forum counts after the topic's deletion = %v topics, %v replies", topics, replies)
	}
	if n := h.moderationRows(t, "moderation_delete", b.topic.ID, "off-topic", b.category); n != 1 {
		t.Errorf("moderation rows for the deletion = %d, want 1", n)
	}

	expectProblem(t, h.do(t, http.MethodPost, topic+"/restore", h.keys["juno"], nil), 404, "no_rows")
	expectStatus(t, h.do(t, http.MethodPost, topic+"/restore", h.keys[b.moderator], map[string]any{"reason": "mistake"}), 204)
	res := h.get(t, topic, h.keys["vera"])
	expectStatus(t, res, 200)
	if topics, replies := forumCounts(); topics != 1 || replies != 0 {
		t.Errorf("forum counts after the restore = %v topics, %v replies, want the reply deleted before to stay deleted", topics, replies)
	}

	expectProblem(t, h.do(t, http.MethodDelete, "/api/v1/topics/"+b.foreign.ID.String(), h.keys[b.moderator], nil), 403, "err_forbidden")
}

func TestAPISpamFlaggingClosesReports(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "spam")
	reply := "/api/v1/replies/" + b.reply.String()

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/reports", h.keys["vera"], map[string]any{
		"target": "reply", "id": b.reply.String(), "reason": "spam",
	}), 201)

	expectProblem(t, h.do(t, http.MethodPost, reply+"/spam", h.keys["vera"], nil), 403, "err_forbidden")
	expectStatus(t, h.do(t, http.MethodPost, reply+"/spam", h.keys[b.moderator], map[string]any{"reason": "advertising"}), 204)

	expectProblem(t, h.get(t, reply, h.keys["vera"]), 404, "no_rows")
	res := h.get(t, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["vera"])
	expectStatus(t, res, 200)
	if got := items(t, res.JSON(t), "replies"); len(got) != 0 {
		t.Errorf("replies after the spam flag = %v", got)
	}

	resolution, err := database.Value[string](h.ctx, database.From(h.rt),
		`SELECT resolution FROM postevents WHERE type = 'report' AND reply_id = $1`, b.reply)
	if err != nil || resolution != "spammed" {
		t.Errorf("report resolution = %q, %v, want spammed", resolution, err)
	}
	if n := h.moderationRows(t, "moderation_spam", b.reply, "advertising", b.category); n != 1 {
		t.Errorf("moderation rows for the spam flag = %d, want 1", n)
	}

	expectStatus(t, h.do(t, http.MethodPost, reply+"/restore", h.keys[b.moderator], nil), 204)
	expectStatus(t, h.get(t, reply, h.keys["vera"]), 200)
}

func TestAPILockingPinningAndMovingTopics(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "lock")
	topic := "/api/v1/topics/" + b.topic.ID.String()
	replies := topic + "/replies"

	expectProblem(t, h.do(t, http.MethodPost, topic+"/lock", h.keys["vera"], map[string]any{"on": true}), 403, "err_forbidden")
	expectStatus(t, h.do(t, http.MethodPost, topic+"/lock", h.keys[b.moderator], map[string]any{"on": true, "reason": "heated"}), 204)

	expectProblem(t, h.do(t, http.MethodPost, replies, h.keys["juno"], map[string]any{"text": "Can I still reply?"}), 422, "err_topic_locked")
	expectStatus(t, h.do(t, http.MethodPost, replies, h.keys[b.moderator], map[string]any{"text": "Locked for now."}), 201)
	expectProblem(t, h.do(t, http.MethodPatch, topic, h.keys["vera"], map[string]any{"revision": 0, "text": "Edit while locked."}), 403, "err_forbidden")

	expectStatus(t, h.do(t, http.MethodPost, topic+"/lock", h.keys[b.moderator], map[string]any{"on": false}), 204)
	expectStatus(t, h.do(t, http.MethodPost, replies, h.keys["juno"], map[string]any{"text": "Unlocked again."}), 201)

	expectStatus(t, h.do(t, http.MethodPost, topic+"/pin", h.keys[b.moderator], map[string]any{"on": true}), 204)
	res := h.get(t, topic, h.keys["vera"])
	expectStatus(t, res, 200)
	if object(t, res.JSON(t), "topic")["pinned"] != true {
		t.Error("the topic isn't pinned")
	}

	if _, err := logicnewpost.Create(h.ctx, h.rt, h.users["vera"].ID, h.perms(h.users["vera"]), time.UTC, &logicnewpost.CreateInput{
		Name: b.topic.Name, Text: "Same name in the target forum.", ForumID: b.forum2.String(), Kind: "regular",
	}, nil); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, h.do(t, http.MethodPost, topic+"/move", h.keys[b.moderator], map[string]any{"forum_id": b.outside.String()}), 403, "err_forbidden")
	expectStatus(t, h.do(t, http.MethodPost, topic+"/move", h.keys[b.moderator], map[string]any{"forum_id": b.forum2.String()}), 204)
	res = h.get(t, topic, h.keys["vera"])
	expectStatus(t, res, 200)
	moved := object(t, res.JSON(t), "topic")
	if object(t, moved, "forum")["id"] != b.forum2.String() || !strings.HasSuffix(moved["slug"].(string), "-2") {
		t.Errorf("moved topic = forum %v, slug %v", moved["forum"], moved["slug"])
	}

	for _, kind := range []string{"moderation_lock", "moderation_unlock", "moderation_pin", "moderation_move"} {
		reason := ""
		if kind == "moderation_lock" {
			reason = "heated"
		}
		if n := h.moderationRows(t, kind, b.topic.ID, reason, b.category); n != 1 {
			t.Errorf("%s rows = %d, want 1", kind, n)
		}
	}
}

func TestAPIDismissingReports(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "dismiss")
	topic := "/api/v1/topics/" + b.topic.ID.String()

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/reports", h.keys["juno"], map[string]any{
		"target": "topic", "id": b.topic.ID.String(), "reason": "misconduct",
	}), 201)
	expectProblem(t, h.do(t, http.MethodPost, topic+"/dismiss", "", nil), 401, "err_authentication_required")
	expectProblem(t, h.do(t, http.MethodPost, topic+"/dismiss", h.keys["juno"], nil), 403, "err_forbidden")
	expectStatus(t, h.do(t, http.MethodPost, topic+"/dismiss", h.keys[b.moderator], nil), 204)

	open, err := database.Value[int](h.ctx, database.From(h.rt), `SELECT COUNT(*)::int FROM postevents
		WHERE type = 'report' AND topic_id = $1 AND resolved_at IS NULL`, b.topic.ID)
	if err != nil || open != 0 {
		t.Errorf("open reports after the dismissal = %d, %v", open, err)
	}
	expectStatus(t, h.get(t, topic, h.keys["juno"]), 200)
}

func TestDeadlockedTransactionsAreRetried(t *testing.T) {
	h := apiTest(t)

	calls := 0
	err := txretry.Do(h.ctx, database.From(h.rt), func(tx *database.Tx) error {
		calls++
		if calls == 1 {
			return &pgconn.PgError{Code: "40P01"}
		}
		return nil
	})
	if err != nil || calls != 2 {
		t.Errorf("a deadlock ran the transaction %d times and returned %v, want a second run", calls, err)
	}

	calls = 0
	err = txretry.Do(h.ctx, database.From(h.rt), func(tx *database.Tx) error {
		calls++
		return &pgconn.PgError{Code: "40P01"}
	})
	if calls != txretry.Attempts || !txretry.Retryable(err) {
		t.Errorf("a lasting deadlock ran %d times and returned %v", calls, err)
	}
}

func TestModeratorsOfEveryLiveCategorySeeNoDeletedCategoryReports(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "scope")

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/reports", h.keys["juno"], map[string]any{
		"target": "topic", "id": b.foreign.ID.String(), "reason": "spam",
	}), 201)

	cats, err := gh.Repositories(h.rt).Category.All(h.ctx, common.QueryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cats {
		if c.ID == b.other {
			continue
		}
		if err = logicpermissions.Apply(h.ctx, h.rt, &logicpermissions.ApplyInput{
			GroupID: "mods-scope", CategoryID: c.ID.String(), Level: permission.LevelReadWriteModerate,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err = logiccategories.Destroy(h.ctx, h.rt, &logiccategories.DestroyInput{ID: b.other.String()}); err != nil {
		t.Fatal(err)
	}

	mod, err := h.reloadUser(b.moderator)
	if err != nil {
		t.Fatal(err)
	}
	queue, err := logicmoderation.Index(h.ctx, h.rt, h.perms(mod), false, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, report := range queue.Reports {
		if report.TopicID.UUID == b.foreign.ID {
			t.Error("a moderator of every live category sees a report of a deleted category they never moderated")
		}
	}
}

func TestRestoringUnderADeletedParentIsAConflict(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "parent")
	topic := "/api/v1/topics/" + b.topic.ID.String()
	reply := "/api/v1/replies/" + b.reply.String()

	expectStatus(t, h.do(t, http.MethodDelete, topic, h.keys[b.moderator], nil), 204)
	expectProblem(t, h.do(t, http.MethodPost, reply+"/restore", h.keys[b.moderator], nil), 409, "err_parent_deleted")
	expectStatus(t, h.do(t, http.MethodPost, topic+"/restore", h.keys[b.moderator], nil), 204)

	if err := logicforums.Destroy(h.ctx, h.rt, &logicforums.DestroyInput{ID: b.forum.String()}); err != nil {
		t.Fatal(err)
	}
	expectProblem(t, h.do(t, http.MethodPost, topic+"/restore", h.keys[b.moderator], nil), 409, "err_parent_deleted")
	expectProblem(t, h.get(t, topic, h.keys["vera"]), 404, "no_rows")
}

func TestAuthorsDeletingTheirPostsLeaveReportsOpen(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "selfdelete")

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/reports", h.keys["vera"], map[string]any{
		"target": "reply", "id": b.reply.String(), "reason": "misconduct",
	}), 201)
	expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/replies/"+b.reply.String(), h.keys["juno"], nil), 204)

	open, err := database.Value[int](h.ctx, database.From(h.rt), `SELECT COUNT(*)::int FROM postevents
		WHERE type = 'report' AND reply_id = $1 AND resolved_at IS NULL`, b.reply)
	if err != nil || open != 1 {
		t.Errorf("open reports after the author deleted the post = %d, %v, want 1", open, err)
	}
}

func TestRestoreDropsAttachmentsTheCleanupRemoved(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "gone")
	db := database.From(h.rt)

	gone := uuid.New()
	if _, err := db.Exec(h.ctx, `INSERT INTO attachments (id, author_id, filename, mime_type, checksum)
		VALUES ($1, $2, 'gone.txt', 'text/plain', $3)`, gone, h.users["vera"].ID, gone.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(h.ctx, `UPDATE topics SET attachment_ids = ARRAY[$2::uuid] WHERE id = $1`, b.topic.ID, gone); err != nil {
		t.Fatal(err)
	}
	topic := "/api/v1/topics/" + b.topic.ID.String()
	expectStatus(t, h.do(t, http.MethodDelete, topic, h.keys[b.moderator], nil), 204)
	if _, err := db.Exec(h.ctx, `DELETE FROM attachments WHERE id = $1`, gone); err != nil {
		t.Fatal(err)
	}

	expectStatus(t, h.do(t, http.MethodPost, topic+"/restore", h.keys[b.moderator], nil), 204)
	res := h.do(t, http.MethodPatch, topic, h.keys["vera"], map[string]any{"revision": 0, "text": "After the restore."})
	expectStatus(t, res, 200)
	if got := items(t, object(t, res.JSON(t), "topic"), "attachments"); len(got) != 0 {
		t.Errorf("attachments after the restore = %v", got)
	}
}

func TestAnAuthorsTopicDeletionChecksRepliesInTheStatement(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "unanswered")

	deleted, err := gh.Repositories(h.rt).Topic.DeleteUnanswered(h.ctx, b.topic.ID)
	if err != nil || deleted {
		t.Errorf("deleting a topic with a live reply as its author = %v, %v, want nothing deleted", deleted, err)
	}

	if _, err = database.From(h.rt).Exec(h.ctx, `UPDATE replies SET deleted_at = now() WHERE id = $1`, b.reply); err != nil {
		t.Fatal(err)
	}
	if deleted, err = gh.Repositories(h.rt).Topic.DeleteUnanswered(h.ctx, b.topic.ID); err != nil || !deleted {
		t.Errorf("deleting a topic whose replies are gone = %v, %v", deleted, err)
	}
}

func TestSlugConflictsAreRetried(t *testing.T) {
	h := apiTest(t)

	calls := 0
	err := txretry.DoOnConflict(h.ctx, database.From(h.rt), func(tx *database.Tx) error {
		calls++
		if calls == 1 {
			return &pgconn.PgError{Code: "23505"}
		}
		return nil
	})
	if err != nil || calls != 2 {
		t.Errorf("a unique violation ran the transaction %d times and returned %v, want a second run", calls, err)
	}
	if err = txretry.Do(h.ctx, database.From(h.rt), func(tx *database.Tx) error {
		return &pgconn.PgError{Code: "23505"}
	}); txretry.Retryable(err) {
		t.Errorf("Do treats a unique violation as retryable: %v", err)
	}
}

func TestAFailingStatementThroughTheRetryIsAnError(t *testing.T) {
	h := apiTest(t)

	affected, err := txretry.Exec(h.ctx, database.From(h.rt),
		`UPDATE topics SET attachment_ids = ARRAY[$1::uuid] WHERE id = $2`, uuid.New(), h.topics["help"].ID)
	if err == nil || affected != 0 {
		t.Errorf("a statement the attachment trigger rejects = %d, %v, want an error", affected, err)
	}
}
