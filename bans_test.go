package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (h *apiHarness) banState(t *testing.T, username string) (banned bool, until *time.Time, reason string) {
	t.Helper()
	row := struct {
		Banned bool
		Until  *time.Time
		Reason string
	}{}
	if err := database.From(h.rt).QueryRow(h.ctx, `SELECT banned_at IS NOT NULL, banned_until, ban_reason
		FROM users WHERE username = $1`, username).Scan(&row.Banned, &row.Until, &row.Reason); err != nil {
		t.Fatal(err)
	}
	return row.Banned, row.Until, row.Reason
}

func (h *apiHarness) adminRows(t *testing.T, kind string, username string, reason string) int {
	t.Helper()
	n, err := database.Value[int](h.ctx, database.From(h.rt), `SELECT COUNT(*)::int FROM activities
		WHERE kind = $1 AND context->>'username' = $2 AND COALESCE(context->>'reason', '') = $3`,
		kind, username, reason)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAdminsBanWithAReasonAndAnEnd(t *testing.T) {
	h, app := webTest(t)
	h.signUp(t, "tempbanned")
	target := h.users["tempbanned"]

	admin := newWebClient(t, app, "en")
	admin.signIn("admin", testPassword)
	form := "/admin/users/ban?user=" + target.ID.String()
	status, body := admin.get(form)
	if status != 200 || !strings.Contains(body, `name="days"`) {
		t.Fatalf("the ban form = %d", status)
	}
	res := admin.post(form, "/admin/users/ban", url.Values{
		"id": {target.ID.String()}, "reason": {"flooding the help forum"}, "days": {"7"},
	})
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("banning = %d", res.StatusCode)
	}

	banned, until, reason := h.banState(t, "tempbanned")
	if !banned || until == nil || reason != "flooding the help forum" {
		t.Fatalf("ban state = %v, %v, %q", banned, until, reason)
	}
	if d := time.Until(*until); d < 6*24*time.Hour || d > 8*24*time.Hour {
		t.Errorf("the ban ends in %v, want about a week", d)
	}
	if n := h.adminRows(t, "admin_ban", "tempbanned", "flooding the help forum"); n != 1 {
		t.Errorf("admin_ban rows = %d, want 1", n)
	}
	if _, logs := admin.get("/admin/logs"); !strings.Contains(logs, "Banned a user") || !strings.Contains(logs, "flooding the help forum") {
		t.Error("the admin log doesn't show the ban with its reason")
	}

	expectProblem(t, h.get(t, "/api/v1/account", h.keys["tempbanned"]), 401, "err_apikey_invalid")
	if _, err := logicsession.CheckPassword(h.ctx, h.rt, "tempbanned", testPassword, "192.0.2.110"); !errors.Is(err, errs.ErrAccountBanned) {
		t.Errorf("signing in while banned = %v, want %v", err, errs.ErrAccountBanned)
	}
	if _, err := logicsession.CheckPassword(h.ctx, h.rt, "tempbanned", "wrong-password", "192.0.2.110"); !errors.Is(err, errs.ErrUsernamePasswordWrong) {
		t.Errorf("a wrong password for a banned account = %v, want the usual answer", err)
	}

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/admin/users/"+target.ID.String()+"/unban", h.keys["admin"], nil), 204)
	if banned, until, reason = h.banState(t, "tempbanned"); banned || until != nil || reason != "" {
		t.Errorf("ban state after the unban = %v, %v, %q", banned, until, reason)
	}
	if n := h.adminRows(t, "admin_unban", "tempbanned", ""); n != 1 {
		t.Errorf("admin_unban rows = %d, want 1", n)
	}
}

func TestTemporaryBansEndOnTheirOwn(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "expiring")
	h.signUp(t, "forever")

	for name, days := range map[string]int{"expiring": 1, "forever": 0} {
		expectStatus(t, h.do(t, http.MethodPost, "/api/v1/admin/users/"+h.users[name].ID.String()+"/ban", h.keys["admin"],
			map[string]any{"days": days, "reason": "test"}), 204)
	}
	if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET banned_until = (NOW() AT TIME ZONE 'UTC') - interval '1 minute'
		WHERE username = 'expiring'`); err != nil {
		t.Fatal(err)
	}

	if err := logicusers.LiftExpiredBans(h.ctx, h.rt); err != nil {
		t.Fatal(err)
	}
	if banned, _, _ := h.banState(t, "expiring"); banned {
		t.Error("an expired ban wasn't lifted")
	}
	if _, err := logicsession.CheckPassword(h.ctx, h.rt, "expiring", testPassword, "192.0.2.111"); err != nil {
		t.Errorf("signing in after the ban ended = %v", err)
	}
	if banned, _, _ := h.banState(t, "forever"); !banned {
		t.Error("a ban without an end was lifted")
	}
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/admin/users/"+h.users["forever"].ID.String()+"/unban", h.keys["admin"], nil), 204)
}

func TestAdminsCantBanOrDeleteThemselvesOrTheLastAdmin(t *testing.T) {
	h := apiTest(t)
	admin := h.users["admin"]
	self := "/api/v1/admin/users/" + admin.ID.String()

	expectProblem(t, h.do(t, http.MethodPost, self+"/ban", h.keys["admin"], nil), 422, "err_admin_self")
	expectProblem(t, h.do(t, http.MethodDelete, self, h.keys["admin"], nil), 422, "err_admin_self")

	if _, err := logicusers.Ban(h.ctx, h.rt, h.users["vera"].ID, h.perms(admin), &logicusers.BanInput{ID: admin.ID.String()}); !errors.Is(err, errs.ErrLastAdmin) {
		t.Errorf("banning the last administrator = %v, want %v", err, errs.ErrLastAdmin)
	}
	if err := logicusers.Delete(h.ctx, h.rt, h.users["vera"].ID, &logicusers.UserInput{ID: admin.ID.String()}); !errors.Is(err, errs.ErrLastAdmin) {
		t.Errorf("deleting the last administrator = %v, want %v", err, errs.ErrLastAdmin)
	}

	h.signUp(t, "secondadmin")
	if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET role = 'admin' WHERE username = 'secondadmin'`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET role = 'user', banned_at = NULL, banned_until = NULL
			WHERE username = 'secondadmin'`); err != nil {
			t.Error(err)
		}
	})
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/admin/users/"+h.users["secondadmin"].ID.String()+"/ban", h.keys["admin"], nil), 204)
}

func TestBanningFromTheQueueClosesTheReports(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "banqueue")
	h.signUp(t, "spammer")

	res := h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["spammer"], map[string]any{"text": "Cheap modems!"})
	expectStatus(t, res, 201)
	reply := object(t, res.JSON(t), "reply")
	replyID, short := reply["id"].(string), reply["short_id"].(string)
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/reports", h.keys["juno"], map[string]any{
		"target": "reply", "id": replyID, "reason": "spam",
	}), 201)
	t.Cleanup(func() {
		if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET banned_at = NULL, banned_until = NULL
			WHERE username = 'spammer'`); err != nil {
			t.Error(err)
		}
	})

	mod := newWebClient(t, app, "en")
	mod.signIn(b.moderator, testPassword)
	if _, body := mod.get("/moderation"); strings.Contains(body, "admin/users/ban?") {
		t.Error("a moderator who isn't an administrator sees the ban link")
	}
	if status, body := mod.get("/admin/users/ban?user=" + h.users["spammer"].ID.String()); status == 200 && strings.Contains(body, `name="days"`) {
		t.Error("a moderator who isn't an administrator got the ban form")
	}
	expectProblem(t, h.do(t, http.MethodPost, "/api/v1/admin/users/"+h.users["spammer"].ID.String()+"/ban", h.keys[b.moderator], nil), 403, "err_forbidden")

	admin := newWebClient(t, app, "en")
	admin.signIn("admin", testPassword)
	_, queue := admin.get("/moderation")
	if !strings.Contains(queue, "admin/users/ban?user="+h.users["spammer"].ID.String()) {
		t.Fatal("the administrator's queue has no ban link for the reported author")
	}
	form := "/admin/users/ban?user=" + h.users["spammer"].ID.String() + "&target=reply&post=" + short
	res2 := admin.post(form, "/admin/users/ban", url.Values{
		"id": {h.users["spammer"].ID.String()}, "target": {"reply"}, "post": {short}, "reason": {"spam"},
	})
	res2.Body.Close()
	if res2.StatusCode != http.StatusSeeOther || !strings.Contains(res2.Header.Get("Location"), "moderation") {
		t.Errorf("banning from the queue = %d %s", res2.StatusCode, res2.Header.Get("Location"))
	}

	resolution, err := database.Value[string](h.ctx, database.From(h.rt),
		`SELECT resolution FROM postevents WHERE type = 'report' AND reply_id = $1`, replyID)
	if err != nil || resolution != "banned" {
		t.Errorf("report resolution = %q, %v, want banned", resolution, err)
	}
}

func TestAdminsBanningEachOtherLeaveAnAdministrator(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "duelist")
	db := database.From(h.rt)
	if _, err := db.Exec(h.ctx, `UPDATE users SET role = 'admin' WHERE username = 'duelist'`); err != nil {
		t.Fatal(err)
	}
	reset := func() {
		if _, err := db.Exec(h.ctx, `UPDATE users SET banned_at = NULL, banned_until = NULL, ban_reason = ''
			WHERE username IN ('admin', 'duelist')`); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		reset()
		if _, err := db.Exec(h.ctx, `UPDATE users SET role = 'user' WHERE username = 'duelist'`); err != nil {
			t.Error(err)
		}
	})

	admin, duelist := h.users["admin"], h.users["duelist"]
	for round := range 15 {
		var wg sync.WaitGroup
		for _, pair := range [][2]*user.User{{admin, duelist}, {duelist, admin}} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _ = logicusers.Ban(h.ctx, h.rt, pair[0].ID, h.perms(admin), &logicusers.BanInput{ID: pair[1].ID.String()})
			}()
		}
		wg.Wait()

		active, err := database.Value[int](h.ctx, db, `SELECT COUNT(*)::int FROM users
			WHERE role = 'admin' AND banned_at IS NULL AND deleted_at IS NULL`)
		if err != nil {
			t.Fatal(err)
		}
		if active < 1 {
			t.Fatalf("round %d left no active administrator", round+1)
		}
		reset()
	}
}

func TestBannedMembersGetNoReplyNotifications(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "notify")
	h.signUp(t, "notifiedbanned")

	res := h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["notifiedbanned"], map[string]any{"text": "I was here."})
	expectStatus(t, res, 201)
	notified := func() bool {
		t.Helper()
		users, err := gh.Repositories(h.rt).User.AllToNotifyForReply(h.ctx, b.topic.ID, uuid.New(), h.users["juno"].ID, b.category, common.QueryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range users {
			if u.Username == "notifiedbanned" {
				return true
			}
		}
		return false
	}
	if !notified() {
		t.Fatal("the member isn't notified before the ban, so the test proves nothing")
	}
	if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET banned_at = NOW() WHERE username = 'notifiedbanned'`); err != nil {
		t.Fatal(err)
	}
	if notified() {
		t.Error("a banned member is still notified of replies")
	}
}
