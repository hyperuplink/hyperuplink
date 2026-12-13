package activity

import (
	"context"

	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	repoSetting "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

const CleanupRevisionsID string = "revision_cleanup"

const CleanupRevisionsSpec string = "30 0 * * *"

func CleanupRevisions(ctx context.Context, rt *runtime.Runtime) (err error) {
	settingSystem, err := repoSetting.GetByID[setting.System](ctx, gh.Repositories(rt).Setting, "system")
	if err != nil {
		return err
	}

	days := settingSystem.JSONValue.RevisionRetentionDays
	if days <= 0 {
		return nil
	}

	deleted, err := gh.Repositories(rt).Revision.DeleteOlderThanDays(ctx, days)
	if err != nil {
		return err
	}

	rt.Info("cleanup", "post_revisions", "days", days, "deleted", deleted)

	return nil
}
