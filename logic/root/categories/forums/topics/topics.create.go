package topics

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lithammer/shortuuid/v4"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/markdown"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/paging"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/posting"
	"xn--gckvb8fzb.com/hyperuplink/models/forum"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/reply"
	"xn--gckvb8fzb.com/hyperuplink/models/topic"
)

type CreateReplyInput struct {
	Text    string `json:"text" form:"text" validate:"required,min=1,max=65536"`
	TopicID string `json:"topic_id" form:"topic_id" validate:"required,uuid"`
	ReplyID string `json:"reply_id" form:"reply_id" validate:"omitempty,uuid"`

	Attachments int `json:"-" form:"-"`
}

type CreatedReply struct {
	Reply *reply.Reply
	Topic *topic.Topic
	Forum *forum.Forum
}

func CreateReply(
	ctx context.Context,
	rt *runtime.Runtime,
	authorID uuid.UUID,
	perms *permission.Resolution,
	in *CreateReplyInput,
	attachments func(authorID uuid.UUID) ([]uuid.UUID, error),
) (created *CreatedReply, err error) {
	rep := new(reply.Reply)
	rep.ShortID = shortuuid.New()
	if rep.TopicID, err = uuid.Parse(in.TopicID); err != nil {
		return nil, err
	}

	top, err := gh.Repositories(rt).Topic.GetByUUID(ctx,
		rep.TopicID,
		common.QueryOptions{Limit: 1},
	)
	if err != nil {
		return nil, err
	}
	fum, err := gh.Repositories(rt).Forum.GetByUUID(ctx,
		top.ForumID,
		common.QueryOptions{Limit: 1},
	)
	if err != nil {
		return nil, err
	}
	if !perms.CanReadID(fum.CategoryID) {
		return nil, errs.ErrNoRows
	}
	if !perms.CanWriteID(fum.CategoryID) {
		return nil, errs.ErrForbidden
	}
	if top.LockedAt.Valid && !perms.CanModerateID(fum.CategoryID) {
		return nil, errs.ErrTopicLocked
	}

	if in.ReplyID != "" {
		var replyUUID uuid.UUID
		if replyUUID, err = uuid.Parse(in.ReplyID); err != nil {
			return nil, errs.ErrReplyParentInvalid
		}
		parent, perr := gh.Repositories(rt).Reply.GetByUUID(ctx,
			replyUUID,
			common.QueryOptions{Limit: 1},
		)
		if perr != nil || parent.TopicID != rep.TopicID {
			return nil, errs.ErrReplyParentInvalid
		}
		rep.ReplyID = uuid.NullUUID{
			UUID:  replyUUID,
			Valid: true,
		}
	} else {
		rep.ReplyID = uuid.NullUUID{
			UUID:  uuid.Nil,
			Valid: false,
		}
	}
	rep.AuthorID = authorID
	rep.Text = in.Text
	if rep.HTML, err = markdown.From(rt).Convert(rep.Text); err != nil {
		return nil, err
	}

	verdict, err := posting.Check(ctx, rt, authorID, perms, fum.CategoryID, rep.Text, rep.HTML, in.Attachments)
	if err != nil {
		return nil, err
	}
	if verdict.Hold {
		rep.HeldAt = pgtype.Timestamp{Time: time.Now().UTC(), Valid: true}
	}

	if attachments != nil {
		if rep.AttachmentIDs, err = attachments(authorID); err != nil {
			return nil, err
		}
	}
	if err = verdict.Attachments(len(rep.AttachmentIDs)); err != nil {
		return nil, err
	}

	if rep.ID, err = gh.Repositories(rt).Reply.Create(ctx, rep); err != nil {
		return nil, err
	}

	return &CreatedReply{
		Reply: rep,
		Topic: top,
		Forum: fum,
	}, nil
}

func ReplyPages(
	ctx context.Context,
	rt *runtime.Runtime,
	topicID uuid.UUID,
	perPage int,
) (pages int, err error) {
	total, err := gh.Repositories(rt).Reply.VAllCountForTopicUUID(ctx,
		topicID,
		common.QueryOptions{},
	)
	if err != nil {
		return 0, err
	}

	return paging.Pages(total, perPage), nil
}
