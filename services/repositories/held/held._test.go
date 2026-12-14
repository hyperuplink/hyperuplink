package held

import (
	"testing"

	"xn--gckvb8fzb.com/glides/services/repositories/common"
)

func TestHidden(t *testing.T) {
	for _, c := range []struct {
		base, table string
		qo          common.QueryOptions
		want        string
	}{
		{"SELECT * FROM vtopics", "", common.QueryOptions{}, "SELECT * FROM vtopics WHERE held_at IS NULL"},
		{"SELECT * FROM vtopics WHERE id = $1", "", common.QueryOptions{}, "SELECT * FROM vtopics WHERE id = $1 AND held_at IS NULL"},
		{"SELECT (SELECT 1 FROM x WHERE y) FROM vtopics t", "t", common.QueryOptions{}, "SELECT (SELECT 1 FROM x WHERE y) FROM vtopics t WHERE t.held_at IS NULL"},
		{"SELECT * FROM vtopics", "", common.QueryOptions{WithSpammed: true}, "SELECT * FROM vtopics"},
	} {
		if got := Hidden(c.base, c.qo, c.table); got != c.want {
			t.Errorf("Hidden(%q) = %q, want %q", c.base, got, c.want)
		}
	}
}
