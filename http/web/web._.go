package web

import (
	"context"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/Masterminds/sprig/v3"
	"github.com/fsnotify/fsnotify"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	goth_fiber "github.com/shareed2k/goth_fiber/v2"

	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/fiber/v3/middleware/static"

	html "github.com/gofiber/template/html/v3"
	slogfiber "github.com/samber/slog-fiber"
	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/http/validation"
	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/helpers/deadline"
	"xn--gckvb8fzb.com/hyperuplink/http/helpers/redisstorage"
	"xn--gckvb8fzb.com/hyperuplink/http/web/root"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

type Web struct {
	rt        *runtime.Runtime
	cfg       gh.ServerConfig
	app       *fiber.App
	r         route.IRouteController
	engine    *html.Engine
	validator *validator.Validate
	watcher   *fsnotify.Watcher
	hash      string
}

func New(
	rt *runtime.Runtime,
	cfg gh.ServerConfig,
) (srv *Web, err error) {
	srv = new(Web)
	srv.rt = rt
	srv.cfg = cfg

	if srv.engine, err = srv.getViewsEngine(); err != nil {
		return nil, err
	}

	srv.validator = validation.New()

	srv.app = fiber.New(fiber.Config{
		StrictRouting:      false,
		CaseSensitive:      false,
		BodyLimit:          cfg.BodyLimit,
		Concurrency:        cfg.Concurrency,
		ProxyHeader:        cfg.ProxyHeader,
		EnableIPValidation: cfg.EnableIPValidation,
		TrustProxy:         cfg.TrustProxy,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Loopback: cfg.TrustLoopback,
			Proxies:  cfg.TrustProxies,
		},
		ReduceMemoryUsage: cfg.ReduceMemoryUsage,
		ServerHeader:      cfg.ServerHeader,
		AppName:           "hyperuplink",
		Views:             srv.engine,
		StructValidator:   validation.NewStructValidator(srv.validator),
	})

	return srv, nil
}

func (srv *Web) App() *fiber.App {
	return srv.app
}

func (srv *Web) loadMiddlewares() error {
	srv.app.Use(slogfiber.NewWithConfig(srv.rt.Logger(), slogfiber.Config{
		DefaultLevel:       srv.rt.GetLogLevel(),
		WithRequestID:      true,
		WithRequestBody:    false,
		WithRequestHeader:  true,
		WithResponseBody:   false,
		WithResponseHeader: true,
		WithSpanID:         true,
		WithTraceID:        srv.rt.IsDevelopmentMode(),
		Filters:            []slogfiber.Filter{slogfiber.IgnorePathPrefix("/static/")},
	}))
	srv.app.Use(recover.New())
	srv.app.Use(requestid.New())
	srv.app.Use(deadline.New(time.Duration(srv.cfg.RequestTimeout) * time.Second))
	srv.app.Use(cors.New())

	srv.app.Get(fmt.Sprintf("/_internal/health%s", healthcheck.LivenessEndpoint),
		healthcheck.New())
	srv.app.Get(fmt.Sprintf("/_internal/health%s", healthcheck.ReadinessEndpoint),
		healthcheck.New())
	srv.app.Get(fmt.Sprintf("/_internal/health%s", healthcheck.StartupEndpoint),
		healthcheck.New())

	// ---------------------------------------------------------------------------

	storage, err := redisstorage.New(srv.rt.Config())
	if err != nil {
		return err
	}

	// In development mode cookies are served over plain HTTP, so the "Secure"
	// (HTTPS-only) flag must be disabled or the session/CSRF cookies would never
	// be sent back by the browser (or curl)
	secureCookies := srv.rt.IsDevelopmentMode() == false

	sessConfig := session.Config{
		Storage:         storage,
		CookieSecure:    secureCookies,  // HTTPS only (disabled in development)
		CookieHTTPOnly:  true,           // Prevent XSS
		CookieSameSite:  "Lax",          // CSRF protection
		IdleTimeout:     6 * time.Hour,  // Session timeout
		AbsoluteTimeout: 24 * time.Hour, // Maximum session life
		Extractor:       extractors.FromCookie("__hyperuplink_session"),
	}

	sess, sessStore := session.NewWithStore(sessConfig)

	srv.app.Use(sess)

	goth_fiber.SessionManager = goth_fiber.NewSessionManager(sessStore)

	srv.app.Use(csrf.New(csrf.Config{
		CookieName:            "__hyperuplink_csrf",
		CookieSecure:          secureCookies, // HTTPS only (disabled in development)
		CookieHTTPOnly:        true,          // Needs to be 'false' to allow JS to access tokens
		CookieSameSite:        "Lax",
		CookieSessionOnly:     true,
		Extractor:             extractors.FromForm("_csrf"),
		Session:               sessStore,
		DisableValueRedaction: true,
	}))

	return nil
}

func (srv *Web) getViewsEngine() (*html.Engine, error) {
	var engine *html.Engine

	if srv.rt.IsDevelopmentMode() {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		engine = html.New(cwd, ".html")

		srv.rt.Debug("cwd", cwd)
		srv.watcher, err = srv.getWatcher(cwd+"/views", func(f string) {
			srv.rt.Debug("change", f)
			err := srv.app.ReloadViews()
			if err != nil {
				srv.rt.Error("error", err)
			}
		})
	} else {
		engine = html.NewFileSystem(http.FS(srv.rt.GetEmbed("views")), ".html")
	}
	// https://masterminds.github.io/sprig/
	engine.AddFuncMap(sprig.FuncMap())
	engine.AddFunc("safeHTML",
		func(s string) template.HTML {
			return template.HTML(s)
		})
	engine.AddFunc("safeURL",
		func(s string) template.URL {
			return template.URL(s)
		})

	return engine, nil
}

func (srv *Web) getWatcher(path string, callback func(f string)) (*fsnotify.Watcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	go func() {
		for {
			select {
			case ev, ok := <-watcher.Events:
				if !ok {
					return
				}
				if ev.Has(fsnotify.Write) {
					callback(ev.Name)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				srv.rt.Error("error", err)
			}
		}
	}()

	if err = watcher.Add(path); err != nil {
		watcher.Close()
		return nil, err
	}

	return watcher, nil
}

func (srv *Web) loadRoutes() (err error) {
	var stic fiber.Handler

	if srv.rt.IsDevelopmentMode() {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		stic = static.New(cwd+"/static", static.Config{
			Browse:        false,
			CacheDuration: -1,
		})
	} else {
		var sub fs.FS
		if sub, err = fs.Sub(srv.rt.GetEmbed("static"), "static"); err != nil {
			return err
		}
		stic = static.New("", static.Config{
			FS:            sub,
			Browse:        false,
			CacheDuration: 10 * time.Second, // TODO: Make configurable
		})
	}
	srv.app.Get("/static*", stic)

	if err = srv.loadStorageRoutes(); err != nil {
		return err
	}

	if srv.r, err = root.New(srv.rt, srv.app); err != nil {
		return err
	}

	return nil
}

func (srv *Web) loadStorageRoutes() (err error) {
	storages, err := srv.rt.Config().Storages()
	if err != nil {
		return err
	}
	for _, storageCfg := range storages {
		if strings.ToLower(storageCfg.Type) != "local" {
			continue
		}
		if storageCfg.Local.Path == "" || storageCfg.Local.PublicURI == "" {
			continue
		}
		if route.CollidesWithRoute(storageCfg.Local.PublicURI) {
			return fmt.Errorf(
				"local storage %q PublicURI %q collides with a route",
				storageCfg.ID,
				storageCfg.Local.PublicURI,
			)
		}
		providerID := storageCfg.ID
		root := os.DirFS(storageCfg.Local.Path)
		srv.app.Get(strings.TrimRight(storageCfg.Local.PublicURI, "/")+"/*", func(c fiber.Ctx) error {
			file, ok := srv.publicMediaPath(c.Context(), providerID, c.Params("*"))
			if !ok {
				return c.SendStatus(fiber.StatusNotFound)
			}
			if err := c.SendFile(file, fiber.SendFile{
				FS:            root,
				CacheDuration: 10 * time.Second,
			}); err != nil {
				return c.SendStatus(fiber.StatusNotFound)
			}
			return nil
		})
	}

	return nil
}

func (srv *Web) publicMediaPath(ctx context.Context, providerID string, raw string) (string, bool) {
	rel, err := url.PathUnescape(raw)
	if err != nil {
		return "", false
	}
	file := strings.TrimPrefix(path.Clean("/"+rel), "/")
	if file == "" || !fs.ValidPath(file) {
		return "", false
	}

	repo := gh.Repositories(srv.rt).Setting
	profiles, err := settingRepo.GetByID[setting.Profiles](ctx, repo, "profiles")
	if err != nil {
		return "", false
	}
	theme, err := settingRepo.GetByID[setting.Theme](ctx, repo, "theme")
	if err != nil {
		return "", false
	}
	attachments, err := settingRepo.GetByID[setting.Attachments](ctx, repo, "attachments")
	if err != nil {
		return "", false
	}

	if attachments.JSONValue.StorageProviderID == providerID &&
		underPrefix(file, attachments.JSONValue.StoragePath) {
		return "", false
	}

	if profiles.JSONValue.PictureStorageProviderID == providerID &&
		underPrefix(file, profiles.JSONValue.PictureStoragePath) {
		return file, true
	}
	if theme.JSONValue.ThemeStorageProviderID == providerID &&
		underPrefix(file, theme.JSONValue.ThemeStoragePath) {
		return file, true
	}

	return "", false
}

func underPrefix(file string, prefix string) bool {
	prefix = strings.Trim(path.Clean("/"+prefix), "/")
	if prefix == "" {
		return false
	}

	return strings.HasPrefix(file, prefix+"/")
}

func (srv *Web) Startup() (err error) {
	srv.rt.Debug("status", "exec")

	if err = srv.loadMiddlewares(); err != nil {
		srv.rt.Error("status", "error", "error", err)
		return err
	}

	if err = srv.loadRoutes(); err != nil {
		srv.rt.Error("status", "error", "error", err)
		return err
	}

	srv.rt.Info("status", "ok")

	return nil
}

func (srv *Web) Run() error {
	listenAddr := fmt.Sprintf(
		"%s:%d",
		srv.cfg.BindIP,
		srv.cfg.Port,
	)
	if err := srv.app.Listen(listenAddr, fiber.ListenConfig{
		DisableStartupMessage: true,
	}); err != nil &&
		err != http.ErrServerClosed {
		return err
	}

	return nil
}

func (srv *Web) Shutdown() (err error) {
	srv.rt.Debug("status", "exec")

	if err = srv.app.ShutdownWithTimeout(time.Second * 5); err != nil {
		srv.rt.Error("status", "error", "error", err)
		return err
	}

	srv.rt.Info("status", "ok")

	return nil
}
