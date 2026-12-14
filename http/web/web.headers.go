package web

import (
	"net/url"
	"slices"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func (srv *Web) imageOrigins() (origins []string) {
	storages, err := srv.rt.Config().Storages()
	if err != nil {
		return nil
	}

	for _, storageCfg := range storages {
		if strings.ToLower(storageCfg.Type) != "s3" {
			continue
		}
		var raw string
		switch {
		case storageCfg.S3.PublicDownload:
			raw = storageCfg.S3.PublicURL
		case storageCfg.S3.PresignedDownload:
			raw = storageCfg.S3.Endpoint
		}
		u, perr := url.Parse(raw)
		if perr != nil || u.Scheme == "" || u.Host == "" {
			continue
		}
		origin := u.Scheme + "://" + u.Host
		if !slices.Contains(origins, origin) {
			origins = append(origins, origin)
		}
	}

	return origins
}

func contentSecurityPolicy(imageOrigins []string) string {
	img := append([]string{"'self'", "data:"}, imageOrigins...)

	return strings.Join([]string{
		"default-src 'none'",
		"script-src 'none'",
		"style-src 'self'",
		"img-src " + strings.Join(img, " "),
		"font-src 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
		"base-uri 'none'",
	}, "; ")
}

func (srv *Web) securityHeaders() fiber.Handler {
	csp := contentSecurityPolicy(srv.imageOrigins())
	noindex := routePrefixes(noindexRoutes)

	return func(c fiber.Ctx) error {
		if matchesPrefix(noindex, c.Path()) {
			c.Set("X-Robots-Tag", "noindex")
		}
		c.Set(fiber.HeaderContentSecurityPolicy, csp)
		c.Set(fiber.HeaderReferrerPolicy, "same-origin")
		c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
		c.Set(fiber.HeaderXFrameOptions, "DENY")
		c.Set("Cross-Origin-Opener-Policy", "same-origin")
		c.Set(fiber.HeaderCrossOriginResourcePolicy, "same-origin")
		c.Set(fiber.HeaderPermissionsPolicy, "camera=(), microphone=(), geolocation=()")
		return c.Next()
	}
}
