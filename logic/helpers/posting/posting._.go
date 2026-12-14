package posting

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	repoSetting "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

var bareLink = regexp.MustCompile(`(?i)\b(?:https?://|www\.)`)

func HasLinks(text string, html string) bool {
	lower := strings.ToLower(html)
	return strings.Contains(lower, "<a ") || strings.Contains(lower, "<img") || bareLink.MatchString(text)
}

type rules struct {
	exempt   bool
	isNew    bool
	settings setting.Auth
}

type Verdict struct {
	Hold  bool
	rules rules
}

func (v Verdict) Attachments(n int) error {
	if n > 0 && v.rules.isNew && !v.rules.settings.NewAccountLinks {
		return errs.ErrNewAccountLinks
	}
	return nil
}

func load(
	ctx context.Context,
	rt *runtime.Runtime,
	authorID uuid.UUID,
	moderates bool,
) (r rules, err error) {
	usr, err := gh.Repositories(rt).User.GetByUUID(ctx, authorID, common.QueryOptions{Limit: 1, WithBanned: true})
	if err != nil {
		return r, err
	}
	if usr.Role == user.AdminRole || moderates {
		r.exempt = true
		return r, nil
	}

	settingAuth, err := repoSetting.GetByID[setting.Auth](ctx, gh.Repositories(rt).Setting, "auth")
	if err != nil {
		return r, err
	}
	r.settings = settingAuth.JSONValue

	if r.settings.NewAccountDays > 0 {
		if r.isNew, err = gh.Repositories(rt).User.IsNewAccount(ctx, authorID, r.settings.NewAccountDays); err != nil {
			return r, err
		}
	}
	return r, nil
}

func PostsKey(authorID uuid.UUID) string {
	return "posts:" + authorID.String()
}

func Check(
	ctx context.Context,
	rt *runtime.Runtime,
	authorID uuid.UUID,
	perms *permission.Resolution,
	categoryID uuid.UUID,
	text string,
	html string,
	attachments int,
) (v Verdict, err error) {
	if v.rules, err = load(ctx, rt, authorID, perms.CanModerateID(categoryID)); err != nil || v.rules.exempt {
		return v, err
	}

	if v.rules.isNew {
		if !v.rules.settings.NewAccountLinks && HasLinks(text, html) {
			return v, errs.ErrNewAccountLinks
		}
		if err = v.Attachments(attachments); err != nil {
			return v, err
		}
		if v.rules.settings.NewAccountPostsPerHour > 0 {
			n, herr := gh.Throttle(rt).Hit(ctx, PostsKey(authorID), time.Hour)
			if herr != nil {
				return v, herr
			}
			if n > int64(v.rules.settings.NewAccountPostsPerHour) {
				return v, errs.ErrRateLimited
			}
		}
	}

	if v.rules.settings.FirstPostApproval {
		approved, aerr := gh.Repositories(rt).User.HasApprovedPost(ctx, authorID)
		if aerr != nil {
			return v, aerr
		}
		v.Hold = !approved
	}
	return v, nil
}

func CheckEdit(
	ctx context.Context,
	rt *runtime.Runtime,
	authorID uuid.UUID,
	perms *permission.Resolution,
	categoryID uuid.UUID,
	text string,
	html string,
	attachments int,
) error {
	r, err := load(ctx, rt, authorID, perms.CanModerateID(categoryID))
	if err != nil || r.exempt || !r.isNew {
		return err
	}
	if !r.settings.NewAccountLinks && HasLinks(text, html) {
		return errs.ErrNewAccountLinks
	}
	return Verdict{rules: r}.Attachments(attachments)
}

func CheckSignature(ctx context.Context, rt *runtime.Runtime, userID uuid.UUID, text string, html string) error {
	r, err := load(ctx, rt, userID, false)
	if err != nil || r.exempt || !r.isNew {
		return err
	}
	if !r.settings.NewAccountLinks && HasLinks(text, html) {
		return errs.ErrNewAccountLinks
	}
	return nil
}
