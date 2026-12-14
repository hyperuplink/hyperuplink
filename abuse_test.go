package main

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicauth "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/auth"
)

func (h *apiHarness) newAccountRules(t *testing.T, in logicauth.UpdateInput) {
	t.Helper()
	if err := logicauth.Update(h.ctx, h.rt, uuid.NullUUID{}, &in); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := logicauth.Update(h.ctx, h.rt, uuid.NullUUID{}, &logicauth.UpdateInput{}); err != nil {
			t.Error(err)
		}
	})
}

func TestSignupsCatchTheHoneypotAndTheHurry(t *testing.T) {
	h, app := webTest(t)

	wc := newWebClient(t, app, "en")
	res := wc.post("/session/signup", "/session/signup", url.Values{
		"username": {"potbot"}, "email": {"potbot@example.org"},
		"password": {"a bot passphrase"}, "password_repeat": {"a bot passphrase"},
		"homepage": {"https://spam.example"},
	})
	res.Body.Close()
	if res.StatusCode != 303 || !strings.HasSuffix(res.Header.Get("Location"), "session/confirm") {
		t.Errorf("a filled honeypot = %d to %q, want the redirect of a signup", res.StatusCode, res.Header.Get("Location"))
	}
	if _, err := h.reloadUser("potbot"); err == nil {
		t.Error("a filled honeypot created an account")
	}

	slow := h.limitedWebApp(t, func(cfg *gh.ServerConfig) { cfg.SignupMinSeconds = 60 })
	hurried := newWebClient(t, slow, "en")
	page := readBody(t, hurried.post("/session/signup", "/session/signup", url.Values{
		"username": {"hurried"}, "email": {"hurried@example.org"},
		"password": {"a hurried passphrase"}, "password_repeat": {"a hurried passphrase"},
	}))
	if !strings.Contains(page, "quicker than a person") {
		t.Error("a signup posted at once shows no message")
	}
	if _, err := h.reloadUser("hurried"); err == nil {
		t.Error("a signup posted at once created an account")
	}
}

func TestNewAccountsGetLimits(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "fresh")
	h.newAccountRules(t, logicauth.UpdateInput{NewAccountDays: 7, NewAccountPostsPerHour: 2})
	h.signUp(t, "freshling")
	h.signUp(t, "linker")

	posted := 0
	post := func(key string, text string) apiResponse {
		posted++
		return h.do(t, http.MethodPost, "/api/v1/topics", key, map[string]any{
			"forum_id": b.outside.String(), "name": "A fresh topic " + strconv.Itoa(posted), "text": text,
		})
	}

	expectStatus(t, post(h.keys["freshling"], "First."), 201)
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["freshling"], map[string]any{
		"text": "Second.",
	}), 201)
	expectProblem(t, post(h.keys["freshling"], "Third."), 429, "err_rate_limited")

	for _, text := range []string{"See https://spam.example", "[a link](https://spam.example)", "![image](https://spam.example/x.png)", "www.spam.example"} {
		expectProblem(t, post(h.keys["linker"], text), 422, "err_new_account_links")
	}
	res := post(h.keys["linker"], "Plain text first.")
	expectStatus(t, res, 201)
	topicID := object(t, res.JSON(t), "topic")["id"].(string)
	expectProblem(t, h.do(t, http.MethodPatch, "/api/v1/topics/"+topicID, h.keys["linker"], map[string]any{
		"text": "Now with https://spam.example", "revision": 0,
	}), 422, "err_new_account_links")

	if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET created_at = NOW() - interval '30 days' WHERE username = 'linker'`); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, post(h.keys["linker"], "Old enough for https://example.org"), 201)
	expectStatus(t, post(h.keys["admin"], "Admins post https://example.org at any age"), 201)
}

func TestFirstPostsWaitForApproval(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "held")
	h.newAccountRules(t, logicauth.UpdateInput{FirstPostApproval: true})
	h.signUp(t, "newcomer")

	forumTopics := func() float64 {
		t.Helper()
		return object(t, h.get(t, "/api/v1/forums/"+b.forum.String(), h.keys["vera"]).JSON(t), "forum")["topics"].(float64)
	}
	before := forumTopics()

	res := h.do(t, http.MethodPost, "/api/v1/topics", h.keys["newcomer"], map[string]any{
		"forum_id": b.forum.String(), "name": "Quasarbeetle first topic", "text": "Held until approved.",
	})
	expectStatus(t, res, 201)
	top := object(t, res.JSON(t), "topic")
	topicID := top["id"].(string)
	if top["held_at"] == nil {
		t.Fatalf("the first topic of a new account isn't held: %v", top)
	}

	expectStatus(t, h.get(t, "/api/v1/topics/"+topicID, h.keys["vera"]), 404)
	if after := forumTopics(); after != before {
		t.Errorf("the forum counts the held topic: %v, before %v", after, before)
	}
	if n := len(items(t, h.get(t, "/api/v1/search?q=quasarbeetle", h.keys["vera"]).JSON(t), "results")); n != 0 {
		t.Errorf("search finds the held topic: %d", n)
	}

	mod := newWebClient(t, app, "en")
	mod.signIn(b.moderator, testPassword)
	if _, page := mod.get("/moderation"); !strings.Contains(page, "Quasarbeetle first topic") {
		t.Error("the moderation page doesn't list the held topic")
	}

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/topics/"+topicID+"/approve", h.keys["vera"], nil), 404)
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/topics/"+topicID+"/approve", h.keys["admin"], nil), 204)
	expectProblem(t, h.do(t, http.MethodPost, "/api/v1/topics/"+topicID+"/approve", h.keys["admin"], nil), 409, "err_post_not_held")
	expectStatus(t, h.get(t, "/api/v1/topics/"+topicID, h.keys["vera"]), 200)
	if after := forumTopics(); after != before+1 {
		t.Errorf("after the approval the forum counts %v topics, want %v", after, before+1)
	}

	res = h.do(t, http.MethodPost, "/api/v1/topics/"+topicID+"/replies", h.keys["newcomer"], map[string]any{"text": "Not held anymore."})
	expectStatus(t, res, 201)
	if object(t, res.JSON(t), "reply")["held_at"] != nil {
		t.Error("a post after an approved one is held")
	}

	h.signUp(t, "replier")
	res = h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["replier"], map[string]any{
		"text": "Zirconpelican held reply.",
	})
	expectStatus(t, res, 201)
	reply := object(t, res.JSON(t), "reply")
	if reply["held_at"] == nil {
		t.Fatal("the first reply of a new account isn't held")
	}
	replyID := reply["id"].(string)
	expectStatus(t, h.get(t, "/api/v1/replies/"+replyID, h.keys["vera"]), 404)

	author := newWebClient(t, app, "en")
	author.signIn("replier", testPassword)
	topicPage := "/_" + "mod-held/modforum-held/" + b.topic.Slug
	if _, page := author.get(topicPage); !strings.Contains(page, "Zirconpelican held reply.") || !strings.Contains(page, "Waiting for approval") {
		t.Error("the author doesn't see the held reply on the topic page")
	}
	other := newWebClient(t, app, "en")
	other.signIn("vera", testPassword)
	if _, page := other.get(topicPage); strings.Contains(page, "Zirconpelican held reply.") {
		t.Error("another member sees the held reply")
	}

	approved := mod.post("/post/moderate?target=reply&id="+reply["short_id"].(string), "/post/approve", url.Values{
		"target": {"reply"}, "id": {reply["short_id"].(string)},
	})
	approved.Body.Close()
	expectStatus(t, h.get(t, "/api/v1/replies/"+replyID, h.keys["vera"]), 200)
	if n := h.moderationRows(t, "moderation_approve", uuid.MustParse(replyID), "", b.category); n != 1 {
		t.Errorf("the approval left %d log rows, want 1", n)
	}
}

func TestNewAccountLimitsHoldUnderParallelPosts(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "burst")
	h.newAccountRules(t, logicauth.UpdateInput{NewAccountDays: 7, NewAccountPostsPerHour: 2})
	h.signUp(t, "burster")

	var wg sync.WaitGroup
	statuses := make([]int, 12)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses[i] = h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["burster"], map[string]any{
				"text": "Burst " + strconv.Itoa(i),
			}).Status
		}()
	}
	wg.Wait()
	created := 0
	for _, s := range statuses {
		if s == 201 {
			created++
		}
	}
	if created != 2 {
		t.Errorf("%d of 12 parallel replies were created with a limit of 2: %v", created, statuses)
	}
}

func TestNewAccountRulesCoverEveryWayIn(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "ways")
	h.newAccountRules(t, logicauth.UpdateInput{NewAccountDays: 7, NewAccountPostsPerHour: 1})
	h.signUp(t, "wayfinder")
	key := h.keys["wayfinder"]

	expectProblem(t, h.do(t, http.MethodPatch, "/api/v1/account", key, map[string]any{
		"signature_text": "Visit https://spam.example",
	}), 422, "err_new_account_links")

	expectProblem(t, h.do(t, http.MethodPost, "/api/v1/topics", key, map[string]any{
		"forum_id": b.outside.String(), "name": "A poll", "text": "Pick one.",
		"kind": "poll", "poll_options": []string{"yes", "www.spam.example"},
	}), 422, "err_new_account_links")

	h.enableAttachments(t, true)
	t.Cleanup(func() { h.enableAttachments(t, false) })
	res := h.upload(t, key, map[string]string{"picture.txt": "an attachment of a new account"})
	expectStatus(t, res, 201)
	attID := items(t, res.JSON(t), "attachments")[0]["id"].(string)
	expectProblem(t, h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", key, map[string]any{
		"text": "With a file.", "attachment_ids": []string{attID},
	}), 422, "err_new_account_links")

	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", key, map[string]any{
		"text": "The refusals above used no slot of the hour.",
	}), 201)
	expectProblem(t, h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", key, map[string]any{
		"text": "This one is over the limit.",
	}), 429, "err_rate_limited")
}

func TestARemovedPostIsNoApprovedPost(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "removed")
	h.signUp(t, "spammedonce")

	res := h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["spammedonce"], map[string]any{
		"text": "Spam before the setting.",
	})
	expectStatus(t, res, 201)
	replyID := object(t, res.JSON(t), "reply")["id"].(string)
	expectStatus(t, h.do(t, http.MethodPost, "/api/v1/replies/"+replyID+"/spam", h.keys["admin"], nil), 204)

	h.newAccountRules(t, logicauth.UpdateInput{FirstPostApproval: true})
	res = h.do(t, http.MethodPost, "/api/v1/topics/"+b.topic.ID.String()+"/replies", h.keys["spammedonce"], map[string]any{
		"text": "After the setting.",
	})
	expectStatus(t, res, 201)
	if object(t, res.JSON(t), "reply")["held_at"] == nil {
		t.Error("an account whose only post was marked as spam posts without approval")
	}
}

func TestEverySignupWaitsTheMinimumTime(t *testing.T) {
	h := apiTest(t)
	slow := h.limitedWebApp(t, func(cfg *gh.ServerConfig) {
		cfg.SignupMinSeconds = 1
		cfg.RateLimitAuth, cfg.RateLimitSignup = 0, 0
	})
	wc := newWebClient(t, slow, "en")

	status, page := wc.get("/session/signup")
	token := csrfField.FindStringSubmatch(page)
	if status != 200 || token == nil {
		t.Fatal("the signup page has no form")
	}
	time.Sleep(1100 * time.Millisecond)
	signup := func(name string) *http.Response {
		return wc.do(http.MethodPost, "/session/signup", url.Values{
			"_csrf": {token[1]}, "username": {name}, "email": {name + "@example.org"},
			"password": {"a patient passphrase"}, "password_repeat": {"a patient passphrase"},
		})
	}
	res := signup("patient")
	res.Body.Close()
	if _, err := h.reloadUser("patient"); err != nil {
		t.Fatalf("a signup after the minimum time failed: %v", err)
	}
	res = signup("impatient")
	res.Body.Close()
	if _, err := h.reloadUser("impatient"); err == nil {
		t.Error("a second signup on the same mark went through without waiting")
	}
}

func TestAFailedSignupDoesNotReturnThePassword(t *testing.T) {
	_, app := webTest(t)

	wc := newWebClient(t, app, "en")
	page := readBody(t, wc.post("/session/signup", "/session/signup", url.Values{
		"username": {"echoed"}, "email": {"echoed@example.org"},
		"password": {"Password1"}, "password_repeat": {"Password1"},
	}))
	if !strings.Contains(page, "list of common passwords") {
		t.Fatal("the signup wasn't rejected")
	}
	if strings.Contains(page, "Password1") {
		t.Error("the rejected signup page contains the typed password")
	}
	if !strings.Contains(page, `value="echoed"`) {
		t.Error("the rejected signup page lost the username")
	}
}
