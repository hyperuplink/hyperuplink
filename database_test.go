package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const testDatabasePrefix string = "hyperuplink_test_"

const testDatabaseStaleAfter time.Duration = time.Hour

const testDatabaseTimeout time.Duration = 30 * time.Second

const testDatabaseInUse string = "55006"

func createTestDatabase(admin string) (name string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), testDatabaseTimeout)
	defer cancel()

	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		return "", err
	}
	defer conn.Close(ctx)

	if err = dropStaleTestDatabases(ctx, conn, time.Now()); err != nil {
		return "", err
	}

	suffix := make([]byte, 4)
	if _, err = rand.Read(suffix); err != nil {
		return "", err
	}
	name = testDatabasePrefix +
		strconv.FormatInt(time.Now().Unix(), 10) + "_" +
		hex.EncodeToString(suffix)

	_, err = conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize())

	return name, err
}

func dropTestDatabase(admin string, name string) (err error) {
	if !strings.HasPrefix(name, testDatabasePrefix) {
		return fmt.Errorf("refusing to drop %q", name)
	}

	ctx, cancel := context.WithTimeout(context.Background(), testDatabaseTimeout)
	defer cancel()

	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	_, err = conn.Exec(ctx,
		"DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)",
	)

	return err
}

func dropStaleTestDatabases(ctx context.Context, conn *pgx.Conn, now time.Time) (err error) {
	rows, err := conn.Query(ctx,
		`SELECT d.datname FROM pg_database d
		WHERE d.datname LIKE $1
		AND NOT EXISTS (SELECT 1 FROM pg_stat_activity a WHERE a.datname = d.datname)`,
		testDatabasePrefix+"%",
	)
	if err != nil {
		return err
	}

	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}

	for _, name := range names {
		created, ok := testDatabaseCreatedAt(name)
		if !ok || now.Sub(created) < testDatabaseStaleAfter {
			continue
		}
		_, err = conn.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize())
		if err != nil && !isTestDatabaseInUse(err) {
			return err
		}
	}

	return nil
}

func isTestDatabaseInUse(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == testDatabaseInUse
}

func testDatabaseCreatedAt(name string) (created time.Time, ok bool) {
	rest, found := strings.CutPrefix(name, testDatabasePrefix)
	if !found {
		return created, false
	}

	seconds, _, found := strings.Cut(rest, "_")
	if !found {
		return created, false
	}

	unix, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil {
		return created, false
	}

	return time.Unix(unix, 0), true
}

func testDatabaseConnection(admin string, database string) (string, error) {
	u, err := url.Parse(admin)
	if err != nil {
		return "", err
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", fmt.Errorf("HUP_TEST_DATABASE has to be a postgres:// URL")
	}
	u.Path = "/" + database

	return u.String(), nil
}
