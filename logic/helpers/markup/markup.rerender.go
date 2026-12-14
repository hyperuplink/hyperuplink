package markup

import (
	"context"
	"errors"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	repoSetting "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

const Version = 1

func RerenderStored(ctx context.Context, rt *runtime.Runtime) (changed int64, err error) {
	repos := gh.Repositories(rt)
	stored, err := repoSetting.GetByID[setting.Markup](ctx, repos.Setting, "markup")
	if err == nil && stored.JSONValue.Version >= Version {
		return 0, nil
	}
	if err != nil && !errors.Is(err, errs.ErrNoRows) {
		return 0, err
	}

	rt.Info("markup", "rendering the stored posts and signatures again, the board serves once this is done", "version", Version)
	started := time.Now()
	for _, rerender := range []func(context.Context, func(string) (string, error)) (int64, error){
		repos.Topic.Rerender,
		repos.Reply.Rerender,
		repos.User.RerenderSignatures,
	} {
		n, err := rerender(ctx, Convert)
		changed += n
		if err != nil {
			return changed, err
		}
	}
	rt.Info("markup", "the stored posts and signatures were rendered again", "changed", changed, "took", time.Since(started).Round(time.Millisecond).String())

	marker := &setting.Setting[setting.Markup]{ID: "markup", JSONValue: setting.Markup{Version: Version}}
	if stored == nil {
		return changed, repoSetting.CreateIfMissing(ctx, repos.Setting, marker)
	}
	stored.JSONValue.Version = Version
	return changed, repoSetting.Update(ctx, repos.Setting, stored)
}
