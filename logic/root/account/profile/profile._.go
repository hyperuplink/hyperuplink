package profile

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"os"
	"xn--gckvb8fzb.com/glides/services/storage"
	"xn--gckvb8fzb.com/hyperuplink/services/magick"

	"github.com/gabriel-vasile/mimetype"
	"github.com/lithammer/shortuuid/v4"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

type UpdateInput struct {
	ProfilePicture *multipart.FileHeader `json:"-" form:"profile_picture" validate:""`
	SignatureText  string                `json:"signature_text" form:"signature_text" validate:"max=256"`
	NotifyOnReply  bool                  `json:"notify_on_reply" form:"notify_on_reply"`
}

type View struct {
	Profiles    *setting.Profiles    `json:"profiles"`
	UserProfile *setting.UserProfile `json:"user_profile"`
}

func PicturesEnabled(ctx context.Context, rt *runtime.Runtime) (enabled bool, err error) {
	settingProfiles, err := settingRepo.GetByID[setting.Profiles](ctx,
		gh.Repositories(rt).Setting,
		"profiles",
	)
	if err != nil {
		return false, err
	}

	return settingProfiles.JSONValue.EnablePicture, nil
}

func StorePicture(
	ctx context.Context,
	rt *runtime.Runtime,
	usr *user.User,
	fh *multipart.FileHeader,
) (err error) {
	settingProfiles, err := settingRepo.GetByID[setting.Profiles](ctx,
		gh.Repositories(rt).Setting,
		"profiles",
	)
	if err != nil {
		return err
	}
	profiles := settingProfiles.JSONValue

	if !profiles.EnablePicture {
		return nil
	}

	if fh.Size > profiles.GetPictureMaxSize() {
		return errs.ErrPictureTooLarge
	}

	pictureFile, err := fh.Open()
	if err != nil {
		return err
	}
	defer pictureFile.Close()

	mtype, err := mimetype.DetectReader(pictureFile)
	if err != nil {
		return err
	}
	if _, err = pictureFile.Seek(0, io.SeekStart); err != nil {
		return err
	}

	allowed := false
	for _, format := range profiles.PictureUploadFormats {
		if mtype.Is(format) {
			allowed = true
			break
		}
	}
	if !allowed {
		return errs.ErrPictureFormatNotAllowed
	}

	converted, convertedName, err := gh.Magick(rt).ConvertProfilePicture(
		ctx,
		pictureFile,
		mtype.String(),
		profiles.PictureFormat,
	)
	if errors.Is(err, magick.ErrInputRejected) {
		rt.Warn("magick", "the picture could not be converted", "error", err)
		return errs.ErrPictureUnreadable
	}
	if err != nil {
		return err
	}

	pictureID := shortuuid.New()

	if err = storage.From(rt).StoreFile(
		profiles.PictureStorageProviderID,
		converted,
		profiles.PictureStoragePath+"/"+pictureID+"."+profiles.PictureFormat,
	); err != nil {
		return err
	}

	converted.Close()
	if convertedName != "" {
		os.Remove(convertedName)
	}

	previous := usr.ProfilePicture
	usr.ProfilePicture = pictureID

	if previous != "" && previous != pictureID {
		deletePictureFile(rt, &profiles, usr, previous)
	}

	return nil
}

func DeletePicture(ctx context.Context, rt *runtime.Runtime, usr *user.User, picture string) {
	if picture == "" {
		return
	}
	settingProfiles, err := settingRepo.GetByID[setting.Profiles](ctx,
		gh.Repositories(rt).Setting,
		"profiles",
	)
	if err != nil {
		rt.Warn("profile picture: file not deleted", "user", usr.ID, "picture", picture, "error", err)
		return
	}
	deletePictureFile(rt, &settingProfiles.JSONValue, usr, picture)
}

func deletePictureFile(rt *runtime.Runtime, profiles *setting.Profiles, usr *user.User, picture string) {
	if err := storage.From(rt).DeleteFile(
		profiles.PictureStorageProviderID,
		profiles.PictureStoragePath+"/"+picture+"."+profiles.PictureFormat,
	); err != nil {
		rt.Warn("profile picture: file not deleted",
			"user", usr.ID, "picture", picture, "error", err)
	}
}
