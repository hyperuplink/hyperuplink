package post

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	"xn--gckvb8fzb.com/hyperuplink/models/postevent"
	"xn--gckvb8fzb.com/hyperuplink/models/vreply"
	"xn--gckvb8fzb.com/hyperuplink/models/vtopic"
)

type Locator struct {
	Target string `json:"target" form:"target" query:"target" validate:"required,oneof=topic reply"`
	ID     string `json:"id" form:"id" query:"id" validate:"required,max=64"`
}

type Post struct {
	Target         postevent.PostEventTarget
	ID             uuid.UUID
	ShortID        string
	AuthorID       uuid.UUID
	AuthorUsername string
	Name           string
	Text           string
	HTML           string
	Revision       int
	AttachmentIDs  []uuid.UUID
	CreatedAt      pgtype.Timestamp
	EditedAt       pgtype.Timestamp
	DeletedAt      pgtype.Timestamp
	SpammedAt      pgtype.Timestamp
	HeldAt         pgtype.Timestamp
	Topic          *vtopic.VTopic
	Reply          *vreply.VReply
	CategoryID     uuid.UUID
	ParentDeleted  bool
}

func (p *Post) IsTopic() bool {
	return p.Target == postevent.Topic
}

func (p *Post) Hidden() bool {
	return p.DeletedAt.Valid || p.SpammedAt.Valid || p.HeldAt.Valid ||
		p.Topic.DeletedAt.Valid || p.Topic.SpammedAt.Valid || p.Topic.HeldAt.Valid
}

func (p *Post) TopicPath() string {
	return fmt.Sprintf("_%s/%s/%s", p.Topic.CategorySlug, p.Topic.ForumSlug, p.Topic.Slug)
}

func (p *Post) Path() string {
	return fmt.Sprintf("%s#post-%s", p.TopicPath(), p.ShortID)
}

func (p *Post) ForumPath() string {
	return fmt.Sprintf("_%s/%s", p.Topic.CategorySlug, p.Topic.ForumSlug)
}

func (p *Post) subject() activity.Subject {
	if p.IsTopic() {
		return activity.Topic
	}
	return activity.Reply
}

func (p *Post) CanModerate(perms *permission.Resolution) bool {
	return perms.CanModerateID(p.CategoryID)
}

func (p *Post) CanEdit(actorID uuid.UUID, perms *permission.Resolution) bool {
	if p.DeletedAt.Valid {
		return false
	}
	if p.CanModerate(perms) {
		return true
	}
	return actorID == p.AuthorID &&
		perms.CanWriteID(p.CategoryID) &&
		!p.Topic.LockedAt.Valid &&
		!p.Hidden()
}

func (p *Post) CanDelete(actorID uuid.UUID, perms *permission.Resolution) error {
	if p.DeletedAt.Valid {
		return errs.ErrNoRows
	}
	if p.CanModerate(perms) {
		return nil
	}
	if actorID != p.AuthorID || p.Hidden() {
		return errs.ErrForbidden
	}
	if p.IsTopic() && p.Topic.Replies > 0 {
		return errs.ErrTopicHasReplies
	}
	return nil
}

func Resolve(
	ctx context.Context,
	rt *runtime.Runtime,
	perms *permission.Resolution,
	loc Locator,
) (p *Post, err error) {
	repos := gh.Repositories(rt)
	all := common.QueryOptions{Limit: 1, WithDeleted: true, WithSpammed: true}
	id, perr := uuid.Parse(loc.ID)

	p = &Post{Target: postevent.PostEventTarget(loc.Target)}
	switch p.Target {
	case postevent.Topic:
		if perr == nil {
			p.Topic, err = repos.Topic.VGetByUUID(ctx, id, all)
		} else {
			p.Topic, err = repos.Topic.VGetByShortID(ctx, loc.ID, all)
		}
		if err != nil {
			return nil, err
		}
		top := p.Topic
		p.ID, p.ShortID, p.AuthorID, p.AuthorUsername = top.ID, top.ShortID, top.AuthorID, top.AuthorUsername
		p.Name, p.Text, p.HTML, p.Revision = top.Name, top.Text, top.HTML, top.Revision
		p.AttachmentIDs = top.AttachmentIDs
		p.CreatedAt, p.EditedAt, p.DeletedAt, p.SpammedAt = top.CreatedAt, top.EditedAt, top.DeletedAt, top.SpammedAt
		p.HeldAt = top.HeldAt
	case postevent.Reply:
		if perr == nil {
			p.Reply, err = repos.Reply.VGetByUUID(ctx, id, all)
		} else {
			p.Reply, err = repos.Reply.VGetByShortID(ctx, loc.ID, all)
		}
		if err != nil {
			return nil, err
		}
		if p.Topic, err = repos.Topic.VGetByUUID(ctx, p.Reply.TopicID, all); err != nil {
			return nil, err
		}
		rep := p.Reply
		p.ID, p.ShortID, p.AuthorID, p.AuthorUsername = rep.ID, rep.ShortID, rep.AuthorID, rep.AuthorUsername
		p.Name, p.Text, p.HTML, p.Revision = p.Topic.Name, rep.Text, rep.HTML, rep.Revision
		p.AttachmentIDs = rep.AttachmentIDs
		p.CreatedAt, p.EditedAt, p.DeletedAt, p.SpammedAt = rep.CreatedAt, rep.EditedAt, rep.DeletedAt, rep.SpammedAt
		p.HeldAt = rep.HeldAt
	default:
		return nil, errs.ErrNoRows
	}

	fum, err := repos.Forum.GetByUUID(ctx, p.Topic.ForumID, all)
	if err != nil {
		return nil, err
	}
	p.CategoryID = fum.CategoryID
	cat, err := repos.Category.GetByUUID(ctx, fum.CategoryID, all)
	if err != nil {
		return nil, err
	}
	p.ParentDeleted = fum.DeletedAt.Valid || cat.DeletedAt.Valid ||
		(!p.IsTopic() && p.Topic.DeletedAt.Valid)

	if !perms.CanReadID(p.CategoryID) || (p.Hidden() && !p.CanModerate(perms)) {
		return nil, errs.ErrNoRows
	}

	return p, nil
}

func ResolveModerated(
	ctx context.Context,
	rt *runtime.Runtime,
	perms *permission.Resolution,
	loc Locator,
) (p *Post, err error) {
	if p, err = Resolve(ctx, rt, perms, loc); err != nil {
		return nil, err
	}
	if !p.CanModerate(perms) {
		return nil, errs.ErrForbidden
	}
	return p, nil
}

func record(
	ctx context.Context,
	rt *runtime.Runtime,
	kind activity.Kind,
	actorID uuid.UUID,
	p *Post,
	reason string,
	extra activity.Context,
) {
	if actorID == p.AuthorID {
		return
	}

	extra.Reason = reason
	extra.CategoryID = p.CategoryID.String()
	extra.AuthorID = p.AuthorID.String()

	rec, err := activity.NewModeration(kind, actorID, p.subject(), p.ID, extra)
	if err != nil {
		rt.Error("moderation", err)
		return
	}
	if err = gh.Activity(rt).Record(ctx, rec); err != nil {
		rt.Error("moderation", err)
	}
}

func resolveReports(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	p *Post,
	resolution postevent.Resolution,
) error {
	_, err := gh.Repositories(rt).PostEvent.ResolveReports(ctx, p.Target, p.ID, actorID, resolution)
	return err
}
