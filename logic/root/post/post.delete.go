package post

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
)

func Delete(
	ctx context.Context,
	rt *runtime.Runtime,
	actorID uuid.UUID,
	perms *permission.Resolution,
	loc Locator,
) (p *Post, err error) {
	if p, err = Resolve(ctx, rt, perms, loc); err != nil {
		return nil, err
	}
	if err = p.CanDelete(actorID, perms); err != nil {
		return nil, err
	}
	return p, nil
}
