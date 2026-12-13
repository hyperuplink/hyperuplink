package setting

import (
	"context"
	"errors"

	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
)

func Update[T any](
	ctx context.Context,
	repo *Repository,
	model *setting.Setting[T],
) (err error) {
	_, err = database.Exec(ctx, repo.db, `UPDATE settings SET
		 string_value = $2
		,int_value =    $3
		,json_value =   $4
		,time_value =   $5
		WHERE id =      $1`,
		model.ID,
		model.StringValue,
		model.IntValue,
		model.JSONValue,
		model.TimeValue,
	)
	repo.memo.Reset()

	return err
}

func (repo *Repository) DropAttachmentsHook(ctx context.Context) (hook string, err error) {
	hook, err = database.Value[string](ctx, repo.db, `SELECT COALESCE(json_value ->> 'on_upload_hook', '')
		FROM settings WHERE id = 'attachments'`,
	)
	if err != nil {
		if errors.Is(err, errs.ErrNoRows) {
			return "", nil
		}
		return "", err
	}

	if _, err = database.Exec(ctx, repo.db, `UPDATE settings
		SET json_value = json_value - 'on_upload_hook'
		WHERE id = 'attachments' AND json_value ? 'on_upload_hook'`,
	); err != nil {
		return "", err
	}
	repo.memo.Reset()

	return hook, nil
}
