package setting

import (
	"context"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/models/setting"
)

func Create[T any](
	ctx context.Context,
	repo *Repository,
	model *setting.Setting[T],
) (rowID string, err error) {
	defer repo.memo.Reset()

	return database.Value[string](ctx, repo.db, `INSERT INTO settings (
  id
  ,string_value
  ,int_value
	,json_value
  ,time_value
	) VALUES (
		$1
		,$2
		,$3
		,$4
		,$5
	) RETURNING id`,
		model.ID,
		model.StringValue,
		model.IntValue,
		model.JSONValue,
		model.TimeValue,
	)
}

func CreateIfMissing[T any](
	ctx context.Context,
	repo *Repository,
	model *setting.Setting[T],
) (err error) {
	defer repo.memo.Reset()

	_, err = database.Exec(ctx, repo.db, `INSERT INTO settings (
		id, string_value, int_value, json_value, time_value
		) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO NOTHING`,
		model.ID,
		model.StringValue,
		model.IntValue,
		model.JSONValue,
		model.TimeValue,
	)
	return err
}
