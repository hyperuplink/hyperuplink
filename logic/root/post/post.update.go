package post

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/markdown"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	logicattachments "xn--gckvb8fzb.com/hyperuplink/logic/helpers/attachments"
	"xn--gckvb8fzb.com/hyperuplink/logic/helpers/posting"
	"xn--gckvb8fzb.com/hyperuplink/models/activity"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
	replyRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/reply"
	topicRepo "xn--gckvb8fzb.com/hyperuplink/services/repositories/topic"
)

type UpdateInput struct {
	Target   string `json:"target" form:"target" validate:"required,oneof=topic reply"`
	ID       string `json:"id" form:"id" validate:"required,max=64"`
	Revision int    `json:"revision" form:"revision" validate:"min=0"`
	Name     string `json:"name" form:"name" validate:"omitempty,max=78"`
	Text     string `json:"text" form:"text" validate:"required,min=1,max=65536"`
	Reason   string `json:"reason" form:"reason" validate:"omitempty,max=256"`
}

func Update(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	in *UpdateInput,
	attachments func(current []uuid.UUID) ([]uuid.UUID, error),
) (p *Post, err error) {
	if p, err = Edit(ctx, rt, actorID, perms, Locator{Target: in.Target, ID: in.ID}); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if p.IsTopic() && name == "" {
		return nil, fmt.Errorf("%w_name_required", errs.ErrValidation)
	}

	ids := p.AttachmentIDs
	if attachments != nil {
		if ids, err = attachments(p.AttachmentIDs); err != nil {
			return nil, err
		}
	}
	if err = checkAttachments(ctx, rt, actorID, p.AttachmentIDs, ids); err != nil {
		return nil, err
	}

	html, err := markdown.From(rt).Convert(in.Text)
	if err != nil {
		return nil, err
	}
	if err = posting.CheckEdit(ctx, rt, actorID, perms, p.CategoryID, name+"\n"+in.Text, html, len(ids)); err != nil {
		return nil, err
	}

	if p.IsTopic() {
		err = gh.Repositories(rt).Topic.Edit(ctx, p.ID, in.Revision, actorID, topicRepo.Edit{
			Name:          name,
			Text:          in.Text,
			HTML:          html,
			AttachmentIDs: ids,
		})
	} else {
		err = gh.Repositories(rt).Reply.Edit(ctx, p.ID, in.Revision, actorID, replyRepo.Edit{
			Text:          in.Text,
			HTML:          html,
			AttachmentIDs: ids,
		})
	}
	if err != nil {
		return nil, err
	}

	record(ctx, rt, activity.ModerationEdit, actorID, p, in.Reason, activity.Context{})

	return p, nil
}

func checkAttachments(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	current []uuid.UUID,
	next []uuid.UUID,
) error {
	if len(next) > logicattachments.MaxPerPost {
		return errs.ErrAttachmentTooMany
	}
	for _, id := range next {
		if slices.Contains(current, id) {
			continue
		}
		att, err := gh.Repositories(rt).Attachment.GetByUUID(ctx, id, common.QueryOptions{Limit: 1})
		if err != nil || att.AuthorID != actorID {
			return errs.ErrAttachmentNotFound
		}
	}
	return nil
}
