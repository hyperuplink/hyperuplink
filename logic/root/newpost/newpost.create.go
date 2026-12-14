package newpost

import (
	"context"
	"strings"
	"time"
	"xn--gckvb8fzb.com/glides/services/markdown"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lithammer/shortuuid/v4"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/posting"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/topic"
	"xn--gckvb8fzb.com/hyperuplink/models/vtopic"
)

type CreateInput struct {
	Name        string   `json:"name" form:"name" validate:"required,min=1,max=78"`
	Text        string   `json:"text" form:"text" validate:"required,min=1,max=65536"`
	ForumID     string   `json:"forum_id" form:"forum_id" validate:"required,uuid"`
	Kind        string   `json:"kind" form:"kind" validate:"omitempty,oneof=regular poll"`
	PollOptions []string `json:"poll_options" form:"poll_options" validate:"omitempty,dive,max=78"`
	PollEndsAt  string   `json:"poll_ends_at" form:"poll_ends_at"`

	Attachments int `json:"-" form:"-"`
}

func Create(
	ctx context.Context,
	rt *runtime.Runtime,
	authorID uuid.UUID,
	perms *permission.Resolution,
	location *time.Location,
	in *CreateInput,
	attachments func(authorID uuid.UUID) ([]uuid.UUID, error),
) (vtop *vtopic.VTopic, err error) {
	top := new(topic.Topic)
	top.ShortID = shortuuid.New()
	top.Name = in.Name
	top.SetSlugFromName()
	if top.ForumID, err = uuid.Parse(in.ForumID); err != nil {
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

	top.AuthorID = authorID
	top.Kind = topic.Regular
	top.Anonymous = false
	top.Text = in.Text
	if top.HTML, err = markdown.From(rt).Convert(top.Text); err != nil {
		return nil, err
	}

	verdict, err := posting.Check(ctx, rt, authorID, perms, fum.CategoryID,
		strings.Join(append([]string{top.Name, top.Text}, in.PollOptions...), "\n"), top.HTML, in.Attachments)
	if err != nil {
		return nil, err
	}
	if verdict.Hold {
		top.HeldAt = pgtype.Timestamp{Time: time.Now().UTC(), Valid: true}
	}

	if topic.Kind(in.Kind) == topic.Poll {
		if err = ApplyPoll(ctx, rt, top, &PollInput{
			Options:  in.PollOptions,
			EndsAt:   in.PollEndsAt,
			Location: location,
		}); err != nil {
			return nil, err
		}
	}

	if attachments != nil {
		if top.AttachmentIDs, err = attachments(authorID); err != nil {
			return nil, err
		}
	}
	if err = verdict.Attachments(len(top.AttachmentIDs)); err != nil {
		return nil, err
	}

	if _, err = gh.Repositories(rt).Topic.Create(ctx, top); err != nil {
		return nil, err
	}

	return gh.Repositories(rt).Topic.VGetByForumUUIDSlug(ctx,
		top.ForumID,
		top.Slug,
		common.QueryOptions{
			Limit:       1,
			WithSpammed: true,
		},
	)
}
