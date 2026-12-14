package deletion

import (
	"context"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logiccredentials "xn--gckvb8fzb.com/hyperuplink/logic/helpers/credentials"
	logicotp "xn--gckvb8fzb.com/hyperuplink/logic/helpers/otp"
	logicprofile "xn--gckvb8fzb.com/hyperuplink/logic/root/account/profile"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	repouser "xn--gckvb8fzb.com/hyperuplink/services/repositories/user"
)

type DestroyInput struct {
	CurrentPassword string `json:"current_password" form:"current_password" validate:"required,max=64"`
	OTPCode         string `json:"otp_code" form:"otp_code" validate:"omitempty,numeric,len=6"`
	DeletePosts     bool   `json:"delete_posts" form:"delete_posts"`
}

func Destroy(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	in *DestroyInput,
) error {
	if err := logiccredentials.CheckPassword(ctx, rt, usr, in.CurrentPassword); err != nil {
		return err
	}

	if usr.OTPEnabled {
		if err := logicotp.Verify(ctx, rt, usr, in.OTPCode); err != nil {
			return err
		}
	}

	picture, err := gh.Repositories(rt).User.DeleteAccount(ctx, repouser.Deletion{
		ID:          usr.ID,
		Username:    usr.Username,
		At:          time.Now().UTC(),
		DeletePosts: in.DeletePosts,
	})
	if err != nil {
		return err
	}

	logicprofile.DeletePicture(ctx, rt, usr, picture)
	rt.Info("deletion", "account deleted", "user", usr.ID, "posts", in.DeletePosts)
	return nil
}
