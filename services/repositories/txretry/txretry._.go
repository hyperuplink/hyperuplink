package txretry

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"xn--gckvb8fzb.com/glides/services/database"
)

const Attempts = 3

func Retryable(err error) bool {
	return hasCode(err, "40P01", "40001")
}

func hasCode(err error, codes ...string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	for _, code := range codes {
		if pgErr.Code == code {
			return true
		}
	}
	return false
}

func Do(ctx context.Context, db *database.Database, fn func(tx *database.Tx) error) (err error) {
	return do(ctx, db, fn, Retryable)
}

func DoOnConflict(ctx context.Context, db *database.Database, fn func(tx *database.Tx) error) (err error) {
	return do(ctx, db, fn, func(err error) bool {
		return hasCode(err, "40P01", "40001", "23505")
	})
}

func Exec(ctx context.Context, db *database.Database, sql string, args ...any) (affected int64, err error) {
	err = Do(ctx, db, func(tx *database.Tx) error {
		result, err := database.Exec(ctx, tx, sql, args...)
		if err != nil {
			return err
		}
		affected = result.RowsAffected()
		return nil
	})
	return affected, err
}

func do(ctx context.Context, db *database.Database, fn func(tx *database.Tx) error, retry func(error) bool) (err error) {
	for range Attempts {
		if err = once(ctx, db, fn); !retry(err) {
			return err
		}
	}
	return err
}

func once(ctx context.Context, db *database.Database, fn func(tx *database.Tx) error) (err error) {
	tx, err := db.Tx(ctx)
	if err != nil {
		return database.ConvertError(err)
	}
	defer tx.End(ctx)

	if err = fn(tx); err != nil {
		return err
	}

	return database.ConvertError(tx.Commit(ctx))
}
