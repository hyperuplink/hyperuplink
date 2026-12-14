package web

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
)

var disallowedRoutes = []string{
	"New",
	"Post",
	"Report",
	"Search",
}

var noindexRoutes = []string{
	"Account",
	"Admin",
	"Attachment",
	"Moderation",
	"New",
	"Post",
	"Report",
	"Search",
	"Session",
	"User",
}

func routePrefix(id string) string {
	prefix := "/" + route.For(id).AsURL()
	if i := strings.Index(prefix, ":"); i >= 0 {
		prefix = prefix[:i]
	}
	return strings.ToLower(prefix)
}

func routePrefixes(ids []string) []string {
	prefixes := make([]string, 0, len(ids))
	for _, id := range ids {
		prefixes = append(prefixes, routePrefix(id))
	}
	return prefixes
}

func matchesPrefix(prefixes []string, path string) bool {
	path = strings.ToLower(path)
	for _, p := range prefixes {
		if strings.HasSuffix(p, "/") || strings.HasSuffix(p, "~") {
			if strings.HasPrefix(path, p) {
				return true
			}
			continue
		}
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func robotsText(prefixes []string) string {
	var sb strings.Builder
	sb.WriteString("User-agent: *\n")
	for _, p := range prefixes {
		sb.WriteString("Disallow: " + p + "\n")
	}
	return sb.String()
}

func (srv *Web) robots() fiber.Handler {
	body := robotsText(routePrefixes(disallowedRoutes))
	return func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
		return c.SendString(body)
	}
}
