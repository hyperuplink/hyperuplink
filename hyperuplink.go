package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	servicescron "xn--gckvb8fzb.com/glides/services/cron"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/database/postgres"
	glidesdispatch "xn--gckvb8fzb.com/glides/services/dispatch"
	"xn--gckvb8fzb.com/glides/services/intnat"
	"xn--gckvb8fzb.com/glides/services/markdown"
	"xn--gckvb8fzb.com/glides/services/storage"

	"xn--gckvb8fzb.com/glides/cron"
	glideshttp "xn--gckvb8fzb.com/glides/http"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/glides/worker"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/http/api"
	"xn--gckvb8fzb.com/hyperuplink/http/routes"
	"xn--gckvb8fzb.com/hyperuplink/http/web"
	logicactivity "xn--gckvb8fzb.com/hyperuplink/logic/helpers/activity"
	logicattachments "xn--gckvb8fzb.com/hyperuplink/logic/helpers/attachments"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/links"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/markup"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	logicusers "xn--gckvb8fzb.com/hyperuplink/logic/root/admin/users"
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	"xn--gckvb8fzb.com/hyperuplink/services/activity"
	"xn--gckvb8fzb.com/hyperuplink/services/dispatch"
	"xn--gckvb8fzb.com/hyperuplink/services/magick"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories"
	"xn--gckvb8fzb.com/hyperuplink/services/throttle"
	"xn--gckvb8fzb.com/hyperuplink/worker/targets"
)

var (
	Version string
	Commit  string
	Date    string
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

//go:embed static/*
var embedStaticFiles embed.FS

//go:embed views/*
var embedViews embed.FS

//go:embed locales/*
var embedLocales embed.FS

//go:embed templates/*
var embedTemplates embed.FS

//go:embed docs/*
var embedDocs embed.FS

var (
	flagCfgstr     string
	flagVersion    bool
	flagReset      string
	flagCreateUser string
	flagPromote    string
)

func init() {
	flag.StringVar(&flagCfgstr, "c", "file:///etc/hyperuplink.toml", "configuration string")
	flag.BoolVar(&flagVersion, "v", false, "Print version information and exit")
	flag.StringVar(&flagReset, "reset", "", "Clear the whole database and exit (requires the current time as HH:MM (24h) confirmation, e.g. --reset 10:42)")
	flag.StringVar(&flagCreateUser, "create-user", "", `Create an activated user from a JSON object of signup fields and exit, read from standard input with "-" or from a file of mode 0600, e.g. echo '{"username":"sysop","email":"sysop@example.com","password":"mypassword","role":"admin"}' | hyperuplink --create-user -`)
	flag.StringVar(&flagPromote, "promote", "", "Promote the user with the given username to administrator and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Use: %s [-opts]\n\n", os.Args[0])
		flag.PrintDefaults()
	}
}

func main() {
	var rt *runtime.Runtime
	var websrv *glideshttp.HTTP
	var apisrv *glideshttp.HTTP
	var wrk *worker.Worker
	var crn *cron.Cron
	var err error

	flag.Parse()

	if flagVersion {
		fmt.Printf("Hyper Uplink %s\nCommit: %s\nBuild date: %s\n",
			Version,
			Commit,
			Date,
		)
		os.Exit(0)
	}

	if rt, err = newRuntime(flagCfgstr); err != nil {
		fmt.Printf("%s\n", err)
		os.Exit(1)
	}

	if flagReset != "" {
		if err = runtime.ValidateResetTime(flagReset, time.Now()); err != nil {
			fmt.Printf("%s\n", err)
			os.Exit(1)
		}
		if err = database.From(rt).Reset(); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}

	if flagCreateUser != "" {
		jsonStr, rerr := readCreateUserInput(flagCreateUser, os.Stdin)
		if rerr != nil {
			fmt.Printf("%s\n", rerr)
			os.Exit(1)
		}
		if err = createUser(rt, jsonStr); err != nil {
			fmt.Printf("%s\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	if flagPromote != "" {
		if err = promoteUser(rt, flagPromote); err != nil {
			fmt.Printf("%s\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	err = prepare(rt)
	rt.NilOrDie(err)

	if rt.IsDevelopmentMode() {
		rt.Warn("config", "running in development mode, which sends cookies without Secure and reads views and static files from the working directory")
	}

	if len(rt.Config().Strings("Users.PromoteAdmin")) > 0 {
		rt.Warn("config", "Users.PromoteAdmin is no longer read, promote an account with -promote")
	}

	err = rt.Startup()
	rt.NilOrDie(err)

	if usernames, uerr := gh.Repositories(rt).User.ConfirmedWithoutAddress(context.Background()); uerr != nil {
		rt.Error("users", "the accounts without an address could not be listed", "error", uerr)
	} else if len(usernames) > 0 {
		rt.Warn("users", "these confirmed accounts have no address, because another account held it in a different case when the confirmation migration ran", "usernames", strings.Join(usernames, ", "))
	}

	if renames, rerr := gh.Repositories(rt).User.RenamedByMigration(context.Background()); rerr != nil {
		rt.Error("users", "the renamed accounts could not be listed", "error", rerr)
	} else if len(renames) > 0 {
		rt.Warn("users", "the username migration renamed these accounts, because their names had characters a username can't have or differed from another one only in case", "renames", strings.Join(renames, ", "))
	}

	userscfg, err := gh.UsersConfigFrom(rt.Config())
	rt.NilOrDie(err)
	rt.NilOrDie(logicotp.CheckKey(userscfg.OTPKey))
	sealed, unreadable, oerr := logicotp.SealStored(context.Background(), rt)
	if errors.Is(oerr, logicotp.ErrKeyWrong) {
		rt.NilOrDie(oerr)
	} else if oerr != nil {
		rt.Error("users", "the two-factor secrets could not be checked", "error", oerr)
	}
	if sealed > 0 {
		rt.Info("users", "the two-factor secrets were encrypted with Users.OTPKey", "count", sealed)
	}
	if len(unreadable) > 0 {
		rt.Error("users", "Users.OTPKey can't decrypt the two-factor secrets of these accounts, they can sign in with a recovery code, or an administrator switches their two-factor authentication off", "usernames", strings.Join(unreadable, ", "))
	}

	if _, merr := markup.RerenderStored(context.Background(), rt); merr != nil {
		rt.Error("markup", "the stored posts could not be rendered again", "error", merr)
	}

	if hook, herr := gh.Repositories(rt).Setting.DropAttachmentsHook(context.Background()); herr != nil {
		rt.Error("settings", "the stored upload hook could not be removed", "error", herr)
	} else if hook != "" {
		rt.Warn("settings", "the on_upload_hook setting is no longer read and was removed, set [Attachments] OnUploadHook in the configuration file to keep running it", "hook", hook)
	}

	routes.Use()

	webcfg, err := gh.WebConfigFrom(rt.Config())
	rt.NilOrDie(err)
	rt.NilOrDie(links.CheckKey(webcfg.LinkKey))
	apicfg, err := gh.APIConfigFrom(rt.Config())
	rt.NilOrDie(err)

	wrk, err = worker.New(rt, targets.Register)
	rt.NilOrDie(err)
	processes := []runtime.IProcess{wrk}

	if webcfg.Enable {
		webiface, err := web.New(rt, webcfg)
		rt.NilOrDie(err)
		websrv, err = glideshttp.New(rt, webiface)
		rt.NilOrDie(err)
		processes = append(processes, websrv)
	}

	if apicfg.Enable {
		apiiface, err := api.New(rt, apicfg)
		rt.NilOrDie(err)
		apisrv, err = glideshttp.New(rt, apiiface)
		rt.NilOrDie(err)
		processes = append(processes, apisrv)
	}

	crn, err = cron.New(rt)
	rt.NilOrDie(err)
	err = registerCronFunctions(rt)
	rt.NilOrDie(err)
	processes = append(processes, crn)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err = rt.Serve(ctx, processes...); err != nil {
		rt.Exit(1)
	}

	rt.Exit(0)
}

func newRuntime(cfgstr string) (rt *runtime.Runtime, err error) {
	if rt, err = runtime.New(runtime.Opts{
		Cfgstr:  cfgstr,
		Version: Version,
		Commit:  Commit,
		Date:    Date,
	}); err != nil {
		return nil, err
	}

	if _, err = postgres.Register(rt, postgres.Options{Migrations: &embedMigrations}); err != nil {
		return nil, err
	}
	if _, err = storage.Register(rt); err != nil {
		return nil, err
	}
	if _, err = intnat.Register(rt); err != nil {
		return nil, err
	}
	if _, err = markdown.Register(rt); err != nil {
		return nil, err
	}
	if _, err = glidesdispatch.Register(rt); err != nil {
		return nil, err
	}
	if _, err = servicescron.Register(rt); err != nil {
		return nil, err
	}

	return rt, nil
}

func prepare(rt *runtime.Runtime) (err error) {
	rt.AddEmbed("static", &embedStaticFiles)
	rt.AddEmbed("views", &embedViews)
	rt.AddEmbed("locales", &embedLocales)
	rt.AddEmbed("templates", &embedTemplates)
	rt.AddEmbed("docs", &embedDocs)

	intnat.From(rt).SetLocales(rt.GetEmbed("locales"), gh.DefaultLocale, gh.Locales...)

	var srv any
	rt.Debug("new", "repositories")
	if srv, err = repositories.New(database.From(rt), rt.Config()); err != nil {
		return err
	}
	rt.AddService("repositories", srv)

	rt.Debug("new", "activity")
	if srv, err = activity.New(rt.Logger(), gh.Repositories(rt).Activity); err != nil {
		return err
	}
	rt.AddService("activity", srv)

	rt.Debug("new", "magick")
	if srv, err = magick.New(); err != nil {
		return err
	}
	rt.AddService("magick", srv)

	rt.Debug("new", "throttle")
	if srv, err = throttle.New(rt.Config()); err != nil {
		return err
	}
	rt.AddService("throttle", srv)

	rt.Debug("new", "dispatch")
	if srv, err = dispatch.New(
		glidesdispatch.From(rt), gh.Repositories(rt).Setting,
	); err != nil {
		return err
	}
	rt.AddService("dispatch", srv)

	rt.OnStartup(
		gh.Repositories(rt).Startup,
		gh.Activity(rt).Startup,
		gh.Magick(rt).Startup,
		gh.Throttle(rt).Startup,
	)
	rt.OnShutdown(
		gh.Throttle(rt).Shutdown,
		gh.Magick(rt).Shutdown,
		gh.Activity(rt).Shutdown,
		gh.Repositories(rt).Shutdown,
	)

	return nil
}

func registerCronFunctions(rt *runtime.Runtime) (err error) {
	if err = servicescron.From(rt).Register(
		logicactivity.CleanupAdminLogID,
		logicactivity.CleanupAdminLogSpec,
		func(ctx context.Context) error { return logicactivity.CleanupAdminLog(ctx, rt) },
	); err != nil {
		return err
	}

	if err = servicescron.From(rt).Register(
		logicusers.LiftExpiredBansID,
		logicusers.LiftExpiredBansSpec,
		func(ctx context.Context) error { return logicusers.LiftExpiredBans(ctx, rt) },
	); err != nil {
		return err
	}

	if err = servicescron.From(rt).Register(
		logicactivity.CleanupRevisionsID,
		logicactivity.CleanupRevisionsSpec,
		func(ctx context.Context) error { return logicactivity.CleanupRevisions(ctx, rt) },
	); err != nil {
		return err
	}

	if err = servicescron.From(rt).Register(
		logicsession.CleanupPendingSignupsID,
		logicsession.CleanupPendingSignupsSpec,
		func(ctx context.Context) error { return logicsession.CleanupPendingSignups(ctx, rt) },
	); err != nil {
		return err
	}

	return servicescron.From(rt).Register(
		logicattachments.CleanupOrphansID,
		logicattachments.CleanupOrphansSpec,
		func(ctx context.Context) error { return logicattachments.CleanupOrphans(ctx, rt) },
	)
}

type createUserInput struct {
	logicsession.SignUpInput
	Role user.Role `json:"role"`
}

func readCreateUserInput(arg string, stdin io.Reader) (string, error) {
	if strings.HasPrefix(strings.TrimSpace(arg), "{") {
		return "", errors.New("-create-user no longer takes the JSON as an argument, pass it on standard input with -create-user - or in a file of mode 0600")
	}

	if arg == "-" {
		b, err := io.ReadAll(io.LimitReader(stdin, 64*1024))
		return string(b), err
	}

	info, err := os.Stat(arg)
	if err != nil {
		return "", err
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("%s is readable by other users, run chmod 600 on it", arg)
	}

	b, err := os.ReadFile(arg)
	return string(b), err
}

func startRepositories(rt *runtime.Runtime) (stop func(), err error) {
	if err = prepare(rt); err != nil {
		return nil, err
	}

	if err = intnat.From(rt).Startup(); err != nil {
		return nil, err
	}

	if err = database.From(rt).Startup(); err != nil {
		return nil, err
	}

	if err = gh.Repositories(rt).Startup(); err != nil {
		database.From(rt).Shutdown()
		return nil, err
	}

	return func() { database.From(rt).Shutdown() }, nil
}

func promoteUser(rt *runtime.Runtime, username string) error {
	stop, err := startRepositories(rt)
	if err != nil {
		return err
	}
	defer stop()

	usr, err := gh.Repositories(rt).User.GetByUsername(context.Background(),
		username,
		common.QueryOptions{Limit: 1},
	)
	if err != nil {
		return err
	}

	if !usr.IsConfirmed() {
		usr.ConfirmEmail(time.Now().UTC())
		if err = gh.Repositories(rt).User.SetEmailConfirmation(context.Background(), usr); err != nil {
			return err
		}
	}

	if err = gh.Repositories(rt).User.SetRole(context.Background(), usr.ID, user.AdminRole); err != nil {
		return err
	}

	rt.Info("promote", "ok",
		"id", usr.ID.String(),
		"username", usr.Username,
	)
	return nil
}

func createUser(rt *runtime.Runtime, jsonStr string) error {
	stop, err := startRepositories(rt)
	if err != nil {
		return err
	}
	defer stop()

	in := new(createUserInput)
	if err := json.Unmarshal([]byte(jsonStr), in); err != nil {
		return err
	}

	usr, err := logicsession.SignUp(context.Background(), rt, &in.SignUpInput, logicsession.SignUpOptions{
		Activate: true,
		Role:     in.Role,
	})
	if err != nil {
		return err
	}

	rt.Info("create-user", "ok",
		"id", usr.ID.String(),
		"username", usr.Username,
		"role", string(usr.Role),
	)
	return nil
}
