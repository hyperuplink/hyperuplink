package notify

import (
	"context"

	"xn--gckvb8fzb.com/glides/http/route"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logictopics "xn--gckvb8fzb.com/hyperuplink/logic/root/categories/forums/topics"
	logicpost "xn--gckvb8fzb.com/hyperuplink/logic/root/post"
)

func Reply(
	ctx context.Context,
	rt *runtime.Runtime,
	created *logictopics.CreatedReply,
	byUsername string,
	subject string,
) {
	cat, err := gh.Repositories(rt).Category.GetByUUID(ctx,
		created.Forum.CategoryID,
		common.QueryOptions{Limit: 1},
	)
	if err != nil {
		rt.Error("reply notification: cannot load category", "error", err)
		return
	}

	loc := logictopics.ReplyLocation{
		UnsubscribePath: route.For("SessionUnsubscribe").AsURL(),
		CategoryID:      cat.ID,
		CategoryName:    cat.Name,
		CategoryPath: route.For("Categories").Fill(map[string]string{
			"categories": cat.Slug,
		}).AsURL(),

		ForumName: created.Forum.Name,
		ForumPath: route.For("CategoriesForums").Fill(map[string]string{
			"categories": cat.Slug,
			"forums":     created.Forum.Slug,
		}).AsURL(),

		TopicID:   created.Topic.ID,
		TopicName: created.Topic.Name,
		TopicPath: route.For("CategoriesForumsTopics").Fill(map[string]string{
			"categories": cat.Slug,
			"forums":     created.Forum.Slug,
			"topics":     created.Topic.Slug,
		}).AsURL(),
	}

	if err = logictopics.SendReplyNotifications(
		ctx,
		rt,
		created.Reply,
		byUsername,
		subject,
		loc,
	); err != nil {
		rt.Error("reply notification: dispatch failed", "error", err)
	}
}

func Approved(ctx context.Context, rt *runtime.Runtime, p *logicpost.Post, subject string) {
	if p.IsTopic() || p.Reply == nil {
		return
	}
	fum, err := gh.Repositories(rt).Forum.GetByUUID(ctx, p.Topic.ForumID, common.QueryOptions{Limit: 1})
	if err != nil {
		rt.Error("reply notification: cannot load forum", "error", err)
		return
	}
	Reply(ctx, rt, &logictopics.CreatedReply{
		Reply: &p.Reply.Reply,
		Topic: &p.Topic.Topic,
		Forum: fum,
	}, p.AuthorUsername, subject)
}
