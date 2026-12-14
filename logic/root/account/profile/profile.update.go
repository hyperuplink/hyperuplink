package profile

import (
	"context"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/markdown"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/posting"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

func Update(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	in *UpdateInput,
) (err error) {
	signatureHTML := ""
	if in.SignatureText != "" {
		if signatureHTML, err = markdown.From(rt).Convert(in.SignatureText); err != nil {
			return err
		}
	}
	if in.SignatureText != usr.SignatureText {
		if err = posting.CheckSignature(ctx, rt, usr.ID, in.SignatureText, signatureHTML); err != nil {
			return err
		}
	}

	if in.ProfilePicture != nil && in.ProfilePicture.Filename != "" {
		if err = StorePicture(ctx, rt, usr, in.ProfilePicture); err != nil {
			return err
		}
		if err = gh.Repositories(rt).User.SetPicture(ctx, usr.ID, usr.ProfilePicture); err != nil {
			return err
		}
	}

	usr.SignatureText = in.SignatureText
	usr.SignatureHTML = signatureHTML

	if err = gh.Repositories(rt).User.SetSignature(ctx, usr.ID, usr.SignatureText, usr.SignatureHTML); err != nil {
		return err
	}

	settingUserProfile, err := settingRepo.GetOrCreateUserProfile(ctx,
		gh.Repositories(rt).Setting,
		usr.ID,
	)
	if err != nil {
		return err
	}

	settingUserProfile.JSONValue.NotifyOnReply = in.NotifyOnReply

	return settingRepo.Update[setting.UserProfile](ctx,
		gh.Repositories(rt).Setting,
		settingUserProfile,
	)
}
