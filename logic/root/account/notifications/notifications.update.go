package notifications

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type UpdateInput struct {
	TopicID string `json:"topic_id" form:"topic_id" validate:"required,uuid"`
	On      bool   `json:"on" form:"on"`
}

func Update(ctx context.Context, rt *runtime.Runtime, usr *user.User, in *UpdateInput) error {
	topicID, err := uuid.Parse(in.TopicID)
	if err != nil {
		return err
	}
	if _, err = gh.Repositories(rt).Topic.GetByUUID(ctx, topicID, common.QueryOptions{Limit: 1}); err != nil {
		return err
	}
	if in.On {
		return gh.Repositories(rt).User.OptInToTopic(ctx, usr.ID, topicID)
	}
	return gh.Repositories(rt).User.OptOutOfTopic(ctx, usr.ID, topicID)
}
