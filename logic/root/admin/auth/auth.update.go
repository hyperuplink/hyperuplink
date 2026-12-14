package auth

import (
	"context"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicactivity "xn--gckvb8fzb.com/hyperuplink/logic/helpers/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

type UpdateInput struct {
	AddressType            int  `json:"allowed_address_type" form:"address_type" validate:"oneof=0 1 2"`
	NewAccountDays         int  `json:"new_account_days" form:"new_account_days" validate:"min=0,max=365"`
	NewAccountPostsPerHour int  `json:"new_account_posts_per_hour" form:"new_account_posts_per_hour" validate:"min=0,max=1000"`
	NewAccountLinks        bool `json:"new_account_links" form:"new_account_links"`
	FirstPostApproval      bool `json:"first_post_approval" form:"first_post_approval"`
}

func Update(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.NullUUID,
	in *UpdateInput,
) (err error) {
	settingAuth, err := settingRepo.GetByID[setting.Auth](ctx,
		gh.Repositories(rt).Setting,
		"auth",
	)
	if err != nil {
		return err
	}

	before := settingAuth.JSONValue

	settingAuth.JSONValue.AddressType = setting.AddressType(in.AddressType)
	settingAuth.JSONValue.NewAccountDays = in.NewAccountDays
	settingAuth.JSONValue.NewAccountPostsPerHour = in.NewAccountPostsPerHour
	settingAuth.JSONValue.NewAccountLinks = in.NewAccountLinks
	settingAuth.JSONValue.FirstPostApproval = in.FirstPostApproval

	if err = settingRepo.Update[setting.Auth](ctx,
		gh.Repositories(rt).Setting,
		settingAuth,
	); err != nil {
		return err
	}

	if actorID.Valid {
		logicactivity.RecordAdminSettingsUpdate(ctx, rt, actorID.UUID,
			"auth", before, settingAuth.JSONValue)
	}

	return nil
}
