package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicapi "xn--gckvb8fzb.com/hyperuplink/logic/root/account/api"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

func (h *apiHarness) reloadUserByID(id uuid.UUID) (*user.User, error) {
	return gh.Repositories(h.rt).User.GetByUUID(h.ctx, id, common.QueryOptions{WithDeleted: true, Limit: 1})
}

func (h *apiHarness) deleteAccount(t *testing.T, name string, deletePosts bool) {
	t.Helper()
	expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/account", h.keys[name], map[string]any{
		"current_password": testPassword, "delete_posts": deletePosts,
	}), 204)
}

func TestDeletedAccountsLoseTheirNameAndCanNotSignIn(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "leaving")
	h.signUp(t, "Leaving.Member")
	usr := h.users["Leaving.Member"]

	res := h.do(t, http.MethodPost, "/api/v1/topics", h.keys["Leaving.Member"], map[string]any{
		"forum_id": b.outside.String(), "name": "A question that stays", "text": "Staying behind.",
	})
	expectStatus(t, res, 201)
	topicID := object(t, res.JSON(t), "topic")["id"].(string)

	browser := newWebClient(t, app, "en")
	browser.signIn("Leaving.Member", testPassword)
	_, manual, err := logicapi.Create(h.ctx, h.rt, usr, &logicapi.CreateInput{KeyName: "script"})
	if err != nil {
		t.Fatal(err)
	}

	expectProblem(t, h.do(t, http.MethodDelete, "/api/v1/account", h.keys["Leaving.Member"], map[string]any{
		"current_password": "not the password",
	}), 422, "err_password_wrong")
	h.deleteAccount(t, "Leaving.Member", false)

	deleted, err := h.reloadUserByID(usr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(deleted.Username, "deleted-") || deleted.Email != "" || deleted.Password != "" || !deleted.DeletedAt.Valid {
		t.Errorf("after the deletion the account is %q, %q, deleted %v", deleted.Username, deleted.Email, deleted.DeletedAt.Valid)
	}

	expectProblem(t, h.do(t, http.MethodPost, "/api/v1/session", "", map[string]any{
		"username": "Leaving.Member", "password": testPassword,
	}), 401, "username_password_wrong")
	expectProblem(t, h.get(t, "/api/v1/account", manual), 401, "err_apikey_invalid")
	if status, _ := browser.get("/account"); status == 200 {
		t.Error("a browser of the deleted account is still signed in")
	}
	expectStatus(t, h.get(t, "/api/v1/users/Leaving.Member", ""), 404)

	_, err = logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
		Username: "leaving.member", Email: "newcomer@example.org", Password: "a new member passphrase", PasswordRepeat: "a new member passphrase",
	}, logicsession.SignUpOptions{})
	var fe *logicsession.FieldError
	if !errors.As(err, &fe) || fe.Field != "username" {
		t.Errorf("signing up with the retired name = %v, want a username error", err)
	}

	res = h.get(t, "/api/v1/topics/"+topicID, "")
	expectStatus(t, res, 200)
	if author := object(t, object(t, res.JSON(t), "topic"), "author")["username"]; author != deleted.Username {
		t.Errorf("a kept topic shows the author %v, want %s", author, deleted.Username)
	}
}

func TestDeletingWithPostsRemovesThemFromEveryRoute(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "erase")
	h.signUp(t, "eraser")

	res := h.do(t, http.MethodPost, "/api/v1/topics", h.keys["eraser"], map[string]any{
		"forum_id": b.outside.String(), "name": "Zebrawombat questions", "text": "Zebrawombat topic text.",
	})
	expectStatus(t, res, 201)
	top := object(t, res.JSON(t), "topic")
	topicID := top["id"].(string)
	res = h.do(t, http.MethodPost, "/api/v1/topics/"+topicID+"/replies", h.keys["juno"], map[string]any{
		"text": "Zebrawombat answer by juno.",
	})
	expectStatus(t, res, 201)
	junoReply := object(t, res.JSON(t), "reply")["id"].(string)

	res = h.do(t, http.MethodPost, "/api/v1/topics", h.keys["vera"], map[string]any{
		"forum_id": b.outside.String(), "name": "A topic of vera", "text": "Plain text.",
	})
	expectStatus(t, res, 201)
	veraTopic := object(t, res.JSON(t), "topic")["id"].(string)
	res = h.do(t, http.MethodPost, "/api/v1/topics/"+veraTopic+"/replies", h.keys["eraser"], map[string]any{
		"text": "Zebrawombat reply elsewhere.",
	})
	expectStatus(t, res, 201)
	replyID := object(t, res.JSON(t), "reply")["id"].(string)

	search := func() int {
		t.Helper()
		res := h.get(t, "/api/v1/search?q=zebrawombat", h.keys["vera"])
		expectStatus(t, res, 200)
		return len(items(t, res.JSON(t), "results"))
	}
	if n := search(); n == 0 {
		t.Fatal("the posts aren't found before the deletion")
	}

	h.deleteAccount(t, "eraser", true)

	expectStatus(t, h.get(t, "/api/v1/topics/"+topicID, h.keys["vera"]), 404)
	expectStatus(t, h.get(t, "/api/v1/replies/"+replyID, h.keys["vera"]), 404)
	expectStatus(t, h.get(t, "/api/v1/replies/"+junoReply, h.keys["vera"]), 404)
	var junoDeleted bool
	if err := database.From(h.rt).QueryRow(h.ctx, `SELECT deleted_at IS NOT NULL FROM replies WHERE id = $1`, junoReply).Scan(&junoDeleted); err != nil || !junoDeleted {
		t.Errorf("juno's reply in the deleted topic has no deleted_at: %v", err)
	}
	if n := search(); n != 0 {
		t.Errorf("search finds %d posts of the deleted account", n)
	}
	for _, r := range items(t, h.get(t, "/api/v1/topics/"+veraTopic+"/replies", h.keys["vera"]).JSON(t), "replies") {
		if r["id"] == replyID {
			t.Error("the deleted account's reply is still listed under another topic")
		}
	}
	for _, t2 := range items(t, h.get(t, "/api/v1/topics", h.keys["vera"]).JSON(t), "topics") {
		if t2["id"] == topicID {
			t.Error("the deleted account's topic is still in the feed")
		}
	}
	if status, _ := h.webGet(t, app, "/_free-erase/freeforum-erase/"+top["slug"].(string)); status != 404 {
		t.Errorf("the web shows the deleted topic: %d", status)
	}

	expectProblem(t, h.do(t, http.MethodPost, "/api/v1/topics/"+topicID+"/restore", h.keys["admin"], nil), 409, "err_deleted_with_account")
	expectProblem(t, h.do(t, http.MethodPost, "/api/v1/replies/"+replyID+"/restore", h.keys["admin"], nil), 409, "err_deleted_with_account")
	expectStatus(t, h.get(t, "/api/v1/topics/"+topicID, h.keys["vera"]), 404)
	expectStatus(t, h.get(t, "/api/v1/replies/"+replyID, h.keys["vera"]), 404)
}

func TestAccountDeletionNeedsTheSecondFactor(t *testing.T) {
	h := apiTest(t)
	usr, secret := h.otpUser(t, "factorleaver")
	_, key, err := logicapi.Create(h.ctx, h.rt, usr, &logicapi.CreateInput{KeyName: "factor"})
	if err != nil {
		t.Fatal(err)
	}

	expectProblem(t, h.do(t, http.MethodDelete, "/api/v1/account", key, map[string]any{
		"current_password": testPassword,
	}), 422, "err_otp_code_wrong")
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/account", key, map[string]any{
		"current_password": testPassword, "otp_code": code,
	}), 204)
}

func TestTheLastAdministratorCanNotDeleteTheAccount(t *testing.T) {
	h := apiTest(t)
	admin := h.users["admin"]

	others, err := database.Values[uuid.UUID](h.ctx, database.From(h.rt), `UPDATE users SET banned_at = NOW()
		WHERE role = 'admin' AND id <> $1 AND banned_at IS NULL AND deleted_at IS NULL RETURNING id`, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET banned_at = NULL WHERE id = ANY($1)`, others); err != nil {
			t.Error(err)
		}
	})

	expectProblem(t, h.do(t, http.MethodDelete, "/api/v1/account", h.keys["admin"], map[string]any{
		"current_password": testPassword,
	}), 409, "err_last_admin")
	if usr, rerr := h.reloadUser("admin"); rerr != nil || usr.DeletedAt.Valid {
		t.Fatalf("the last administrator was deleted: %v", rerr)
	}
}

func TestMembersDeleteTheirAccountOnTheWeb(t *testing.T) {
	h, app := webTest(t)
	h.signUp(t, "webleaver")

	wc := newWebClient(t, app, "en")
	wc.signIn("webleaver", testPassword)
	res := wc.post("/account/deletion", "/account/deletion", url.Values{"current_password": {"not the password"}})
	res.Body.Close()
	if usr, err := h.reloadUser("webleaver"); err != nil || usr.DeletedAt.Valid {
		t.Fatalf("a wrong password deleted the account: %v", err)
	}

	res = wc.post("/account/deletion", "/account/deletion", url.Values{
		"current_password": {testPassword}, "delete_posts": {"false"},
	})
	res.Body.Close()
	if res.StatusCode != 303 {
		t.Fatalf("the deletion = %d, want a redirect", res.StatusCode)
	}
	if status, _ := wc.get("/account"); status == 200 {
		t.Error("the browser is still signed in after the deletion")
	}
	if _, err := h.reloadUser("webleaver"); err == nil {
		t.Error("the account still has its name")
	}
}

func TestDeletionsFindAFreeNameAndDropTheOldOnes(t *testing.T) {
	h := apiTest(t)
	h.signUp(t, "collider")
	usr := h.users["collider"]
	taken := user.DeletedUsername(usr.ID)

	db := database.From(h.rt)
	if _, err := db.Exec(h.ctx, `INSERT INTO users (username, role, password, email) VALUES ($1, 'user', 'x', '')`, taken); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(h.ctx, `DELETE FROM users WHERE username = $1`, taken); err != nil {
			t.Error(err)
		}
	})
	if _, err := db.Exec(h.ctx, `INSERT INTO renamed_usernames (user_id, old_username) VALUES ($1, 'collider old')`, usr.ID); err != nil {
		t.Fatal(err)
	}

	h.deleteAccount(t, "collider", false)

	deleted, err := h.reloadUserByID(usr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.Username == taken || !strings.HasPrefix(deleted.Username, "deleted-") || len(deleted.Username) > 32 {
		t.Errorf("the deleted account is named %q next to the taken %q", deleted.Username, taken)
	}
	var renamed, named int
	if err = db.QueryRow(h.ctx, `SELECT count(*) FROM renamed_usernames WHERE user_id = $1`, usr.ID).Scan(&renamed); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(h.ctx, `SELECT count(*) FROM apikeys WHERE user_id = $1 AND name <> ''`, usr.ID).Scan(&named); err != nil {
		t.Fatal(err)
	}
	if renamed != 0 || named != 0 {
		t.Errorf("after the deletion %d renamed_usernames rows and %d named keys are left", renamed, named)
	}
}


func TestRestoringAnotherTopicKeepsTheDeletedAccountsReply(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "earlier")
	h.signUp(t, "earlyleaver")

	res := h.do(t, http.MethodPost, "/api/v1/topics", h.keys["vera"], map[string]any{
		"forum_id": b.outside.String(), "name": "Deleted before the account", "text": "A topic of vera.",
	})
	expectStatus(t, res, 201)
	topicID := object(t, res.JSON(t), "topic")["id"].(string)
	res = h.do(t, http.MethodPost, "/api/v1/topics/"+topicID+"/replies", h.keys["earlyleaver"], map[string]any{
		"text": "A reply that has to stay gone.",
	})
	expectStatus(t, res, 201)
	replyID := object(t, res.JSON(t), "reply")["id"].(string)

	expectStatus(t, h.do(t, http.MethodDelete, "/api/v1/topics/"+topicID, h.keys["admin"], nil), 204)
	h.deleteAccount(t, "earlyleaver", true)

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/topics/"+topicID+"/restore", h.keys["admin"], nil), 204)
	expectStatus(t, h.get(t, "/api/v1/topics/"+topicID, h.keys["vera"]), 200)
	expectStatus(t, h.get(t, "/api/v1/replies/"+replyID, h.keys["vera"]), 404)
}
