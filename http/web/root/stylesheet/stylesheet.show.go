package stylesheet

import (
	"path"
	"strings"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/services/storage"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

var cssString = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\a `, "\r", `\d `, "\f", `\c `, "<", `\3c `)

func (r *Route) Show(c fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, "text/css; charset=utf-8")
	c.Set(fiber.HeaderCacheControl, "no-cache")

	settingTheme, err := settingRepo.GetByID[setting.Theme](c.Context(),
		gh.Repositories(r.Runtime).Setting,
		"theme",
	)
	if err != nil {
		return c.SendString("")
	}
	theme := settingTheme.JSONValue
	if theme.CustomBackground == "" || theme.ThemeStorageProviderID == "" {
		return c.SendString("")
	}

	dlurl, abs, err := storage.From(r.Runtime).GetFileDownloadURL(
		theme.ThemeStorageProviderID,
		path.Join(theme.ThemeStoragePath, theme.CustomBackground),
	)
	if err != nil {
		return c.SendString("")
	}
	if !abs {
		dlurl = strings.TrimPrefix(dlurl, "/")
	}

	return c.SendString(`:root {
  --desktop-bg: url("` + cssString.Replace(dlurl) + `") top left repeat;
}
`)
}
