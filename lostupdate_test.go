package main

import (
	"testing"

	"xn--gckvb8fzb.com/glides/services/repositories/common"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicprofile "xn--gckvb8fzb.com/hyperuplink/logic/root/account/profile"
	logicsettings "xn--gckvb8fzb.com/hyperuplink/logic/root/account/settings"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
)

func TestAStaleProfileSaveKeepsAConcurrentBan(t *testing.T) {
	h := apiTest(t)

	if _, err := logicsession.SignUp(h.ctx, h.rt, &logicsession.SignUpInput{
		Username:       "staleprofile",
		Email:          "staleprofile@example.org",
		Password:       testPassword,
		PasswordRepeat: testPassword,
	}, logicsession.SignUpOptions{Activate: true}); err != nil {
		t.Fatal(err)
	}
	stale, err := h.reloadUser("staleprofile")
	if err != nil {
		t.Fatal(err)
	}

	admin := h.users["admin"]
	if _, err = logicusers.Ban(h.ctx, h.rt, admin.ID, h.perms(admin), &logicusers.BanInput{ID: stale.ID.String()}); err != nil {
		t.Fatal(err)
	}

	if err = logicprofile.Update(h.ctx, h.rt, stale, &logicprofile.UpdateInput{SignatureText: "written late"}); err != nil {
		t.Fatal(err)
	}
	if err = logicsettings.Update(h.ctx, h.rt, stale, &logicsettings.UpdateInput{Language: "de", Timezone: "UTC"}); err != nil {
		t.Fatal(err)
	}

	after, err := gh.Repositories(h.rt).User.GetByUUID(h.ctx, stale.ID, common.QueryOptions{WithBanned: true, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !after.BannedAt.Valid {
		t.Error("saving the profile from a copy loaded before the ban lifted the ban")
	}
	if after.SignatureText != "written late" || after.Language != "de" {
		t.Errorf("the late writes were lost: signature %q, language %q", after.SignatureText, after.Language)
	}
}
