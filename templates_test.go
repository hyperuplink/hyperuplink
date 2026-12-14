package main

import (
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/worker/targets/tmpl"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/emailchange"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/passwordreset"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/confirmation/signupconfirmation"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/emailchanged"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/emailchangerequested"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/replynotification"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/signupattempt"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/twofactorreset"
	"xn--gckvb8fzb.com/hyperuplink/models/reply"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

var updateGolden = flag.Bool("update-golden", false,
	"rewrite testdata/golden from current template output")

func fixtureSystem() *setting.System {
	return &setting.System{
		Name:    "Example Board",
		BaseURL: "https://board.example.org",
	}
}

func fixtureSignup(t *testing.T) *signupconfirmation.SignupConfirmation {
	t.Helper()

	entity, err := signupconfirmation.New(
		&user.User{
			Username:         "alice",
			EmailUnconfirmed: "alice@example.org",
			Language:         "en",
		},
		"Signup Confirmation",
		"z8nQ2vJ0kV7xWm4pR9tL1sB6hD3fG5cY0aE2uI8oK4M",
		"session/confirm?token=z8nQ2vJ0kV7xWm4pR9tL1sB6hD3fG5cY0aE2uI8oK4M",
	)
	if err != nil {
		t.Fatalf("signup fixture: %v", err)
	}

	entity.SetSystem(fixtureSystem())

	return entity
}

func fixtureReply(t *testing.T) *replynotification.ReplyNotification {
	t.Helper()

	entity, err := replynotification.New(
		&user.User{
			Username: "alice",
			Email:    "alice@example.org",
			Language: "en",
		},
		"New reply to a topic you follow",
	)
	if err != nil {
		t.Fatalf("reply fixture: %v", err)
	}

	rep := &reply.Reply{
		ID:      uuid.MustParse("019f64dc-7248-79f8-8ca7-b3cc23888087"),
		ShortID: "3Kf9vQ",
		Text:    "Have you tried turning it *off* and on again?",
		HTML:    "<p>Have you tried turning it <em>off</em> and on again?</p>",
	}

	entity.SetReply(rep, "bob", "_general/support/help#post-"+rep.ShortID)
	entity.SetUnsubscribe("session/unsubscribe?token=AbCdEfGhIjKlMnOpQrStUv.WxYz0123456789AbCdEfGh.IjKlMnOpQrStUvWxYz0123")
	entity.SetCategory("General", "_general")
	entity.SetForum("Support", "_general/support")
	entity.SetTopic(
		uuid.MustParse("019f64dc-7248-79f8-8ca7-b3cc238880aa"),
		"Help",
		"_general/support/help",
	)

	entity.SetSystem(fixtureSystem())

	return entity
}

func fixtureSignupAttempt(t *testing.T) *signupattempt.SignupAttempt {
	t.Helper()

	entity, err := signupattempt.New(
		&user.User{
			Username: "alice",
			Email:    "alice@example.org",
			Language: "en",
		},
		"Someone tried to sign up with your address",
		"session/signin",
	)
	if err != nil {
		t.Fatalf("signup attempt fixture: %v", err)
	}

	entity.SetSystem(fixtureSystem())

	return entity
}

func fixturePasswordReset(t *testing.T) *passwordreset.PasswordReset {
	t.Helper()

	entity, err := passwordreset.New(
		&user.User{
			Username: "alice",
			Email:    "alice@example.org",
			Language: "en",
		},
		"Password reset",
		"q3Wm8tY1pB6vX0nK4rJ7sH2dF9gL5cZ1aE8uI3oM6N",
		"session/reset?token=q3Wm8tY1pB6vX0nK4rJ7sH2dF9gL5cZ1aE8uI3oM6N",
	)
	if err != nil {
		t.Fatalf("password reset fixture: %v", err)
	}

	entity.SetSystem(fixtureSystem())

	return entity
}

func fixtureEmailChange(t *testing.T) *emailchange.EmailChange {
	t.Helper()

	entity, err := emailchange.New(
		&user.User{
			Username:         "alice",
			Email:            "alice@example.org",
			EmailUnconfirmed: "alice@example.net",
			Language:         "en",
		},
		"Confirm your new address",
		"h5Tq0wE7rY2uI9oP4aS1dF6gH3jK8lZ0xC5vB2nM7Q",
		"session/confirm?token=h5Tq0wE7rY2uI9oP4aS1dF6gH3jK8lZ0xC5vB2nM7Q",
	)
	if err != nil {
		t.Fatalf("email change fixture: %v", err)
	}

	entity.SetSystem(fixtureSystem())

	return entity
}

func fixtureEmailChanged(t *testing.T) *emailchanged.EmailChanged {
	t.Helper()

	entity, err := emailchanged.New(
		&user.User{
			Username: "alice",
			Email:    "alice@example.net",
			Language: "en",
		},
		"alice@example.org",
		false,
		"The address of your account was changed",
	)
	if err != nil {
		t.Fatalf("email changed fixture: %v", err)
	}

	entity.SetSystem(fixtureSystem())

	return entity
}

func fixtureEmailChangeRequested(t *testing.T) *emailchangerequested.EmailChangeRequested {
	t.Helper()

	entity, err := emailchangerequested.New(
		&user.User{
			Username: "alice",
			Email:    "alice@example.org",
			Language: "en",
		},
		"alice@example.net",
		"A change of your address was requested",
	)
	if err != nil {
		t.Fatalf("email change requested fixture: %v", err)
	}

	entity.SetSystem(fixtureSystem())

	return entity
}

func fixtureTwofactorReset(t *testing.T) *twofactorreset.TwofactorReset {
	t.Helper()

	entity, err := twofactorreset.New(
		&user.User{
			Username: "alice",
			Email:    "alice@example.org",
			Language: "en",
		},
		"Two-factor authentication was switched off",
	)
	if err != nil {
		t.Fatalf("twofactor reset fixture: %v", err)
	}

	entity.SetSystem(fixtureSystem())

	return entity
}

type goldenCase struct {
	spec    tmpl.Spec
	jobType asyncjob.JobType
	subType asyncjob.JobSubType
	lang    string
	data    func(*testing.T) any
}

func (c goldenCase) key() string {
	return strings.Join([]string{
		c.spec.Dir, string(c.jobType), string(c.subType), c.lang,
	}, "/")
}

func goldenCases() []goldenCase {
	signup := func(t *testing.T) any { return fixtureSignup(t) }
	reply := func(t *testing.T) any { return fixtureReply(t) }
	attempt := func(t *testing.T) any { return fixtureSignupAttempt(t) }
	reset := func(t *testing.T) any { return fixturePasswordReset(t) }
	change := func(t *testing.T) any { return fixtureEmailChange(t) }
	changed := func(t *testing.T) any { return fixtureEmailChanged(t) }
	requested := func(t *testing.T) any { return fixtureEmailChangeRequested(t) }
	tfareset := func(t *testing.T) any { return fixtureTwofactorReset(t) }

	return []goldenCase{
		{tmpl.EmailSpec, asyncjob.Confirmation, asyncjob.Signup, "en", signup},
		{tmpl.EmailSpec, asyncjob.Notification, asyncjob.Reply, "en", reply},
		{tmpl.XMPPSpec, asyncjob.Confirmation, asyncjob.Signup, "en", signup},
		{tmpl.XMPPSpec, asyncjob.Notification, asyncjob.Reply, "en", reply},
		{tmpl.EmailSpec, asyncjob.Notification, asyncjob.SignupAttempt, "en", attempt},
		{tmpl.XMPPSpec, asyncjob.Notification, asyncjob.SignupAttempt, "en", attempt},
		{tmpl.EmailSpec, asyncjob.Confirmation, asyncjob.PasswordReset, "en", reset},
		{tmpl.XMPPSpec, asyncjob.Confirmation, asyncjob.PasswordReset, "en", reset},
		{tmpl.EmailSpec, asyncjob.Confirmation, asyncjob.EmailChange, "en", change},
		{tmpl.XMPPSpec, asyncjob.Confirmation, asyncjob.EmailChange, "en", change},
		{tmpl.EmailSpec, asyncjob.Notification, asyncjob.EmailChanged, "en", changed},
		{tmpl.XMPPSpec, asyncjob.Notification, asyncjob.EmailChanged, "en", changed},
		{tmpl.EmailSpec, asyncjob.Notification, asyncjob.EmailChangeRequested, "en", requested},
		{tmpl.XMPPSpec, asyncjob.Notification, asyncjob.EmailChangeRequested, "en", requested},
		{tmpl.EmailSpec, asyncjob.Notification, asyncjob.TwofactorReset, "en", tfareset},
		{tmpl.XMPPSpec, asyncjob.Notification, asyncjob.TwofactorReset, "en", tfareset},
	}
}

func goldenPath(c goldenCase, part string) string {
	return filepath.Join("testdata", "golden", c.spec.Dir,
		string(c.jobType)+"."+string(c.subType)+"."+c.lang+"."+part+".golden")
}

func assertGolden(t *testing.T, path string, got string) {
	t.Helper()

	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (run: go test . -update-golden)", path, err)
	}

	if got != string(want) {
		t.Errorf("%s does not match rendered output\n--- got ---\n%s\n--- want ---\n%s",
			path, got, string(want))
	}
}

func TestTemplatesMatchGolden(t *testing.T) {
	for _, c := range goldenCases() {
		t.Run(c.key(), func(t *testing.T) {
			cache := tmpl.NewCache(&embedTemplates, c.spec)

			item, err := cache.TemplatesFor(c.jobType, c.subType, c.lang)
			if err != nil {
				t.Fatalf("load templates: %v", err)
			}

			data := c.data(t)

			var sb strings.Builder
			if err := item.TextTmpl.Execute(&sb, data); err != nil {
				t.Fatalf("render text: %v", err)
			}
			assertGolden(t, goldenPath(c, "text"), sb.String())

			if c.spec.HTMLExt == "" {
				if item.HTMLTmpl != nil {
					t.Error("HTMLTmpl is non-nil for a text-only spec")
				}
				return
			}

			sb.Reset()
			if err := item.HTMLTmpl.Execute(&sb, data); err != nil {
				t.Fatalf("render html: %v", err)
			}
			assertGolden(t, goldenPath(c, "html"), sb.String())
		})
	}
}

func TestTemplatesFallBackToEnglish(t *testing.T) {
	for _, c := range goldenCases() {
		for _, lang := range gh.Locales {
			if lang == c.lang {
				continue
			}
			t.Run(c.key()+"/"+lang, func(t *testing.T) {
				cache := tmpl.NewCache(&embedTemplates, c.spec)

				item, err := cache.TemplatesFor(c.jobType, c.subType, lang)
				if err != nil {
					t.Fatalf("load templates for %s: %v", lang, err)
				}

				var sb strings.Builder
				if err := item.TextTmpl.Execute(&sb, c.data(t)); err != nil {
					t.Fatalf("render text: %v", err)
				}
				want, err := os.ReadFile(goldenPath(c, "text"))
				if err != nil {
					t.Fatal(err)
				}
				if sb.String() != string(want) {
					t.Errorf("%s rendered differently from the %s template", lang, c.lang)
				}
			})
		}
	}
}

func TestEveryEmbeddedTemplateHasAGoldenCase(t *testing.T) {
	covered := make(map[string]bool)
	for _, c := range goldenCases() {
		covered[c.key()] = true
	}

	specs := map[string]tmpl.Spec{
		tmpl.EmailSpec.Dir: tmpl.EmailSpec,
		tmpl.XMPPSpec.Dir:  tmpl.XMPPSpec,
	}

	err := fs.WalkDir(&embedTemplates, "templates",
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			rel := strings.TrimPrefix(path, "templates/")
			parts := strings.Split(rel, "/")
			if len(parts) != 3 {
				t.Errorf("unexpected template layout: %s", path)
				return nil
			}

			dir, jobType, file := parts[0], parts[1], parts[2]

			spec, ok := specs[dir]
			if !ok {
				t.Errorf("template %s lives under an unknown target dir %q", path, dir)
				return nil
			}

			ext := filepath.Ext(file)
			if ext != spec.TextExt && ext != spec.HTMLExt {
				t.Errorf("template %s has extension %q, which spec %q does not declare",
					path, ext, dir)
				return nil
			}

			name := strings.TrimSuffix(file, ".tmpl"+ext)
			subType, lang, found := strings.Cut(name, ".")
			if !found {
				t.Errorf("cannot parse subtype/lang out of %s", path)
				return nil
			}

			key := strings.Join([]string{dir, jobType, subType, lang}, "/")
			if !covered[key] {
				t.Errorf("template %s has no golden case (add %q to goldenCases)",
					path, key)
			}

			return nil
		})
	if err != nil {
		t.Fatalf("walk templates: %v", err)
	}
}
