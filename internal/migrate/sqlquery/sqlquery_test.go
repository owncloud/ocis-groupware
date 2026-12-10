package sqlquery

import (
	"database/sql"
	"testing"
	"time"
)

func TestExpand(t *testing.T) {
	q := `SELECT a FROM {users} u JOIN {accounts} a ON a.uid = u.uid WHERE u.uid = ? AND a.x = ?`
	if got, want := Expand(q, "oc_", false), `SELECT a FROM oc_users u JOIN oc_accounts a ON a.uid = u.uid WHERE u.uid = ? AND a.x = ?`; got != want {
		t.Errorf("Expand = %q, want %q", got, want)
	}
	if got, want := Expand(q, "", true), `SELECT a FROM users u JOIN accounts a ON a.uid = u.uid WHERE u.uid = $1 AND a.x = $2`; got != want {
		t.Errorf("Expand numbered = %q, want %q", got, want)
	}
}

func TestValidPrefix(t *testing.T) {
	for p, want := range map[string]bool{"": true, "oc_": true, "Nc2_": true, "oc_; DROP": false, "a-b": false, "`": false} {
		if ValidPrefix(p) != want {
			t.Errorf("ValidPrefix(%q) = %v", p, !want)
		}
	}
}

func TestUnixTime(t *testing.T) {
	if !UnixTime(sql.NullInt64{}).IsZero() || !UnixTime(sql.NullInt64{Valid: true}).IsZero() || !UnixTime(sql.NullInt64{Int64: -1, Valid: true}).IsZero() {
		t.Error("NULL, zero or negative is not the zero time")
	}
	if got := UnixTime(sql.NullInt64{Int64: 1796914610, Valid: true}); !got.Equal(time.Unix(1796914610, 0)) || got.Location() != time.UTC {
		t.Errorf("UnixTime = %v", got)
	}
}
