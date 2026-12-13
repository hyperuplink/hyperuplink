package session

import (
	"context"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
)

const CleanupPendingSignupsID string = "pending_signup_cleanup"

const CleanupPendingSignupsSpec string = "30 * * * *"

const PendingSignupLifetime = 7 * 24 * time.Hour

func CleanupPendingSignups(ctx context.Context, rt *runtime.Runtime) (err error) {
	deleted, err := gh.Repositories(rt).User.DeletePendingSentBefore(ctx,
		time.Now().UTC().Add(-PendingSignupLifetime),
	)
	if err != nil {
		return err
	}

	rt.Info("cleanup", "pending_signups", "deleted", deleted)

	return nil
}
