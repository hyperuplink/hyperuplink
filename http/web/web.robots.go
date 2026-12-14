package web

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"xn--gckvb8fzb.com/glides/http/route"
)

var privateRoutes = []string{
	"Account",
	"Admin",
	"Moderation",
	"New",
	"Post",
	"Report",
	"Search",
	"Session",
}

func privatePaths() []string {
	paths := make([]string, 0, len(privateRoutes))
	for _, id := range privateRoutes {
		paths = append(paths, "/"+route.For(id).AsURL())
	}
	return paths
}

func isPrivatePath(paths []string, path string) bool {
	for _, p := range paths {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func robotsText(paths []string) string {
	var sb strings.Builder
	sb.WriteString("User-agent: *\n")
	for _, p := range paths {
		sb.WriteString("Disallow: " + p + "\n")
	}
	return sb.String()
}

func (srv *Web) robots() fiber.Handler {
	body := robotsText(privatePaths())
	return func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
		return c.SendString(body)
	}
}
