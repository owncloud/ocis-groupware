package radicale

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

var ctx = context.Background()

// copyTree copies a testdata tree into a fresh temporary directory so a test
// can change it freely.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
}

func storage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	copyTree(t, "testdata/storage", dir)
	return dir
}

func write(t *testing.T, dir, rel, data string) string {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func open(t *testing.T, dir string, opts ...Option) *Reader {
	t.Helper()
	r, err := Open(dir, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func skips(t *testing.T, r *Reader) []source.Skipped {
	t.Helper()
	s, err := r.Skipped(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// skipsOf returns the skipped entries of one kind.
func skipsOf(t *testing.T, r *Reader, what string) []source.Skipped {
	t.Helper()
	var out []source.Skipped
	for _, s := range skips(t, r) {
		if s.What == what {
			out = append(out, s)
		}
	}
	return out
}

func shares(t *testing.T, r *Reader) []source.Share {
	t.Helper()
	s, err := r.Shares(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func readFile(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestName(t *testing.T) {
	if got := open(t, storage(t)).Name(); got != "Radicale" {
		t.Errorf("Name() = %q", got)
	}
}

func TestOpenRequiresCollectionRoot(t *testing.T) {
	if _, err := Open(t.TempDir()); err == nil || !strings.Contains(err.Error(), "collection-root") {
		t.Errorf("err = %v, want one naming collection-root", err)
	}
	if _, err := Open(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("a missing folder opened")
	}
}

func TestAppTokensNone(t *testing.T) {
	tok, err := open(t, storage(t)).AppTokens(ctx)
	if err != nil || tok != nil {
		t.Errorf("AppTokens = %v, %v", tok, err)
	}
}

func TestUsersAreTopLevelFolders(t *testing.T) {
	users, err := open(t, storage(t)).Users(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, u := range users {
		if !u.Enabled || u.DisplayName != u.ID {
			t.Errorf("user %+v", u)
		}
		ids = append(ids, u.ID)
	}
	slices.Sort(ids)
	if want := []string{"alice", "bob", "carol"}; !slices.Equal(ids, want) {
		t.Errorf("users = %v, want %v (GROUPS and .Radicale files are not users)", ids, want)
	}
}

func TestCollectionsFromProps(t *testing.T) {
	r := open(t, storage(t))
	cals, err := r.Calendars(ctx)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]source.Calendar{}
	for _, c := range cals {
		by[c.ID] = c
	}
	work, ok := by["alice/cal-work"]
	if !ok {
		t.Fatalf("calendars = %+v", cals)
	}
	want := source.Calendar{
		ID: "alice/cal-work", Owner: source.Principal{Kind: source.PrincipalUser, Name: "alice"}, URI: "cal-work",
		DisplayName: "Work", Description: "Team events", Color: "#112233FF", Order: 3, Components: []string{"VEVENT", "VTODO"},
	}
	if !equalCalendar(work, want) {
		t.Errorf("calendar = %+v, want %+v", work, want)
	}
	if len(cals) != 3 {
		t.Errorf("%d calendars, want 3 (alice/cal-work, alice/Q3..., bob/personal)", len(cals))
	}
	if _, ok := by["bob/personal"]; !ok {
		t.Error("bob/personal missing")
	}

	books, err := r.AddressBooks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 1 {
		t.Fatalf("books = %+v", books)
	}
	b := books[0]
	if b.ID != "alice/contacts" || b.URI != "contacts" || b.DisplayName != "People" || b.Description != "Friends" || b.Owner.Name != "alice" || b.Owner.Kind != source.PrincipalUser {
		t.Errorf("book = %+v", b)
	}
}

func equalCalendar(a, b source.Calendar) bool {
	return a.ID == b.ID && a.Owner == b.Owner && a.URI == b.URI && a.DisplayName == b.DisplayName &&
		a.Description == b.Description && a.Color == b.Color && a.Order == b.Order && slices.Equal(a.Components, b.Components)
}

func TestSubscriptions(t *testing.T) {
	subs, err := open(t, storage(t)).Subscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := source.Subscription{Owner: source.Principal{Kind: source.PrincipalUser, Name: "alice"}, URI: "feed", Source: "https://example.org/holidays.ics", DisplayName: "Holidays"}
	if len(subs) != 1 || subs[0] != want {
		t.Errorf("subs = %+v, want %+v", subs, want)
	}
}

func collectObjects(t *testing.T, r *Reader, id string) map[string]source.Object {
	t.Helper()
	got := map[string]source.Object{}
	err := r.CalendarObjects(ctx, id, func(o source.Object) error {
		got[o.URI] = o
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestItemsSkipInternalFiles(t *testing.T) {
	got := collectObjects(t, open(t, storage(t)), "alice/cal-work")
	var names []string
	for n := range got {
		names = append(names, n)
	}
	slices.Sort(names)
	// .Radicale.cache (folder), .Radicale.lock, .Radicale.tmp-abc123, .Radicale.props and the nested folder are not items.
	if want := []string{"event-1.ics", "odd.ics"}; !slices.Equal(names, want) {
		t.Errorf("items = %v, want %v", names, want)
	}
}

func TestItemBytesUnchanged(t *testing.T) {
	r := open(t, storage(t))
	got := collectObjects(t, r, "alice/cal-work")
	want, err := os.ReadFile("testdata/storage/collection-root/alice/cal-work/odd.ics")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(want, []byte("\r\n")) || !bytes.Contains(want, []byte{0xe9}) || bytes.HasSuffix(want, []byte("\n")) {
		t.Fatal("fixture lost its CRLF, non-UTF-8 byte or missing final newline")
	}
	o := got["odd.ics"]
	if !bytes.Equal(o.Data, want) || o.Size != int64(len(want)) {
		t.Errorf("data changed: %q (size %d)", o.Data, o.Size)
	}

	var card source.Card
	if err := r.Cards(ctx, "alice/contacts", func(c source.Card) error { card = c; return nil }); err != nil {
		t.Fatal(err)
	}
	wantCard, _ := os.ReadFile("testdata/storage/collection-root/alice/contacts/card-1.vcf")
	if card.URI != "card-1.vcf" || !bytes.Equal(card.Data, wantCard) || card.Size != int64(len(wantCard)) {
		t.Errorf("card = %+v", card)
	}
}

func TestLargeItemStreams(t *testing.T) {
	dir := storage(t)
	big := bytes.Repeat([]byte("X-FILLER:0123456789abcdef0123456789abcdef\r\n"), 500_000) // about 21 MB
	data := append([]byte("BEGIN:VCALENDAR\r\n"), big...)
	data = append(data, []byte("END:VCALENDAR\r\n")...)
	p := filepath.Join(dir, "collection-root/bob/personal/big.ics")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	r := open(t, dir)
	calls := 0
	err := r.CalendarObjects(ctx, "bob/personal", func(o source.Object) error {
		calls++
		if o.URI == "big.ics" && (!bytes.Equal(o.Data, data) || o.Size != int64(len(data))) {
			t.Error("large item changed")
		}
		return nil
	})
	if err != nil || calls != 2 {
		t.Errorf("calls = %d, err = %v", calls, err)
	}
}

func TestObjectCallbackErrorStops(t *testing.T) {
	r := open(t, storage(t))
	stop := os.ErrClosed
	calls := 0
	err := r.CalendarObjects(ctx, "alice/cal-work", func(source.Object) error { calls++; return stop })
	if err != stop && !strings.Contains(err.Error(), stop.Error()) || calls != 1 {
		t.Errorf("calls = %d, err = %v", calls, err)
	}
	err = r.Cards(ctx, "alice/contacts", func(source.Card) error { return stop })
	if err == nil {
		t.Error("card callback error lost")
	}
}

func TestUnknownCollectionID(t *testing.T) {
	r := open(t, storage(t))
	if err := r.CalendarObjects(ctx, "alice/nope", func(source.Object) error { return nil }); err == nil {
		t.Error("unknown calendar id accepted")
	}
	if err := r.Cards(ctx, "alice/cal-work", func(source.Card) error { return nil }); err == nil {
		t.Error("a calendar id was accepted as address book")
	}
}

func TestCanceledContext(t *testing.T) {
	r := open(t, storage(t))
	c, cancel := context.WithCancel(ctx)
	cancel()
	if err := r.CalendarObjects(c, "alice/cal-work", func(source.Object) error { return nil }); err == nil {
		t.Error("canceled context ignored")
	}
}

func TestUnusualFolderNames(t *testing.T) {
	r := open(t, storage(t))
	cals, _ := r.Calendars(ctx)
	var odd source.Calendar
	for _, c := range cals {
		if c.DisplayName == "Odd name" {
			odd = c
		}
	}
	const name = "Q3 plan & more %20 ü"
	if odd.URI != name || odd.ID != "alice/"+name {
		t.Fatalf("calendar = %+v", odd)
	}
	got := collectObjects(t, r, odd.ID)
	if _, ok := got["x y.ics"]; !ok || len(got) != 1 {
		t.Errorf("items = %v", got)
	}
}

func TestGroupCollectionsSkipped(t *testing.T) {
	r := open(t, storage(t))
	got := skipsOf(t, r, "group collection")
	if len(got) != 1 || got[0].Owner != "staff" || got[0].Name != "team-cal" {
		t.Errorf("skipped = %+v", got)
	}
	cals, _ := r.Calendars(ctx)
	for _, c := range cals {
		if c.Owner.Name == "staff" || strings.HasPrefix(c.ID, "GROUPS") {
			t.Errorf("group calendar listed: %+v", c)
		}
	}
}

func TestGroupsFolderConfigurable(t *testing.T) {
	dir := storage(t)
	if err := os.Rename(filepath.Join(dir, "collection-root/GROUPS"), filepath.Join(dir, "collection-root/teams")); err != nil {
		t.Fatal(err)
	}
	r := open(t, dir, WithGroupsFolder("teams"))
	users, _ := r.Users(ctx)
	if len(users) != 3 {
		t.Errorf("users = %+v", users)
	}
	if got := skipsOf(t, r, "group collection"); len(got) != 1 {
		t.Errorf("skipped = %+v", got)
	}
}

func TestGroupFolderNameThatIsNotBase64(t *testing.T) {
	dir := storage(t)
	write(t, dir, "collection-root/GROUPS/not base64!/cal/.Radicale.props", `{"tag":"VCALENDAR"}`)
	got := skipsOf(t, open(t, dir), "group collection")
	if len(got) != 2 || !slices.ContainsFunc(got, func(s source.Skipped) bool { return s.Owner == "not base64!" }) {
		t.Errorf("skipped = %+v", got)
	}
}

func TestNestedCollectionsSkipped(t *testing.T) {
	r := open(t, storage(t))
	got := skipsOf(t, r, "nested collection")
	if len(got) != 1 || got[0].Owner != "alice" || got[0].Name != "cal-work/nested" {
		t.Errorf("skipped = %+v", got)
	}
	cals, _ := r.Calendars(ctx)
	for _, c := range cals {
		if strings.Contains(c.ID, "nested") {
			t.Errorf("nested calendar listed: %+v", c)
		}
	}
}

func TestFolderWithoutCollectionTagSkipped(t *testing.T) {
	got := skipsOf(t, open(t, storage(t)), "folder that is not a calendar or address book")
	if len(got) != 1 || got[0].Owner != "alice" || got[0].Name != "stray" {
		t.Errorf("skipped = %+v", got)
	}
}

func TestUnreadablePropsSkipped(t *testing.T) {
	dir := storage(t)
	write(t, dir, "collection-root/bob/broken/.Radicale.props", `{not json`)
	write(t, dir, "collection-root/bob/typed/.Radicale.props", `{"tag":"VCALENDAR","D:displayname":5}`)
	write(t, dir, "collection-root/bob/oldtag/.Radicale.props", `{"tag":"VJOURNAL"}`)
	got := skipsOf(t, open(t, dir), "collection with unreadable properties")
	names := []string{}
	for _, s := range got {
		names = append(names, s.Name)
		if s.Owner != "bob" || s.Detail == "" {
			t.Errorf("skipped = %+v", s)
		}
	}
	slices.Sort(names)
	if want := []string{"broken", "oldtag", "typed"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
}

func TestNullPropertyIsIgnored(t *testing.T) {
	dir := storage(t)
	write(t, dir, "collection-root/bob/personal/.Radicale.props", `{"tag":"VCALENDAR","D:displayname":null}`)
	r := open(t, dir)
	cals, _ := r.Calendars(ctx)
	if !slices.ContainsFunc(cals, func(c source.Calendar) bool { return c.ID == "bob/personal" && c.DisplayName == "" }) {
		t.Errorf("calendars = %+v", cals)
	}
	if got := skipsOf(t, r, skipProps); len(got) != 0 {
		t.Errorf("skipped = %+v", got)
	}
}

func TestUnparsableOrderIsIgnored(t *testing.T) {
	dir := storage(t)
	write(t, dir, "collection-root/bob/personal/.Radicale.props", `{"tag":"VCALENDAR","ICAL:calendar-order":"first"}`)
	cals, _ := open(t, dir).Calendars(ctx)
	for _, c := range cals {
		if c.ID == "bob/personal" && c.Order != 0 {
			t.Errorf("order = %d", c.Order)
		}
	}
}

func TestSymlinkOutsideStorageSkipped(t *testing.T) {
	dir := storage(t)
	outside := t.TempDir()
	write(t, outside, "secret.ics", "BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n")
	write(t, outside, "coll/.Radicale.props", `{"tag":"VCALENDAR"}`)
	write(t, outside, "user/cal/.Radicale.props", `{"tag":"VCALENDAR"}`)
	root := filepath.Join(dir, "collection-root")
	for link, target := range map[string]string{
		"alice/cal-work/leak.ics": filepath.Join(outside, "secret.ics"), // item
		"alice/linked":            filepath.Join(outside, "coll"),       // collection
		"mallory":                 filepath.Join(outside, "user"),       // user folder
		"alice/dangling":          filepath.Join(outside, "gone"),       // target missing
		"GROUPS/leak":             filepath.Join(outside, "coll"),       // in the groups folder
		"GROUPS/c3RhZmY=/leak":    filepath.Join(outside, "coll"),       // in a group
	} {
		if err := os.Symlink(target, filepath.Join(root, filepath.FromSlash(link))); err != nil {
			t.Skipf("no symlinks: %v", err)
		}
	}
	r := open(t, dir)
	got := skipsOf(t, r, "link that leaves the storage folder")
	var names []string
	for _, s := range got {
		names = append(names, s.Owner+"/"+s.Name)
		if s.Detail == "" {
			t.Errorf("no detail: %+v", s)
		}
	}
	slices.Sort(names)
	// A linked user folder is listed under its own name, so a run for another
	// user leaves it out.
	if want := []string{"/leak", "alice/cal-work/leak.ics", "alice/dangling", "alice/linked", "mallory/", "staff/leak"}; !slices.Equal(names, want) {
		t.Errorf("skipped = %v, want %v", names, want)
	}
	if _, ok := collectObjects(t, r, "alice/cal-work")["leak.ics"]; ok {
		t.Error("item outside the storage folder was read")
	}
	users, _ := r.Users(ctx)
	for _, u := range users {
		if u.ID == "mallory" {
			t.Error("user folder outside the storage folder was listed")
		}
	}
}

// A .Radicale.props that is a link is read only when its target is inside the
// storage folder; otherwise the collection is skipped.
func TestPropsLinkOutsideStorageSkipped(t *testing.T) {
	dir := storage(t)
	outside := write(t, t.TempDir(), "props", `{"tag":"VCALENDAR","D:displayname":"Leaked"}`)
	root := filepath.Join(dir, "collection-root")
	for link, target := range map[string]string{
		"bob/sneaky/.Radicale.props":             outside,
		"bob/inside/.Radicale.props":             filepath.Join(root, "bob/personal/.Radicale.props"),
		"bob/dangling/.Radicale.props":           filepath.Join(root, "bob/gone"),
		"GROUPS/c3RhZmY=/sneaky/.Radicale.props": outside,
	} {
		p := filepath.Join(root, filepath.FromSlash(link))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, p); err != nil {
			t.Skipf("no symlinks: %v", err)
		}
	}
	r := open(t, dir)
	var names []string
	for _, s := range skipsOf(t, r, skipProps) {
		names = append(names, s.Owner+"/"+s.Name)
		if s.Detail == "" || strings.Contains(s.Detail, outside) {
			t.Errorf("skipped = %+v", s)
		}
	}
	slices.Sort(names)
	if want := []string{"bob/dangling", "bob/sneaky", "staff/sneaky"}; !slices.Equal(names, want) {
		t.Errorf("skipped = %v, want %v", names, want)
	}
	cals, _ := r.Calendars(ctx)
	for _, c := range cals {
		if c.DisplayName == "Leaked" || c.ID == "bob/sneaky" {
			t.Errorf("properties outside the storage folder were read: %+v", c)
		}
	}
	if !slices.ContainsFunc(cals, func(c source.Calendar) bool { return c.ID == "bob/inside" }) {
		t.Errorf("a props link inside the storage folder was not followed: %+v", cals)
	}
	if got := skipsOf(t, r, skipGroup); slices.ContainsFunc(got, func(s source.Skipped) bool { return s.Name == "sneaky" }) {
		t.Errorf("the group collection's linked properties were read: %+v", got)
	}
}

func TestSymlinkInsideStorageFollowed(t *testing.T) {
	dir := storage(t)
	root := filepath.Join(dir, "collection-root")
	if err := os.Symlink(filepath.Join(root, "bob/personal"), filepath.Join(root, "bob/alias")); err != nil {
		t.Skipf("no symlinks: %v", err)
	}
	cals, _ := open(t, dir).Calendars(ctx)
	if !slices.ContainsFunc(cals, func(c source.Calendar) bool { return c.ID == "bob/alias" }) {
		t.Errorf("calendars = %+v", cals)
	}
}

func TestRightsNote(t *testing.T) {
	got := skipsOf(t, open(t, storage(t)), "rights rules")
	if len(got) != 1 || !strings.Contains(got[0].Detail, "recreate") {
		t.Errorf("skipped = %+v", got)
	}
	if last := skips(t, open(t, storage(t))); last[len(last)-1].What != "rights rules" {
		t.Error("the rights note should come last")
	}
}

func fileMtimes(t *testing.T, dir string) map[string]time.Time {
	t.Helper()
	m := map[string]time.Time{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		m[p] = info.ModTime()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestReaderNeverWrites(t *testing.T) {
	// The csv database lives in the storage folder, the files database is a second tree.
	for name, dir := range map[string]string{"csv": storage(t), "files": withFilesDB(t)} {
		// Age every file so a write would show.
		old := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
		_ = filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
			if err == nil {
				_ = os.Chtimes(p, old, old)
			}
			return nil
		})
		before := fileMtimes(t, dir)
		r := open(t, dir)
		_, _ = r.Users(ctx)
		_, _ = r.Shares(ctx)
		_, _ = r.Skipped(ctx)
		for _, c := range []string{"alice/cal-work", "bob/personal"} {
			_ = r.CalendarObjects(ctx, c, func(source.Object) error { return nil })
		}
		_ = r.Cards(ctx, "alice/contacts", func(source.Card) error { return nil })
		if after := fileMtimes(t, dir); !mapsEqual(before, after) {
			t.Errorf("%s: the storage folder changed", name)
		}
	}
}

func mapsEqual(a, b map[string]time.Time) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || !v.Equal(w) {
			return false
		}
	}
	return true
}

func TestUnreadableGroupCollectionPropsSkipped(t *testing.T) {
	dir := storage(t)
	write(t, dir, "collection-root/GROUPS/c3RhZmY=/broken/.Radicale.props", "{not json")
	got := skipsOf(t, open(t, dir), skipProps)
	if len(got) != 1 || got[0].Owner != "staff" || got[0].Name != "broken" || got[0].Detail == "" {
		t.Errorf("skipped = %+v", got)
	}
}

func TestItemSwappedForALinkAfterOpenIsRefused(t *testing.T) {
	dir := storage(t)
	r := open(t, dir)
	outside := write(t, t.TempDir(), "secret.ics", "BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n")
	item := filepath.Join(dir, "collection-root/bob/personal/p1.ics")
	if err := os.Remove(item); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, item); err != nil {
		t.Skipf("no symlinks: %v", err)
	}
	err := r.CalendarObjects(ctx, "bob/personal", func(o source.Object) error {
		if bytes.Contains(o.Data, []byte("VCALENDAR")) && o.URI == "p1.ics" {
			t.Error("the linked file was read")
		}
		return nil
	})
	if err == nil {
		t.Error("a swapped item was read without error")
	}
}

func TestManySmallItems(t *testing.T) {
	dir := storage(t)
	const n = 3000
	for i := 0; i < n; i++ {
		write(t, dir, fmt.Sprintf("collection-root/bob/personal/many-%04d.ics", i), "BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n")
	}
	calls := 0
	if err := open(t, dir).CalendarObjects(ctx, "bob/personal", func(source.Object) error { calls++; return nil }); err != nil {
		t.Fatal(err)
	}
	if calls != n+1 { // plus the fixture's p1.ics
		t.Errorf("calls = %d, want %d", calls, n+1)
	}
}

func TestItemDeletedAfterOpenIsAnError(t *testing.T) {
	dir := storage(t)
	r := open(t, dir)
	if err := os.Remove(filepath.Join(dir, "collection-root/bob/personal/p1.ics")); err != nil {
		t.Fatal(err)
	}
	if err := r.CalendarObjects(ctx, "bob/personal", func(source.Object) error { return nil }); err == nil {
		t.Error("a deleted item was skipped silently")
	}
}
