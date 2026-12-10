package principals

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestRecordMigration(t *testing.T) {
	f := newFixture(t)
	r := f.open(t, nil)
	ctx := context.Background()
	if err := r.RecordMigration(ctx, "migrated-1", "nextcloud", "alice"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown owner: %v", err)
	}
	if _, _, err := r.Import(ctx, "migrated-1", "alice", "Alice", testIdentity("1")); err != nil {
		t.Fatal(err)
	}
	if login, err := r.MigratedFrom("migrated-1", "nextcloud"); err != nil || login != "" {
		t.Fatalf("before: %q, %v", login, err)
	}
	for _, step := range []struct{ source, login string }{
		{"nextcloud", "alice"},
		{"nextcloud", "alice"}, // again: nothing changes
		{"classic", "asmith"},  // another source has its own entry
	} {
		if err := r.RecordMigration(ctx, "migrated-1", step.source, step.login); err != nil {
			t.Fatalf("%s %s: %v", step.source, step.login, err)
		}
	}
	err := r.RecordMigration(ctx, "migrated-1", "nextcloud", "mallory")
	if !errors.Is(err, ErrMigratedFromOther) || !strings.Contains(err.Error(), `"alice"`) {
		t.Fatalf("another login: %v", err)
	}

	// The entries survive a restart, a bind and a sign-in.
	r = f.open(t, nil)
	if _, _, err := r.Bind(ctx, "1", "sub-1"); err != nil {
		t.Fatal(err)
	}
	mustProvision(t, r, "sub-1", "alice2", "Alice Again")
	r = f.open(t, nil)
	for source, want := range map[string]string{"nextcloud": "alice", "classic": "asmith"} {
		if login, err := r.MigratedFrom("migrated-1", source); err != nil || login != want {
			t.Fatalf("%s: %q, %v, want %q", source, login, err, want)
		}
	}
	if rec := readRecordFile(t, f, "migrated-1"); rec.MigratedFrom["nextcloud"] != "alice" {
		t.Fatalf("file = %+v", rec)
	}
}

// A principal file written before the field existed loads with no entries.
func TestRecordWithoutMigratedFromLoads(t *testing.T) {
	f := newFixture(t)
	r := f.open(t, nil)
	if _, _, err := r.Import(context.Background(), "migrated-1", "alice", "Alice", testIdentity("1")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(f.principalFile("migrated-1"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "migrated_from") {
		t.Fatalf("an empty field is written: %s", data)
	}
	r = f.open(t, nil)
	if login, err := r.MigratedFrom("migrated-1", "classic"); err != nil || login != "" {
		t.Fatalf("MigratedFrom = %q, %v", login, err)
	}
	if _, err := r.MigratedFrom("nobody", "classic"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown owner: %v", err)
	}
}
