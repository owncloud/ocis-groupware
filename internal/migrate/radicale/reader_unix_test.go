//go:build unix

package radicale

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

func TestFifoIsNoItem(t *testing.T) {
	dir := storage(t)
	if err := syscall.Mkfifo(filepath.Join(dir, "collection-root/bob/personal/pipe"), 0o644); err != nil {
		t.Skipf("no fifos: %v", err)
	}
	if _, ok := collectObjects(t, open(t, dir), "bob/personal")["pipe"]; ok {
		t.Error("a fifo was read as an item")
	}
}

// denied lets a path be entered but not listed or read, for the rest of the test, and skips the test
// where that has no effect (running as root, or a file system without modes).
func denied(t *testing.T, p string) {
	t.Helper()
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, 0o100); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, info.Mode()) })
	if f, err := os.Open(p); err == nil {
		_ = f.Close()
		t.Skip("permissions are not enforced here")
	}
}

func TestUnreadableStorageIsAnError(t *testing.T) {
	for _, rel := range []string{
		"collection-root",                           // the list of users
		"collection-root/bob",                       // the collections of a user
		"collection-root/bob/personal",              // the items of a calendar (its props stay readable)
		"collection-root/alice/contacts",            // the items of an address book
		"collection-root/GROUPS",                    // the list of groups
		"collection-root/GROUPS/c3RhZmY=",           // the collections of a group
		"collection-db/sharing.csv",                 // the sharing database
		"collection-root/alice/contacts/card-1.vcf", // an item: only the read fails
	} {
		dir := storage(t)
		denied(t, filepath.Join(dir, filepath.FromSlash(rel)))
		r, err := Open(dir)
		if strings.HasSuffix(rel, ".vcf") {
			if err != nil {
				t.Fatalf("%s: %v", rel, err)
			}
			if err := r.Cards(ctx, "alice/contacts", func(source.Card) error { return nil }); err == nil {
				t.Errorf("%s: unreadable item read", rel)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s: opened", rel)
		}
	}
}

func TestPermissionDeniedPropsSkipped(t *testing.T) {
	dir := storage(t)
	denied(t, filepath.Join(dir, "collection-root/bob/personal/.Radicale.props"))
	if got := skipsOf(t, open(t, dir), skipProps); len(got) != 1 || got[0].Name != "personal" {
		t.Errorf("skipped = %+v", got)
	}
}

func TestUnreadableFilesDatabaseIsAnError(t *testing.T) {
	for _, rel := range []string{"collection-db/files/map", "collection-db/files/map/%2Fbob%2Fwork-from-alice%2F"} {
		dir := withFilesDB(t)
		denied(t, filepath.Join(dir, filepath.FromSlash(rel)))
		if _, err := Open(dir); err == nil {
			t.Errorf("%s: opened", rel)
		}
	}
}

func TestUnreadableTokenFileErrorDoesNotQuoteTheToken(t *testing.T) {
	dir := withFilesDB(t)
	tokens := filepath.Join(dir, "collection-db/files/token")
	entries, err := os.ReadDir(tokens)
	if err != nil || len(entries) == 0 {
		t.Fatalf("token folder: %v", err)
	}
	name := entries[0].Name()
	denied(t, filepath.Join(tokens, name))
	_, err = Open(dir)
	if err == nil {
		t.Fatal("opened")
	}
	if strings.Contains(err.Error(), strings.TrimSuffix(strings.TrimPrefix(name, "%2F.token%2Fv1%2F"), "%2F")) {
		t.Errorf("err = %v quotes the token", err)
	}
}
