package moderation

import (
	"context"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
	"xn--gckvb8fzb.com/hyperuplink/models/permission"
)

const PerPage = 25

func ModeratedCategories(
	ctx context.Context,
	rt *runtime.Runtime,
	perms *permission.Resolution,
) (ids []uuid.UUID, all bool, err error) {
	if perms.IsAdmin {
		return nil, true, nil
	}
	if !perms.ModeratesAny() {
		return nil, false, errs.ErrForbidden
	}

	cats, err := gh.Repositories(rt).Category.All(ctx, common.QueryOptions{})
	if err != nil {
		return nil, false, err
	}
	ids = []uuid.UUID{}
	for _, c := range cats {
		if perms.CanModerateID(c.ID) {
			ids = append(ids, c.ID)
		}
	}
	return ids, false, nil
}

func pages(total int64) int {
	return int((total + PerPage - 1) / PerPage)
}
