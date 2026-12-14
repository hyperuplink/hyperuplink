package topics

import (
	"context"
	"fmt"
	"net/url"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/links"
	"xn--gckvb8fzb.com/hyperuplink/models/asyncjob/notification/replynotification"
	"xn--gckvb8fzb.com/hyperuplink/models/reply"
)

type ReplyLocation struct {
	UnsubscribePath string
	CategoryID      uuid.UUID
	CategoryName    string
	CategoryPath    string

	ForumName string
	ForumPath string

	TopicID   uuid.UUID
	TopicName string
	TopicPath string
}

func (loc ReplyLocation) replyPath(rep *reply.Reply) string {
	return fmt.Sprintf("%s#post-%s", loc.TopicPath, rep.ShortID)
}

func SendReplyNotifications(
	ctx context.Context,
	rt *runtime.Runtime,
	rep *reply.Reply,
	byUsername string,
	subject string,
	loc ReplyLocation,
) error {
	recipients, err := gh.Repositories(rt).User.AllToNotifyForReply(ctx,
		loc.TopicID,
		rep.ID,
		rep.AuthorID,
		loc.CategoryID,
		common.QueryOptions{},
	)
	if err != nil {
		return err
	}

	if len(recipients) == 0 {
		return nil
	}

	payloads := make([]*replynotification.ReplyNotification, 0, len(recipients))
	for i := range recipients {
		payload, perr := replynotification.New(&recipients[i], subject)
		if perr != nil {
			return perr
		}

		payload.SetReply(rep, byUsername, loc.replyPath(rep))
		payload.SetCategory(loc.CategoryName, loc.CategoryPath)
		payload.SetForum(loc.ForumName, loc.ForumPath)
		payload.SetTopic(loc.TopicID, loc.TopicName, loc.TopicPath)

		if loc.UnsubscribePath != "" {
			token, terr := links.ReplyToken(ctx, rt, recipients[i].ID, loc.TopicID)
			if terr != nil {
				return terr
			}
			payload.SetUnsubscribe(loc.UnsubscribePath + "?token=" + url.QueryEscape(token))
		}

		payloads = append(payloads, payload)
	}

	return gh.Dispatch(rt).ReplyNotifications(payloads)
}
