package setting

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"xn--gckvb8fzb.com/glides/services/config"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/memo"
)

type Repository struct {
	db   *database.Database
	cfg  *config.Config
	memo *memo.Memo
}

func New(db *database.Database, cfg *config.Config, board *memo.Memo) (*Repository, error) {
	repo := new(Repository)
	repo.db = db
	repo.cfg = cfg
	repo.memo = board

	return repo, nil
}

func (repo *Repository) Startup() (err error) {
	ctx := context.Background()

	var settingSystem *setting.Setting[setting.System]

	if settingSystem, err = GetByID[setting.System](ctx, repo, "system"); err != nil {
		settingSystem = new(setting.Setting[setting.System])
		settingSystem.ID = "system"
		settingSystem.JSONValue = setting.NewSystem()
		if _, err = Create(ctx, repo, settingSystem); err != nil {
			return err
		}
	}

	var settingGeneral *setting.Setting[setting.General]

	if settingGeneral, err = GetByID[setting.General](ctx, repo, "general"); err != nil {
		settingGeneral = new(setting.Setting[setting.General])
		settingGeneral.ID = "general"
		settingGeneral.JSONValue = setting.General{}
		if _, err = Create(ctx, repo, settingGeneral); err != nil {
			return err
		}
	}

	var settingTopics *setting.Setting[setting.Topics]

	if settingTopics, err = GetByID[setting.Topics](ctx, repo, "topics"); err != nil {
		settingTopics = new(setting.Setting[setting.Topics])
		settingTopics.ID = "topics"
		settingTopics.JSONValue = setting.Topics{
			AllowKindPoll: true,
		}
		if _, err = Create(ctx, repo, settingTopics); err != nil {
			return err
		}
	}

	var settingProfiles *setting.Setting[setting.Profiles]

	if settingProfiles, err = GetByID[setting.Profiles](ctx, repo, "profiles"); err != nil {
		settingProfiles = new(setting.Setting[setting.Profiles])
		settingProfiles.ID = "profiles"
		settingProfiles.JSONValue = setting.Profiles{
			EnablePicture:            false,
			PictureUploadFormats:     setting.PictureUploadFormatOptions,
			PictureFormat:            "webp",
			PictureMaxSize:           setting.DEFAULT_PICTURE_MAX_SIZE,
			PictureStorageProviderID: "",
			PictureStoragePath:       "profile-pictures",
		}
		if _, err = Create(ctx, repo, settingProfiles); err != nil {
			return err
		}
	} else if settingProfiles.JSONValue.PictureStorageProviderID != "" {
		var storages config.Storages
		if storages, err = repo.cfg.Storages(); err != nil {
			return err
		}

		exists := false
		for _, storage := range storages {
			if storage.ID == settingProfiles.JSONValue.PictureStorageProviderID {
				exists = true
				break
			}
		}

		if !exists {
			settingProfiles.JSONValue.EnablePicture = false
			settingProfiles.JSONValue.PictureStorageProviderID = ""
			if err = Update(ctx, repo, settingProfiles); err != nil {
				return err
			}
		}
	}

	var settingAttachments *setting.Setting[setting.Attachments]

	if settingAttachments, err = GetByID[setting.Attachments](ctx, repo, "attachments"); err != nil {
		settingAttachments = new(setting.Setting[setting.Attachments])
		settingAttachments.ID = "attachments"
		settingAttachments.JSONValue = setting.Attachments{
			EnableAttachments: false,
			UploadFormats:     setting.AttachmentDefaultUploadFormats,
			MaxSize:           setting.DEFAULT_ATTACHMENT_MAX_SIZE,
			StorageProviderID: "",
			StoragePath:       "attachments",
		}
		if _, err = Create(ctx, repo, settingAttachments); err != nil {
			return err
		}
	} else if settingAttachments.JSONValue.StorageProviderID != "" {
		var storages config.Storages
		if storages, err = repo.cfg.Storages(); err != nil {
			return err
		}

		exists := false
		for _, storage := range storages {
			if storage.ID == settingAttachments.JSONValue.StorageProviderID {
				exists = true
				break
			}
		}

		if !exists {
			settingAttachments.JSONValue.EnableAttachments = false
			settingAttachments.JSONValue.StorageProviderID = ""
			if err = Update(ctx, repo, settingAttachments); err != nil {
				return err
			}
		}
	}

	var settingCommsEmail *setting.Setting[setting.CommsEmail]

	if settingCommsEmail, err = GetByID[setting.CommsEmail](ctx, repo, "comms_email"); err != nil {
		settingCommsEmail = new(setting.Setting[setting.CommsEmail])
		settingCommsEmail.ID = "comms_email"
		settingCommsEmail.JSONValue = setting.CommsEmail{
			TargetID: "",
		}
		if _, err = Create(ctx, repo, settingCommsEmail); err != nil {
			return err
		}
	} else if settingCommsEmail.JSONValue.TargetID != "" {
		var targets config.Targets
		if targets, err = repo.cfg.Targets(); err != nil {
			return err
		}

		exists := false
		for _, target := range targets {
			if target.ID == settingCommsEmail.JSONValue.TargetID &&
				target.Serves(config.TargetTypeEmail) {
				exists = true
				break
			}
		}

		if !exists {
			settingCommsEmail.JSONValue.TargetID = ""
			if err = Update(ctx, repo, settingCommsEmail); err != nil {
				return err
			}
		}
	}

	var settingCommsXMPP *setting.Setting[setting.CommsXMPP]

	if settingCommsXMPP, err = GetByID[setting.CommsXMPP](ctx, repo, "comms_xmpp"); err != nil {
		settingCommsXMPP = new(setting.Setting[setting.CommsXMPP])
		settingCommsXMPP.ID = "comms_xmpp"
		settingCommsXMPP.JSONValue = setting.CommsXMPP{
			TargetID: "",
		}
		if _, err = Create(ctx, repo, settingCommsXMPP); err != nil {
			return err
		}
	} else if settingCommsXMPP.JSONValue.TargetID != "" {
		var targets config.Targets
		if targets, err = repo.cfg.Targets(); err != nil {
			return err
		}

		exists := false
		for _, target := range targets {
			if target.ID == settingCommsXMPP.JSONValue.TargetID &&
				target.Serves(config.TargetTypeXMPP) {
				exists = true
				break
			}
		}

		if !exists {
			settingCommsXMPP.JSONValue.TargetID = ""
			if err = Update(ctx, repo, settingCommsXMPP); err != nil {
				return err
			}
		}
	}

	if _, err = GetByID[setting.LinkKey](ctx, repo, "link_key"); errors.Is(err, errs.ErrNoRows) {
		raw := make([]byte, 32)
		if _, err = rand.Read(raw); err != nil {
			return err
		}
		settingLinkKey := new(setting.Setting[setting.LinkKey])
		settingLinkKey.ID = "link_key"
		settingLinkKey.JSONValue = setting.LinkKey{Key: hex.EncodeToString(raw)}
		if err = CreateIfMissing(ctx, repo, settingLinkKey); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	var settingAuth *setting.Setting[setting.Auth]

	if settingAuth, err = GetByID[setting.Auth](ctx, repo, "auth"); err != nil {
		settingAuth = new(setting.Setting[setting.Auth])
		settingAuth.ID = "auth"
		settingAuth.JSONValue = setting.NewAuth()
		if _, err = Create(ctx, repo, settingAuth); err != nil {
			return err
		}
	}

	var settingTheme *setting.Setting[setting.Theme]

	if settingTheme, err = GetByID[setting.Theme](ctx, repo, "theme"); err != nil {
		settingTheme = new(setting.Setting[setting.Theme])
		settingTheme.ID = "theme"
		settingTheme.JSONValue = setting.Theme{
			Theme:                  setting.DEFAULT_THEME,
			Colorscheme:            setting.DEFAULT_COLORSCHEME,
			ThemeStorageProviderID: "",
			ThemeStoragePath:       "theme",
			CustomBanner:           "",
			CustomFavicon:          "",
		}
		if _, err = Create(ctx, repo, settingTheme); err != nil {
			return err
		}
	} else if settingTheme.JSONValue.ThemeStorageProviderID != "" {
		var storages config.Storages
		if storages, err = repo.cfg.Storages(); err != nil {
			return err
		}

		exists := false
		for _, storage := range storages {
			if storage.ID == settingTheme.JSONValue.ThemeStorageProviderID {
				exists = true
				break
			}
		}

		if !exists {
			settingTheme.JSONValue.ThemeStorageProviderID = ""
			settingTheme.JSONValue.CustomBanner = ""
			if err = Update(ctx, repo, settingTheme); err != nil {
				return err
			}
		}
	}

	return nil
}

func (repo *Repository) Shutdown() error {
	return nil
}
