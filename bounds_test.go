package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicattachments "xn--gckvb8fzb.com/hyperuplink/logic/helpers/attachments"
	logicsearch "xn--gckvb8fzb.com/hyperuplink/logic/root/search"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func TestPostTextsHaveAnUpperBound(t *testing.T) {
	h := apiTest(t)

	path := "/api/v1/topics/" + h.topics["help"].ShortID + "/replies"
	res := h.do(t, http.MethodPost, path, h.keys["vera"], map[string]any{
		"text": strings.Repeat("a", 65536),
	})
	expectStatus(t, res, 201)
	t.Cleanup(func() {
		if _, err := database.From(h.rt).Exec(h.ctx, `DELETE FROM replies WHERE id = $1`,
			object(t, res.JSON(t), "reply")["id"]); err != nil {
			t.Error(err)
		}
	})
	expectProblem(t, h.do(t, http.MethodPost, path, h.keys["vera"], map[string]any{
		"text": strings.Repeat("a", 65537),
	}), 422, "validation")
}

func TestAttachmentsPerPostAndPerDayHaveLimits(t *testing.T) {
	h := apiTest(t)
	h.enableAttachments(t, true)
	t.Cleanup(func() { h.enableAttachments(t, false) })

	five := map[string]string{}
	for i := range 5 {
		five[fmt.Sprintf("part%d.txt", i)] = fmt.Sprintf("part %d of five", i)
	}
	expectProblem(t, h.upload(t, h.keys["vera"], five), 422, "err_attachment_too_many")

	repo := gh.Repositories(h.rt).Setting
	atts, err := settingRepo.GetByID[setting.Attachments](h.ctx, repo, "attachments")
	if err != nil {
		t.Fatal(err)
	}
	uploaded, err := gh.Repositories(h.rt).Attachment.CountForAuthorLastDay(h.ctx, h.users["vera"].ID)
	if err != nil {
		t.Fatal(err)
	}
	atts.JSONValue.DailyUploadLimit = uploaded + 3
	if err = settingRepo.Update(h.ctx, repo, atts); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		atts.JSONValue.DailyUploadLimit = 0
		if err := settingRepo.Update(h.ctx, repo, atts); err != nil {
			t.Error(err)
		}
	})

	expectStatus(t, h.upload(t, h.keys["vera"], map[string]string{"a.txt": "first", "b.txt": "second"}), 201)
	expectProblem(t, h.upload(t, h.keys["vera"], map[string]string{"c.txt": "third", "d.txt": "fourth"}), 422, "err_attachment_quota_exceeded")
	expectStatus(t, h.upload(t, h.keys["vera"], map[string]string{"c.txt": "third"}), 201)
	expectProblem(t, h.upload(t, h.keys["vera"], map[string]string{"d.txt": "fourth"}), 422, "err_attachment_quota_exceeded")
	expectStatus(t, h.upload(t, h.keys["juno"], map[string]string{"e.txt": "someone else's"}), 201)
}

func TestOrphanedAttachmentsAreDeletedAfterADay(t *testing.T) {
	h := apiTest(t)

	insert := func(age string) uuid.UUID {
		t.Helper()
		id := uuid.New()
		if _, err := database.From(h.rt).Exec(h.ctx,
			`INSERT INTO attachments (id, author_id, filename, mime_type, checksum, created_at)
			 VALUES ($1, $2, 'orphan.txt', 'text/plain', $3, now() - $4::interval)`,
			id, h.users["vera"].ID, id.String(), age,
		); err != nil {
			t.Fatal(err)
		}
		return id
	}

	old := insert("2 days")
	fresh := insert("1 hour")
	used := insert("2 days")
	if _, err := database.From(h.rt).Exec(h.ctx,
		`UPDATE replies SET attachment_ids = array_append(attachment_ids, $1)
		 WHERE id = (SELECT id FROM replies ORDER BY created_at LIMIT 1)`, used,
	); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := database.From(h.rt).Exec(h.ctx,
			`UPDATE replies SET attachment_ids = array_remove(attachment_ids, $1)`, used,
		); err != nil {
			t.Error(err)
		}
		if _, err := database.From(h.rt).Exec(h.ctx,
			`DELETE FROM attachments WHERE id = ANY($1)`, []uuid.UUID{fresh, used},
		); err != nil {
			t.Error(err)
		}
	})

	if err := logicattachments.CleanupOrphans(h.ctx, h.rt); err != nil {
		t.Fatal(err)
	}

	for id, kept := range map[uuid.UUID]bool{old: false, fresh: true, used: true} {
		var n int
		if err := database.From(h.rt).QueryRow(h.ctx,
			`SELECT count(*) FROM attachments WHERE id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if (n == 1) != kept {
			t.Errorf("attachment %s kept = %v, want %v", id, n == 1, kept)
		}
	}
}

func TestSearchInputHasAnUpperBound(t *testing.T) {
	h := apiTest(t)

	admin := h.users["admin"]
	for _, in := range []*logicsearch.Input{
		{Query: strings.Repeat("q", 257), FTitle: true},
		{Query: "modem", Author: strings.Repeat("a", 33), FTitle: true},
	} {
		in.Normalize()
		if _, err := logicsearch.Query(h.ctx, h.rt, h.perms(admin), in); !errors.Is(err, errs.ErrValidation) {
			t.Errorf("an oversized search = %v, want a validation error", err)
		}
	}
}

func TestOrphanCleanupAndAReferenceDontLeaveADanglingId(t *testing.T) {
	h := apiTest(t)
	db := database.From(h.rt)

	orphan := func() uuid.UUID {
		t.Helper()
		id := uuid.New()
		if _, err := db.Exec(h.ctx,
			`INSERT INTO attachments (id, author_id, filename, mime_type, checksum, created_at)
			 VALUES ($1, $2, 'race.txt', 'text/plain', $3, now() - interval '2 days')`,
			id, h.users["vera"].ID, id.String(),
		); err != nil {
			t.Fatal(err)
		}
		return id
	}
	var replyID uuid.UUID
	if err := db.QueryRow(h.ctx, `SELECT id FROM replies ORDER BY created_at LIMIT 1`).Scan(&replyID); err != nil {
		t.Fatal(err)
	}
	reference := `UPDATE replies SET attachment_ids = array_append(attachment_ids, $1) WHERE id = $2`
	t.Cleanup(func() {
		if _, err := db.Exec(h.ctx, `UPDATE replies SET attachment_ids = NULL WHERE id = $1`, replyID); err != nil {
			t.Error(err)
		}
	})

	first := orphan()
	tx, err := db.Tx(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = database.Exec(h.ctx, tx, reference, first, replyID); err != nil {
		t.Fatal(err)
	}
	done := make(chan bool)
	go func() {
		deleted, derr := gh.Repositories(h.rt).Attachment.DeleteOrphan(h.ctx, first)
		if derr != nil {
			t.Error(derr)
		}
		done <- deleted
	}()
	time.Sleep(300 * time.Millisecond)
	if err = tx.Commit(h.ctx); err != nil {
		t.Fatal(err)
	}
	if <-done {
		t.Error("the cleanup deleted an attachment that a post referenced while it waited")
	}

	if _, err = db.Exec(h.ctx, `UPDATE replies SET attachment_ids = NULL WHERE id = $1`, replyID); err != nil {
		t.Fatal(err)
	}
	second := orphan()
	cleanup, err := db.Tx(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = database.Exec(h.ctx, cleanup, `SELECT 1 FROM attachments WHERE id = $1 FOR UPDATE`, second); err != nil {
		t.Fatal(err)
	}
	referenced := make(chan error)
	go func() {
		_, rerr := db.Exec(h.ctx, reference, second, replyID)
		referenced <- rerr
	}()
	time.Sleep(300 * time.Millisecond)
	if _, err = database.Exec(h.ctx, cleanup, `DELETE FROM attachments WHERE id = $1`, second); err != nil {
		t.Fatal(err)
	}
	if err = cleanup.Commit(h.ctx); err != nil {
		t.Fatal(err)
	}
	if rerr := <-referenced; rerr == nil {
		t.Error("a post referenced an attachment that the cleanup deleted meanwhile")
	}
}
