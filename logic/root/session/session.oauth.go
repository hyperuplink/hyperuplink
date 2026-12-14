package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	repoSetting "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

type OAuthIdentity struct {
	Provider string
	Email    string
	NickName string
	Name     string
	Verified bool
}

func OAuthProviderVerifies(provider string) bool {
	switch strings.ToLower(provider) {
	case "github", "google":
		return true
	}
	return false
}

const (
	GitHubEmailScope = "user:email"
	gitHubEmailsURL  = "https://api.github.com/user/emails?per_page=100"
	gitHubTimeout    = 10 * time.Second
)

func OAuthEmailVerified(ctx context.Context, provider string, email string, token string, raw map[string]any) (bool, error) {
	switch strings.ToLower(provider) {
	case "github":
		return gitHubEmailVerified(ctx, gitHubEmailsURL, token, email)
	case "google":
		return rawDataFlag(raw, "email_verified") || rawDataFlag(raw, "verified_email"), nil
	}
	return false, nil
}

func gitHubEmailVerified(ctx context.Context, endpoint string, token string, email string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, gitHubTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("github emails: %s", res.Status)
	}

	var addresses []struct {
		Email    string `json:"email"`
		Verified bool   `json:"verified"`
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&addresses); err != nil {
		return false, err
	}
	for _, address := range addresses {
		if address.Verified && strings.EqualFold(address.Email, email) {
			return true, nil
		}
	}
	return false, nil
}

func rawDataFlag(raw map[string]any, key string) bool {
	switch v := raw[key].(type) {
	case bool:
		return v
	case string:
		return v == "true"
	}
	return false
}

func OAuthSignIn(ctx context.Context, rt *runtime.Runtime, id OAuthIdentity, language string) (*user.User, error) {
	if id.Email == "" {
		return nil, errs.ErrOAuthNoEmail
	}
	if !id.Verified {
		return nil, errs.ErrOAuthEmailUnverified
	}

	repo := gh.Repositories(rt).User
	usr, err := repo.GetByEmail(ctx, id.Email, common.QueryOptions{WithBanned: true, Limit: 1})
	switch {
	case err == nil:
		if usr.BannedAt.Valid {
			return nil, errs.ErrAccountBanned
		}
		if !usr.IsConfirmed() || !usr.EmailConfirmedAt.Valid {
			return nil, errs.ErrAccountUnconfirmed
		}
		return usr, nil
	case !errors.Is(err, errs.ErrNoRows):
		return nil, err
	}

	settingAuth, err := repoSetting.GetByID[setting.Auth](ctx, gh.Repositories(rt).Setting, "auth")
	if err != nil {
		return nil, err
	}
	if settingAuth.JSONValue.AddressType == setting.JID {
		return nil, errs.ErrOAuthAddressNotAllowed
	}

	return createOAuthUser(ctx, rt, id, language)
}

func createOAuthUser(ctx context.Context, rt *runtime.Runtime, id OAuthIdentity, language string) (*user.User, error) {
	repo := gh.Repositories(rt).User

	usr := new(user.User)
	usr.Username = uniqueOAuthUsername(ctx, rt, id)
	usr.Role = user.UserRole
	usr.Email = id.Email
	usr.Language = gh.Locale(rt, language)
	now := time.Now().UTC()
	usr.SetConfirmedAt(now)
	usr.SetEmailConfirmedAt(now)
	if err := usr.SetRandomPassword(); err != nil {
		return nil, err
	}

	created, err := repo.Create(ctx, usr)
	if err != nil {
		return nil, err
	}

	return repo.GetByUUID(ctx, created, common.QueryOptions{Limit: 1})
}

func uniqueOAuthUsername(ctx context.Context, rt *runtime.Runtime, id OAuthIdentity) string {
	base := sanitizeOAuthUsername(id.NickName)
	if base == "" {
		base = sanitizeOAuthUsername(id.Name)
	}
	if base == "" {
		if at := strings.IndexByte(id.Email, '@'); at > 0 {
			base = sanitizeOAuthUsername(id.Email[:at])
		}
	}
	base = strings.TrimLeft(base, "-_.")
	boardName := BoardName(ctx, rt)
	if len(base) < 2 || ReservedUsername(base, boardName) {
		base = "user"
	}

	candidate := base
	for i := 1; i <= 9999; i++ {
		inUse, err := gh.Repositories(rt).User.UsernameInUse(ctx, candidate)
		if err == nil && !inUse && !ReservedUsername(candidate, boardName) {
			return candidate
		}

		suffix := strconv.Itoa(i)
		trimmed := base
		if len(trimmed)+len(suffix) > 32 {
			trimmed = trimmed[:32-len(suffix)]
		}
		candidate = trimmed + suffix
	}

	return candidate
}

func sanitizeOAuthUsername(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '-', r == '_', r == '.':
			b.WriteRune(r)
		}
	}

	out := b.String()
	if len(out) > 32 {
		out = out[:32]
	}

	return out
}
