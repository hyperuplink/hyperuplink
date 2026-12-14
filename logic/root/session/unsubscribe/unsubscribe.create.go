package unsubscribe

import (
	"context"

	"xn--gckvb8fzb.com/glides/runtime"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
	settingRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/setting"
)

const (
	ScopeTopic = "topic"
	ScopeAll   = "all"
)

type CreateInput struct {
	Token string `json:"token" form:"token" validate:"required,max=128"`
	Scope string `json:"scope" form:"scope" validate:"required,oneof=topic all"`
}

func Create(ctx context.Context, rt *runtime.Runtime, in *CreateInput) error {
	usr, topicID, err := resolve(ctx, rt, in.Token)
	if err != nil {
		return err
	}

	if in.Scope == ScopeTopic {
		return gh.Repositories(rt).User.OptOutOfTopic(ctx, usr.ID, topicID)
	}

	profile, err := settingRepo.GetOrCreateUserProfile(ctx, gh.Repositories(rt).Setting, usr.ID)
	if err != nil {
		return err
	}
	profile.JSONValue.NotifyOnReply = false
	return settingRepo.Update[setting.UserProfile](ctx, gh.Repositories(rt).Setting, profile)
}
