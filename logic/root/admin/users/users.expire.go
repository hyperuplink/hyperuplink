package users

import (
	"context"
	"strings"

	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
)

const LiftExpiredBansID string = "ban_expiry"

const LiftExpiredBansSpec string = "*/5 * * * *"

func LiftExpiredBans(ctx context.Context, rt *runtime.Runtime) (err error) {
	lifted, err := gh.Repositories(rt).User.LiftExpiredBans(ctx)
	if err != nil {
		return err
	}
	if len(lifted) > 0 {
		rt.Info("cleanup", "expired_bans", "users", strings.Join(lifted, ", "))
	}
	return nil
}
