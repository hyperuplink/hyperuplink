package main

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/links"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func TestReplyTokensAreSignedPerMemberAndTopic(t *testing.T) {
	h := apiTest(t)
	b := h.modBoard(t, "tokens")
	vera := h.users["vera"]

	token, err := links.ReplyToken(h.ctx, h.rt, vera.ID, b.topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	userID, topicID, err := links.ParseReplyToken(h.ctx, h.rt, token)
	if err != nil || userID != vera.ID || topicID != b.topic.ID {
		t.Fatalf("the token parses to %s, %s: %v", userID, topicID, err)
	}

	other, err := links.ReplyToken(h.ctx, h.rt, h.users["juno"].ID, b.topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	parts, otherParts := strings.Split(token, "."), strings.Split(other, ".")
	for _, forged := range []string{
		otherParts[0] + "." + parts[1] + "." + parts[2],
		parts[0] + "." + parts[1] + "." + otherParts[2],
		token + "x",
		"not-a-token",
	} {
		if _, _, err = links.ParseReplyToken(h.ctx, h.rt, forged); !errors.Is(err, errs.ErrUnsubscribeTokenWrong) {
			t.Errorf("a forged token %q = %v", forged, err)
		}
	}
}

func TestUnsubscribeLinksChangeNothingUntilPosted(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "optout")
	vera := h.users["vera"]

	token, err := links.ReplyToken(h.ctx, h.rt, vera.ID, b.topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	notified := func() bool {
		t.Helper()
		users, nerr := gh.Repositories(h.rt).User.AllToNotifyForReply(h.ctx,
			b.topic.ID, b.reply, h.users["juno"].ID, b.category, common.QueryOptions{})
		if nerr != nil {
			t.Fatal(nerr)
		}
		for _, u := range users {
			if u.ID == vera.ID {
				return true
			}
		}
		return false
	}
	if !notified() {
		t.Fatal("vera isn't notified about replies in her own topic to begin with")
	}

	wc := newWebClient(t, app, "en")
	status, page := wc.get("/session/unsubscribe?token=" + url.QueryEscape(token))
	if status != 200 || !strings.Contains(page, "vera") || !strings.Contains(page, `value="topic"`) {
		t.Fatalf("the unsubscribe page = %d without the account and the topic", status)
	}
	if !notified() {
		t.Error("opening the link alone stopped the notifications")
	}

	res := wc.post("/session/unsubscribe?token="+url.QueryEscape(token), "/session/unsubscribe", url.Values{
		"token": {token}, "scope": {"topic"},
	})
	res.Body.Close()
	if notified() {
		t.Error("vera is still notified about the topic she opted out of")
	}
	profile, err := settingRepo.GetOrCreateUserProfile(h.ctx, gh.Repositories(h.rt).Setting, vera.ID)
	if err != nil || !profile.JSONValue.NotifyOnReply {
		t.Fatalf("opting out of one topic switched all notifications off: %v", err)
	}

	res = wc.post("/session/unsubscribe?token="+url.QueryEscape(token), "/session/unsubscribe", url.Values{
		"token": {token}, "scope": {"all"},
	})
	res.Body.Close()
	if profile, err = settingRepo.GetOrCreateUserProfile(h.ctx, gh.Repositories(h.rt).Setting, vera.ID); err != nil || profile.JSONValue.NotifyOnReply {
		t.Errorf("all notifications are still on: %v", err)
	}
	profile.JSONValue.NotifyOnReply = true
	if err = settingRepo.Update(h.ctx, gh.Repositories(h.rt).Setting, profile); err != nil {
		t.Fatal(err)
	}
	if _, err = database.From(h.rt).Exec(h.ctx, `DELETE FROM notification_optouts WHERE user_id = $1`, vera.ID); err != nil {
		t.Fatal(err)
	}

	if _, page = wc.get("/session/unsubscribe?token=" + url.QueryEscape(token+"x")); !strings.Contains(page, "link to stop notifications is invalid") {
		t.Error("a forged token doesn't show the invalid message")
	}
}

func TestLinkKeysAreLongEnoughAndSeededOnce(t *testing.T) {
	h := apiTest(t)

	if err := links.CheckKey("board"); err == nil {
		t.Error("a LinkKey of five bytes was accepted")
	}
	if err := links.CheckKey(strings.Repeat("k", 32)); err != nil {
		t.Errorf("a LinkKey of 32 bytes was rejected: %v", err)
	}
	if err := links.CheckKey(""); err != nil {
		t.Errorf("an empty LinkKey was rejected: %v", err)
	}

	repo := gh.Repositories(h.rt).Setting
	before, err := settingRepo.GetByID[setting.LinkKey](h.ctx, repo, "link_key")
	if err != nil {
		t.Fatal(err)
	}
	second := &setting.Setting[setting.LinkKey]{ID: "link_key", JSONValue: setting.LinkKey{Key: "00"}}
	if err = settingRepo.CreateIfMissing(h.ctx, repo, second); err != nil {
		t.Fatalf("a second instance seeding the key failed: %v", err)
	}
	after, err := settingRepo.GetByID[setting.LinkKey](h.ctx, repo, "link_key")
	if err != nil || after.JSONValue.Key != before.JSONValue.Key {
		t.Errorf("a second seeding replaced the key: %v", err)
	}
}

func TestMembersTurnTopicNotificationsOffAndOnAgain(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "toggle")
	vera := h.users["vera"]
	topicPage := "/_mod-toggle/modforum-toggle/" + b.topic.Slug

	wc := newWebClient(t, app, "en")
	wc.signIn("vera", testPassword)
	toggle := func(on string) {
		t.Helper()
		res := wc.post(topicPage, "/account/notifications", url.Values{"topic_id": {b.topic.ID.String()}, "on": {on}})
		res.Body.Close()
	}
	optedOut := func() bool {
		t.Helper()
		out, err := gh.Repositories(h.rt).User.HasOptedOutOfTopic(h.ctx, vera.ID, b.topic.ID)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	if _, page := wc.get(topicPage); !strings.Contains(page, "Stop reply notifications for this topic") {
		t.Fatal("the topic page has no button to stop its notifications")
	}
	toggle("false")
	if !optedOut() {
		t.Fatal("the button didn't stop the topic's notifications")
	}
	if _, page := wc.get(topicPage); !strings.Contains(page, "Get reply notifications for this topic again") {
		t.Error("the topic page doesn't offer to turn the notifications on again")
	}
	toggle("true")
	if optedOut() {
		t.Error("the button didn't turn the topic's notifications on again")
	}
}

func TestUnsubscribePagesHideTopicsTheMemberCanNoLongerRead(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "unread")
	token, err := links.ReplyToken(h.ctx, h.rt, h.users["vera"].ID, b.topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	h.setDefaultPermission(t, permission.LevelNone)

	wc := newWebClient(t, app, "en")
	if _, page := wc.get("/session/unsubscribe?token=" + url.QueryEscape(token)); strings.Contains(page, b.topic.Name) || strings.Contains(page, `value="topic"`) {
		t.Error("the page shows a topic the member can't read anymore")
	}
}

func TestTopicPagesPointToTheProfileWhileNotificationsAreOff(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "profileoff")
	h.signUp(t, "quietmember")
	usr := h.users["quietmember"]

	profile, err := settingRepo.GetOrCreateUserProfile(h.ctx, gh.Repositories(h.rt).Setting, usr.ID)
	if err != nil {
		t.Fatal(err)
	}
	profile.JSONValue.NotifyOnReply = false
	if err = settingRepo.Update(h.ctx, gh.Repositories(h.rt).Setting, profile); err != nil {
		t.Fatal(err)
	}

	wc := newWebClient(t, app, "en")
	wc.signIn("quietmember", testPassword)
	_, page := wc.get("/_mod-profileoff/modforum-profileoff/" + b.topic.Slug)
	if strings.Contains(page, "Stop reply notifications for this topic") || !strings.Contains(page, "Reply notifications are off in your profile") {
		t.Error("the topic page offers a topic toggle while all notifications are off")
	}
}

func TestBannedMembersSeeNoTopicOnTheUnsubscribePage(t *testing.T) {
	h, app := webTest(t)
	b := h.modBoard(t, "bannedlink")
	h.setDefaultPermission(t, permission.LevelNone)
	member := h.users[b.moderator]
	token, err := links.ReplyToken(h.ctx, h.rt, member.ID, b.topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	page := func() string {
		t.Helper()
		_, body := newWebClient(t, app, "en").get("/session/unsubscribe?token=" + url.QueryEscape(token))
		return body
	}

	if !strings.Contains(page(), b.topic.Name) {
		t.Fatal("a member who reads the category through a group doesn't see the topic")
	}
	if _, err = database.From(h.rt).Exec(h.ctx, `UPDATE users SET banned_at = NOW() WHERE id = $1`, member.ID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := database.From(h.rt).Exec(h.ctx, `UPDATE users SET banned_at = NULL WHERE id = $1`, member.ID); err != nil {
			t.Error(err)
		}
	})
	if strings.Contains(page(), b.topic.Name) {
		t.Error("a banned member sees the name of a topic that guests can't read")
	}
}
