package held

import (
	"strings"

	"xn--gckvb8fzb.com/glides/services/repositories/common"
)

func Hidden(base string, qo common.QueryOptions, table string) string {
	if qo.WithSpammed {
		return base
	}
	column := "held_at"
	if table != "" {
		column = table + ".held_at"
	}
	if hasTopLevelWhere(base) {
		return base + " AND " + column + " IS NULL"
	}
	return base + " WHERE " + column + " IS NULL"
}

func hasTopLevelWhere(query string) bool {
	depth := 0
	var quote byte

	for i := 0; i < len(query); i++ {
		c := query[i]

		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}

		switch c {
		case '\'', '"':
			quote = c
		case '(':
			depth++
		case ')':
			depth--
		}

		if depth != 0 || i+5 > len(query) || !strings.EqualFold(query[i:i+5], "WHERE") {
			continue
		}
		if i > 0 && isIdentifierByte(query[i-1]) {
			continue
		}
		if i+5 < len(query) && isIdentifierByte(query[i+5]) {
			continue
		}

		return true
	}

	return false
}

func isIdentifierByte(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}
