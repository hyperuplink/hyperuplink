package users

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
)

func Unban(ctx context.Context, rt *runtime.Runtime, actorID uuid.UUID, in *UserInput) (err error) {
	usr, err := getUser(ctx, rt, in.ID)
	if err != nil {
		return err
	}

	if err = gh.Repositories(rt).User.SetBanned(ctx, usr.ID,
		pgtype.Timestamp{}, pgtype.Timestamp{}, ""); err != nil {
		return err
	}

	if usr.BannedAt.Valid {
		record(ctx, rt, activity.AdminUnban, actorID, usr, activity.Context{})
	}
	return nil
}
