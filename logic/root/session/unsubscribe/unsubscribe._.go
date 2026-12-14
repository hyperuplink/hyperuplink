package unsubscribe

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/links"
	logicperms "xn--gckvb8fzb.com/hyperuplink/logic/helpers/perms"
	"xn--gckvb8fzb.com/hyperuplink/models/user"
)

type View struct {
	Username  string
	TopicName string
}

func resolve(ctx context.Context, rt *runtime.Runtime, token string) (usr *user.User, topicID uuid.UUID, err error) {
	userID, topicID, err := links.ParseReplyToken(ctx, rt, token)
	if err != nil {
		return nil, uuid.Nil, err
	}
	usr, err = gh.Repositories(rt).User.GetByUUID(ctx, userID, common.QueryOptions{Limit: 1, WithBanned: true})
	if errors.Is(err, errs.ErrNoRows) {
		return nil, uuid.Nil, errs.ErrUnsubscribeTokenWrong
	}
	return usr, topicID, err
}

func Show(ctx context.Context, rt *runtime.Runtime, token string) (*View, error) {
	usr, topicID, err := resolve(ctx, rt, token)
	if err != nil {
		return nil, err
	}
	view := &View{Username: usr.Username}
	top, err := gh.Repositories(rt).Topic.GetByUUID(ctx, topicID, common.QueryOptions{Limit: 1})
	if err != nil {
		return view, nil
	}
	fum, err := gh.Repositories(rt).Forum.GetByUUID(ctx, top.ForumID, common.QueryOptions{Limit: 1})
	if err != nil {
		return view, nil
	}
	role, memberOf := usr.Role, usr.MemberOf
	if usr.BannedAt.Valid {
		role, memberOf = user.GuestRole, nil
	}
	if logicperms.Resolve(ctx, rt, role, memberOf).CanReadID(fum.CategoryID) {
		view.TopicName = top.Name
	}
	return view, nil
}
