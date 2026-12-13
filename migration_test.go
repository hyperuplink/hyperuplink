package main

import (
	"context"
	"io/fs"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const confirmationMigration = "1765300000_confirmation.up.sql"

func TestConfirmationMigrationUpgradesAReleasedBoard(t *testing.T) {
	admin := os.Getenv("HUP_TEST_DATABASE")
	if admin == "" {
		t.Skip("set HUP_TEST_DATABASE to the PostgreSQL URL of a role that may create databases")
	}

	name, err := createTestDatabase(admin)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := dropTestDatabase(admin, name); err != nil {
			t.Errorf("drop %s: %v", name, err)
		}
	})
	dsn, err := testDatabaseConnection(admin, name)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	ups, err := fs.Glob(embedMigrations, "migrations/*.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(ups)
	exec := func(file string) {
		t.Helper()
		raw, rerr := embedMigrations.ReadFile(file)
		if rerr != nil {
			t.Fatal(rerr)
		}
		if _, eerr := conn.Exec(ctx, string(raw)); eerr != nil {
			t.Fatalf("%s: %v", file, eerr)
		}
	}
	for _, file := range ups {
		if strings.HasSuffix(file, confirmationMigration) {
			break
		}
		exec(file)
	}

	for _, row := range []struct {
		username, email, unconfirmed, role, age string
		confirmed                               bool
	}{
		{"alice", "Alice@Example.org", "", "user", "10 days", true},
		{"alice2", "alice@example.org", "", "user", "5 days", true},
		{"legacyadmin", "boss@example.org", "boss@example.org", "admin", "60 days", false},
		{"legacymember", "member@example.org", "member@example.org", "user", "40 days", false},
		{"bobold", "Bob@Example.org", "Bob@Example.org", "user", "3 days", false},
		{"bobnew", "bob@example.org", "bob@example.org", "user", "1 day", false},
	} {
		confirmedAt, token := "NULL", "ABCDEFGH"
		if row.confirmed {
			confirmedAt, token = "now() - interval '"+row.age+"'", ""
		}
		if _, err = conn.Exec(ctx, `INSERT INTO users (
			username, role, password, email, email_unconfirmed,
			email_confirmation_token, email_confirmation_sent_at, created_at, confirmed_at
		) VALUES ($1, $2, 'x', $3, $4, $6, now() - $5::interval, now() - $5::interval, `+confirmedAt+`)`,
			row.username, row.role, row.email, row.unconfirmed, row.age, token,
		); err != nil {
			t.Fatalf("insert %s: %v", row.username, err)
		}
	}

	exec("migrations/" + confirmationMigration)

	want := map[string][2]string{
		"alice":        {"Alice@Example.org", ""},
		"alice2":       {"", ""},
		"legacyadmin":  {"", "boss@example.org"},
		"legacymember": {"", "member@example.org"},
		"bobold":       {"", ""},
		"bobnew":       {"", "bob@example.org"},
	}
	rows, err := conn.Query(ctx, `SELECT username, email, email_unconfirmed, email_confirmation_token,
		email_confirmation_sent_at > (now() AT TIME ZONE 'UTC') - interval '1 minute' OR confirmed_at IS NOT NULL
		FROM users`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var username, email, unconfirmed, token string
		var fresh bool
		if err = rows.Scan(&username, &email, &unconfirmed, &token, &fresh); err != nil {
			t.Fatal(err)
		}
		if got := [2]string{email, unconfirmed}; got != want[username] {
			t.Errorf("%s: email and pending address = %q, want %q", username, got, want[username])
		}
		if token != "" {
			t.Errorf("%s keeps its plain-text token", username)
		}
		if !fresh {
			t.Errorf("%s: the pending account's clock wasn't restarted", username)
		}
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}

	for _, index := range []string{"idx_users_email", "idx_users_email_unconfirmed", "idx_users_email_confirmation_token"} {
		var exists bool
		if err = conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = $1)`, index).Scan(&exists); err != nil || !exists {
			t.Errorf("index %s is missing: %v", index, err)
		}
	}
}
