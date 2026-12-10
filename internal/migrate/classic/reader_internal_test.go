package classic

import (
	"testing"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

func TestOpenRejectsUnknownPrefix(t *testing.T) {
	if _, err := NewReader(nil, MySQL, WithTablePrefix("oc_; DROP")); err == nil {
		t.Fatal("a table prefix with SQL in it was accepted")
	}
}

func TestAccessFromClassic(t *testing.T) {
	for in, want := range map[int]source.Access{2: source.ReadWrite, 3: source.ReadOnly, 4: source.ReadOnly} {
		if got := accessFromClassic(in); got != want {
			t.Errorf("accessFromClassic(%d) = %v, want %v", in, got, want)
		}
	}
}
