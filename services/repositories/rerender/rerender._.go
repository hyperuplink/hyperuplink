package rerender

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/services/database"
	"xn--gckvb8fzb.com/hyperuplink/services/repositories/txretry"
)

const batchSize = 200

type Table struct {
	Name  string
	Text  string
	HTML  string
	Guard string
	Where string
}

type stored struct {
	ID    uuid.UUID `json:"id"`
	Text  string    `json:"text"`
	HTML  string    `json:"html"`
	Guard string    `json:"guard"`
}

func Run(
	ctx context.Context,
	db *database.Database,
	t Table,
	render func(text string) (string, error),
) (changed int64, err error) {
	where := "TRUE"
	if t.Where != "" {
		where = t.Where
	}
	selectSQL := fmt.Sprintf(`SELECT id, COALESCE(%s, '') AS text, COALESCE(%s, '') AS html,
		COALESCE(%s::text, '') AS guard FROM %s
		WHERE id > $1 AND %s ORDER BY id LIMIT $2`, t.Text, t.HTML, t.Guard, t.Name, where)
	updateSQL := fmt.Sprintf(`UPDATE %s t SET %s = r.html FROM rerendered r
		WHERE t.id = r.id AND COALESCE(t.%s::text, '') = r.guard`, t.Name, t.HTML, t.Guard)

	err = txretry.Do(ctx, db, func(tx *database.Tx) error {
		changed = 0
		if _, err := database.Exec(ctx, tx, `CREATE TEMP TABLE rerendered
			(id uuid PRIMARY KEY, guard text NOT NULL, html text NOT NULL) ON COMMIT DROP`); err != nil {
			return err
		}
		pending := 0
		after := uuid.Nil
		for {
			rows, err := database.Rows[stored](ctx, tx, selectSQL, after, batchSize)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				break
			}
			var ids []uuid.UUID
			var guards, htmls []string
			for _, row := range rows {
				html, err := render(row.Text)
				if err != nil {
					return err
				}
				if html != row.HTML {
					ids = append(ids, row.ID)
					guards = append(guards, row.Guard)
					htmls = append(htmls, html)
				}
				after = row.ID
			}
			if len(ids) > 0 {
				if _, err := database.Exec(ctx, tx, `INSERT INTO rerendered (id, guard, html)
					SELECT * FROM unnest($1::uuid[], $2::text[], $3::text[])`, ids, guards, htmls); err != nil {
					return err
				}
				pending += len(ids)
			}
		}
		if pending == 0 {
			return nil
		}
		result, err := database.Exec(ctx, tx, updateSQL)
		if err != nil {
			return err
		}
		changed = result.RowsAffected()
		return nil
	})
	return changed, err
}
