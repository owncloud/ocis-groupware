// Package sqlquery holds the small pieces the database readers of package
// migrate share: expanding table names and placeholders, checking a table
// prefix and reading Unix timestamps.
package sqlquery

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var prefixPattern = regexp.MustCompile(`^[A-Za-z0-9_]*$`)

// ValidPrefix says whether p can go into a query as a table prefix: only
// letters, digits and underscores.
func ValidPrefix(p string) bool { return prefixPattern.MatchString(p) }

// Expand replaces {name} with the prefixed table name and, when numbered is
// set, each ? with the numbered placeholders PostgreSQL uses ($1, $2, ...).
func Expand(query, prefix string, numbered bool) string {
	for {
		i := strings.IndexByte(query, '{')
		if i < 0 {
			break
		}
		j := strings.IndexByte(query[i:], '}')
		query = query[:i] + prefix + query[i+1:i+j] + query[i+j+1:]
	}
	if numbered {
		var b strings.Builder
		n := 0
		for _, c := range query {
			if c == '?' {
				n++
				fmt.Fprintf(&b, "$%d", n)
				continue
			}
			b.WriteRune(c)
		}
		query = b.String()
	}
	return query
}

// UnixTime converts a Unix timestamp column. NULL, zero and negative values
// are the zero time.
func UnixTime(v sql.NullInt64) time.Time {
	if !v.Valid || v.Int64 <= 0 {
		return time.Time{}
	}
	return time.Unix(v.Int64, 0).UTC()
}
