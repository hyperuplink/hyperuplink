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
	logicsession "xn--gckvb8fzb.com/hyperuplink/logic/root/session"
)

const confirmationMigration = "1765300000_confirmation.up.sql"

func migratedTo(t *testing.T, before string) (context.Context, *pgx.Conn, func(string)) {
	t.Helper()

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
	t.Cleanup(cancel)
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })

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
		if strings.HasSuffix(file, before) {
			break
		}
		exec(file)
	}

	return ctx, conn, exec
}

func TestConfirmationMigrationUpgradesAReleasedBoard(t *testing.T) {
	ctx, conn, exec := migratedTo(t, confirmationMigration)
	var err error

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

func TestUsernameMigrationRenamesWhatTheRulesForbid(t *testing.T) {
	const usernameMigration = "1765320000_usernames.up.sql"
	ctx, conn, exec := migratedTo(t, usernameMigration)

	for _, row := range []struct {
		id, username, age string
		deleted           bool
	}{
		{"", "Sysop", "10 days", false},
		{"", "sysop", "20 days", true},
		{"", "a b<c>", "5 days", false},
		{"", "_lead", "4 days", false},
		{"", "valid.name", "3 days", false},
		{"11111111-2222-3333-4444-555555555555", "x y", "2 days", false},
		{"", "xy-11111111", "1 day", false},
	} {
		deletedAt := "NULL"
		if row.deleted {
			deletedAt = "now()"
		}
		id := "uuid_generate_v4()"
		if row.id != "" {
			id = "'" + row.id + "'::uuid"
		}
		if _, err := conn.Exec(ctx, `INSERT INTO users (id, username, role, password, email, created_at, deleted_at)
			VALUES (`+id+`, $1, 'user', 'x', $3, now() - $2::interval, `+deletedAt+`)`,
			row.username, row.age, strings.ToLower(strings.ReplaceAll(row.username, " ", ""))+"@example.org"); err != nil {
			t.Fatalf("insert %s: %v", row.username, err)
		}
	}

	exec("migrations/" + usernameMigration)

	names := map[string]string{}
	rows, err := conn.Query(ctx, `SELECT u.username, COALESCE(r.old_username, '')
		FROM users u LEFT JOIN renamed_usernames r ON r.user_id = u.id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var current, old string
		if err = rows.Scan(&current, &old); err != nil {
			t.Fatal(err)
		}
		if old == "" {
			old = current
		}
		names[old] = current
	}
	rows.Close()

	if names["Sysop"] != "Sysop" || names["valid.name"] != "valid.name" || names["xy-11111111"] != "xy-11111111" {
		t.Errorf("a valid live name was renamed: %v", names)
	}
	for _, old := range []string{"sysop", "a b<c>", "_lead", "x y"} {
		renamed := names[old]
		if renamed == old || !logicsession.ValidUsername(renamed) {
			t.Errorf("%q became %q, want a valid new name", old, renamed)
		}
	}

	if _, err = conn.Exec(ctx, `INSERT INTO users (username, role, password, email) VALUES ('SYSOP', 'user', 'x', 'other@example.org')`); err == nil {
		t.Error("the index lets a name in another case in")
	}
}

func TestAccountRecoveryMigrationKeepsPendingJIDs(t *testing.T) {
	const recoveryMigration = "1765380000_account_recovery.up.sql"
	ctx, conn, exec := migratedTo(t, recoveryMigration)

	for _, row := range []struct {
		username, email, pending string
		jid                      bool
	}{
		{"pendingjid", "", "pendingjid@xmpp.example", true},
		{"pendingmail", "", "pendingmail@example.org", false},
		{"confirmedjid", "confirmedjid@xmpp.example", "", true},
	} {
		if _, err := conn.Exec(ctx, `INSERT INTO users (username, role, password, email, email_unconfirmed, email_is_jid)
			VALUES ($1, 'user', 'x', $2, $3, $4)`, row.username, row.email, row.pending, row.jid); err != nil {
			t.Fatalf("insert %s: %v", row.username, err)
		}
	}

	exec("migrations/" + recoveryMigration)

	got := map[string]bool{}
	rows, err := conn.Query(ctx, `SELECT username, email_unconfirmed_is_jid FROM users`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var name string
		var jid bool
		if err = rows.Scan(&name, &jid); err != nil {
			t.Fatal(err)
		}
		got[name] = jid
	}
	rows.Close()

	if !got["pendingjid"] || got["pendingmail"] || got["confirmedjid"] {
		t.Errorf("email_unconfirmed_is_jid after the migration = %v", got)
	}
}
