package postevent

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/glides/services/repositories/common"
	"xn--gckvb8fzb.com/hyperuplink/errs"
	"xn--gckvb8fzb.com/hyperuplink/models/postevent"
)

func (repo *Repository) GetByUUID(
	ctx context.Context,
	id uuid.UUID,
	qo common.QueryOptions,
) (model *postevent.PostEvent, err error) {
	return database.Row[postevent.PostEvent](ctx, repo.db, qo.Query(
		`SELECT * FROM postevents WHERE id = $1`,
		common.QueryCapabilities{
			HasDeleted: true,
		}),
		id,
	)
}

func (repo *Repository) GetByID(
	ctx context.Context,
	id string,
	qo common.QueryOptions,
) (model *postevent.PostEvent, err error) {
	var uuID uuid.UUID

	if uuID, err = uuid.Parse(id); err != nil {
		return nil, database.ConvertError(err)
	}

	return repo.GetByUUID(ctx, uuID, qo)
}

func (repo *Repository) TallyForTopicUUID(
	ctx context.Context,
	evType postevent.PostEventType,
	id uuid.UUID,
	qo common.QueryOptions,
) (tally map[int]int, err error) {
	var rows database.Cursor

	tally = make(map[int]int)

	qoc := qo
	qoc.OrderBy = ""
	qoc.Limit = 0
	qoc.Page = 0

	rows, err = repo.db.Query(ctx, fmt.Sprintf(
		`SELECT selection, COUNT(*) AS votes FROM (%s) selections GROUP BY selection`,
		qoc.Query(
			`SELECT selection FROM postevents
			WHERE type = $1 AND target = $2 AND topic_id = $3`,
			common.QueryCapabilities{
				HasDeleted: true,
			}),
	),
		evType,
		postevent.Topic,
		id,
	)
	if err != nil {
		return nil, database.ConvertError(err)
	}
	defer rows.Close()

	for rows.Next() {
		var selection int
		var votes int64

		if err = rows.Scan(&selection, &votes); err != nil {
			return nil, database.ConvertError(err)
		}

		tally[selection] = int(votes)
	}

	return tally, database.ConvertError(rows.Err())
}

func (repo *Repository) SelectionForTopicUUID(
	ctx context.Context,
	evType postevent.PostEventType,
	id uuid.UUID,
	authorID uuid.UUID,
	qo common.QueryOptions,
) (selection int, ok bool, err error) {
	err = repo.db.QueryRow(ctx, qo.Query(
		`SELECT selection FROM postevents
		WHERE type = $1 AND target = $2 AND topic_id = $3 AND author_id = $4`,
		common.QueryCapabilities{
			HasDeleted: true,
		}),
		evType,
		postevent.Topic,
		id,
		authorID,
	).Scan(&selection)
	if err != nil {
		if err = database.ConvertError(err); errors.Is(err, errs.ErrNoRows) {
			return -1, false, nil
		}
		return -1, false, err
	}

	return selection, true, nil
}

func (repo *Repository) OpenReportsFor(
	ctx context.Context,
	target postevent.PostEventTarget,
	postID uuid.UUID,
) (count int64, err error) {
	return database.Value[int64](ctx, repo.db, `SELECT COUNT(*) FROM postevents
		WHERE type = 'report' AND resolved_at IS NULL AND deleted_at IS NULL
		AND target = $1
		AND CASE WHEN $1 = 'topic' THEN topic_id = $2 ELSE reply_id = $2 END`,
		target,
		postID,
	)
}
