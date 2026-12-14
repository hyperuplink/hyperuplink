package session

import (
	"slices"
	"strings"

	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/facebook"
	"github.com/markbates/goth/providers/github"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/reddit"
	"github.com/markbates/goth/providers/slack"

	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
)

func authProviderCallbackURL(baseURL, name string) string {
	return strings.TrimRight(baseURL, "/") + "/session/" + name + "/callback"
}

func buildAuthProvider(ap gh.AuthProvider, baseURL string) goth.Provider {
	name := strings.ToLower(ap.Type)
	callbackURL := authProviderCallbackURL(baseURL, name)

	switch name {
	case "github":
		scopes := ap.Scopes
		if !slices.Contains(scopes, logicsession.GitHubEmailScope) {
			scopes = append(slices.Clone(scopes), logicsession.GitHubEmailScope)
		}
		return github.New(ap.Key, ap.Secret, callbackURL, scopes...)
	case "google":
		return google.New(ap.Key, ap.Secret, callbackURL, ap.Scopes...)
	case "facebook":
		return facebook.New(ap.Key, ap.Secret, callbackURL, ap.Scopes...)
	case "slack":
		return slack.New(ap.Key, ap.Secret, callbackURL, ap.Scopes...)
	case "reddit":
		p := reddit.New(ap.Key, ap.Secret, callbackURL, "temporary", "", "", ap.Scopes...)
		return &p
	default:
		return nil
	}
}

func RegisterAuthProviders(rt *runtime.Runtime, baseURL string) error {
	var authProviders gh.AuthProviders
	err := rt.Config().Unmarshal("AuthProvider", &authProviders)
	if err != nil {
		return err
	}

	var built []goth.Provider
	for _, ap := range authProviders {
		if ap.Key == "" || ap.Secret == "" {
			continue
		}

		provider := buildAuthProvider(ap, baseURL)
		if provider == nil {
			rt.Warn("auth_provider", "unsupported provider type", "type", ap.Type)
			continue
		}
		if !logicsession.OAuthProviderVerifies(ap.Type) {
			rt.Warn("auth_provider", "the provider gives no verified address, and every sign-in through it is rejected", "type", ap.Type)
		}

		built = append(built, provider)
	}

	goth.UseProviders(built...)

	return nil
}
