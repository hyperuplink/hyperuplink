package main

import (
	"slices"
	"testing"

	"xn--gckvb8fzb.com/glides/services/database"
)

func TestUsersTriggersCoverEveryColumnTheViewsRead(t *testing.T) {
	h := apiTest(t)

	for _, view := range []string{"vtopics", "vreplies"} {
		read, err := database.Values[string](h.ctx, database.From(h.rt), `SELECT DISTINCT a.attname::text
			FROM pg_depend d
			JOIN pg_rewrite r ON r.oid = d.objid
			JOIN pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
			WHERE d.classid = 'pg_rewrite'::regclass
			  AND r.ev_class = $1::regclass
			  AND d.refobjid = 'users'::regclass
			  AND d.refobjsubid > 0
			ORDER BY 1`, view)
		if err != nil {
			t.Fatal(err)
		}

		fired, err := database.Values[string](h.ctx, database.From(h.rt), `SELECT a.attname::text
			FROM pg_trigger tr
			CROSS JOIN LATERAL unnest(tr.tgattr::int2[]) AS k(attnum)
			JOIN pg_attribute a ON a.attrelid = tr.tgrelid AND a.attnum = k.attnum
			WHERE tr.tgrelid = 'users'::regclass AND tr.tgname = $1
			ORDER BY 1`, "refresh_"+view)
		if err != nil {
			t.Fatal(err)
		}

		if len(read) < 3 || len(fired) == 0 {
			t.Fatalf("%s reads %v from users and its trigger fires on %v", view, read, fired)
		}
		for _, column := range read {
			if column == "id" || column == "created_at" {
				continue
			}
			if !slices.Contains(fired, column) {
				t.Errorf("%s reads users.%s, which its refresh trigger on users doesn't list", view, column)
			}
		}
	}
}
