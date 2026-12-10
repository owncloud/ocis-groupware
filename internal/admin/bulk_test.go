package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/LukasHirt/groupkit/ical"
	"github.com/LukasHirt/groupkit/store"

	"github.com/owncloud/ocis-groupware/internal/objectfile"
	"github.com/owncloud/ocis-groupware/internal/ocisgraph"
	"github.com/owncloud/ocis-groupware/internal/principals"
	"github.com/owncloud/ocis-groupware/internal/sharing"
)

// fakeDirectory is the oCIS user lookup. It knows users by login and
// remembers the token it was asked with.
type fakeDirectory struct {
	users  map[string]string
	tokens []string
}

func (d *fakeDirectory) UsersByLogin(_ context.Context, token, login string) ([]ocisgraph.User, error) {
	d.tokens = append(d.tokens, token)
	if id, ok := d.users[login]; ok {
		return []ocisgraph.User{{ID: id, Username: login}}, nil
	}
	return nil, nil
}

func (d *fakeDirectory) UsersByMail(context.Context, string, string) ([]ocisgraph.User, error) {
	return nil, nil
}

func (d *fakeDirectory) GroupsByName(context.Context, string, string) ([]ocisgraph.Group, error) {
	return nil, nil
}

// bulkFixture is the admin handler with the bulk endpoints over the sharing
// view of the file store, the way the service serves it. alice and bob have
// oCIS ids.
type bulkFixture struct {
	*fixture
	view   *sharing.View
	shares *sharing.Shares
	dir    *fakeDirectory
}

func newBulkFixture(t *testing.T, opts ...Option) *bulkFixture {
	t.Helper()
	f := newFixture(t)
	ctx := context.Background()
	for owner, id := range map[string]string{"sub-1": "ocis-alice", "sub-2": "ocis-bob"} {
		if err := f.reg.SetIdentity(ctx, owner, principals.Identity{OCISID: id, At: time.Now()}); err != nil {
			t.Fatalf("SetIdentity(%q): %v", owner, err)
		}
	}
	shares, err := sharing.Open(sharing.Config{
		OwnerDir: f.fs.OwnerDir,
		Owners:   func() []string { return []string{"sub-1", "sub-2"} },
		OCISID: func(owner string) string {
			id, _ := f.reg.Identity(owner)
			return id.OCISID
		},
	})
	if err != nil {
		t.Fatalf("sharing.Open: %v", err)
	}
	view, err := sharing.NewView(sharing.ViewConfig{
		Inner:  f.fs,
		Shares: shares,
		Identity: func(owner string) (string, []string) {
			id, _ := f.reg.Identity(owner)
			return id.OCISID, nil
		},
		OwnerDir: f.fs.OwnerDir,
	})
	if err != nil {
		t.Fatalf("sharing.NewView: %v", err)
	}
	// Leave out the collections every new user gets.
	for _, owner := range []string{"sub-1", "sub-2"} {
		for _, kind := range []store.Kind{store.KindCalendar, store.KindAddressBook} {
			cols, err := f.fs.ListCollections(ctx, owner, kind)
			if err != nil {
				t.Fatalf("ListCollections: %v", err)
			}
			for _, c := range cols {
				if err := f.fs.DeleteCollection(ctx, c.Ref); err != nil {
					t.Fatalf("DeleteCollection: %v", err)
				}
			}
		}
	}
	dir := &fakeDirectory{users: map[string]string{}}
	all := append([]Option{WithBulk(Bulk{Store: view, Principals: f.reg, Directory: dir})}, opts...)
	f.handler = Handler(f.reg, nil, all...)
	return &bulkFixture{fixture: f, view: view, shares: shares, dir: dir}
}

// send sends a request with a raw body and the given headers.
func (f *bulkFixture) send(method, target string, body []byte, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func bulkURL(path string, q map[string]string) string {
	v := url.Values{}
	for k, x := range q {
		v.Set(k, x)
	}
	return path + "?" + v.Encode()
}

func (f *bulkFixture) create(t *testing.T, owner string, kind store.Kind, name string, props store.Props) store.Collection {
	t.Helper()
	c, err := f.fs.CreateCollection(context.Background(), store.CollectionRef{Owner: owner, Kind: kind, Name: name}, props)
	if err != nil {
		t.Fatalf("CreateCollection(%s/%s): %v", owner, name, err)
	}
	return c
}

// put stores an object the way the DAV handlers do, with its UID indexed.
func (f *bulkFixture) put(t *testing.T, ref store.CollectionRef, name, uid, data string) {
	t.Helper()
	if _, err := f.fs.PutObject(context.Background(), ref, name, []byte(data), store.PutOptions{UID: uid}); err != nil {
		t.Fatalf("PutObject(%s): %v", name, err)
	}
}

func (f *bulkFixture) objects(t *testing.T, ref store.CollectionRef) map[string]string {
	t.Helper()
	objs, err := f.fs.ListObjects(context.Background(), ref, store.ListOptions{IncludeData: true})
	if err != nil {
		t.Fatalf("ListObjects(%v): %v", ref, err)
	}
	out := map[string]string{}
	for _, o := range objs {
		out[o.Name] = string(o.Data)
	}
	return out
}

const berlin = "BEGIN:VTIMEZONE\r\nTZID:Europe/Berlin\r\nBEGIN:STANDARD\r\nDTSTART:19701025T030000\r\n" +
	"TZOFFSETFROM:+0200\r\nTZOFFSETTO:+0100\r\nEND:STANDARD\r\nEND:VTIMEZONE\r\n"

func vevent(uid, summary string) string {
	return "BEGIN:VEVENT\r\nUID:" + uid + "\r\nDTSTAMP:20260101T000000Z\r\nDTSTART:20260102T100000Z\r\nSUMMARY:" + summary + "\r\nEND:VEVENT\r\n"
}

func vtodo(uid string) string {
	return "BEGIN:VTODO\r\nUID:" + uid + "\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Task\r\nEND:VTODO\r\n"
}

func calendar(body ...string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//test//EN\r\n" + strings.Join(body, "") + "END:VCALENDAR\r\n"
}

// vcardNoUID is a card without a UID.
func vcardNoUID(name string) string {
	return "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:" + name + "\r\nN:" + name + ";;;;\r\nEND:VCARD\r\n"
}

// veventNoUID is an event without a UID.
func veventNoUID(summary string) string {
	return "BEGIN:VEVENT\r\nDTSTAMP:20260101T000000Z\r\nDTSTART:20260102T100000Z\r\nSUMMARY:" + summary + "\r\nEND:VEVENT\r\n"
}

func vcardOf(uid, name string) string {
	return "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:" + uid + "\r\nFN:" + name + "\r\nN:" + name + ";;;;\r\nEND:VCARD\r\n"
}

type bulkCollection struct {
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	Order       int    `json:"order"`
}

type bulkImport struct {
	Owner      string `json:"owner"`
	Principal  string `json:"principal"`
	Collection string `json:"collection"`
	Objects    struct {
		Added     int `json:"added"`
		Unchanged int `json:"unchanged"`
		Different int `json:"different"`
		Skipped   int `json:"skipped"`
		Failed    int `json:"failed"`
	} `json:"objects"`
	Problems []string `json:"problems"`
}

func (f *bulkFixture) importFile(t *testing.T, q map[string]string, body string, header map[string]string) bulkImport {
	t.Helper()
	rec := f.send(http.MethodPost, bulkURL("/v1/bulk/import", q), []byte(body), header)
	assertStatus(t, rec, http.StatusOK)
	var out bulkImport
	decode(t, rec, &out)
	if out.Problems == nil {
		t.Fatalf("problems is not an array: %s", rec.Body.String())
	}
	return out
}

func TestBulkCollectionsListsOwnedOnly(t *testing.T) {
	f := newBulkFixture(t)
	f.create(t, "sub-1", store.KindCalendar, "personal",
		store.Props{DisplayName: "Personal", Description: "Mine", Color: "#ff0000", Order: 3, Components: []string{"VEVENT"}})
	f.create(t, "sub-1", store.KindAddressBook, "contacts", store.Props{DisplayName: "Contacts"})
	team := f.create(t, "sub-2", store.KindCalendar, "team", store.Props{DisplayName: "Team"})
	if err := f.shares.Grant(context.Background(), team.Ref, team.ID,
		sharing.Member{Type: sharing.User, ID: "ocis-alice", Name: "Alice", Access: sharing.ReadWrite}); err != nil {
		t.Fatalf("Grant: %v", err)
	}
	// The view shows the share to alice, so leaving it out is the handler's doing.
	seen, err := f.view.ListCollections(context.Background(), "sub-1", store.KindCalendar)
	if err != nil || len(seen) != 2 {
		t.Fatalf("view lists %d calendars for alice (%v), want her own and the shared one", len(seen), err)
	}

	want := []bulkCollection{
		{Kind: "calendar", Name: "personal", DisplayName: "Personal", Description: "Mine", Color: "#ff0000", Order: 3},
		{Kind: "addressbook", Name: "contacts", DisplayName: "Contacts"},
	}
	for _, user := range []string{"alice", "ocis-alice"} {
		rec := f.do(http.MethodGet, "/v1/bulk/collections?user="+user, "")
		assertStatus(t, rec, http.StatusOK)
		var got []bulkCollection
		decode(t, rec, &got)
		if !slices.Equal(got, want) {
			t.Errorf("user %s: collections = %+v, want %+v", user, got, want)
		}
	}

	rec := f.do(http.MethodGet, "/v1/bulk/collections?user=bob", "")
	assertStatus(t, rec, http.StatusOK)
	if got := strings.TrimSpace(rec.Body.String()); !strings.HasPrefix(got, `[{"kind":"calendar","name":"team"`) {
		t.Errorf("bob's collections = %s", got)
	}
}

func TestBulkCollectionsEmptyArray(t *testing.T) {
	f := newBulkFixture(t)
	rec := f.do(http.MethodGet, "/v1/bulk/collections?user=alice", "")
	assertStatus(t, rec, http.StatusOK)
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %s, want []", got)
	}
}

func TestBulkExportCalendarAndContacts(t *testing.T) {
	f := newBulkFixture(t)
	cal := f.create(t, "sub-1", store.KindCalendar, "personal", store.Props{DisplayName: "Personal"})
	zoned := func(uid string) string {
		return calendar(berlin, "BEGIN:VEVENT\r\nUID:"+uid+"\r\nDTSTAMP:20260101T000000Z\r\n"+
			"DTSTART;TZID=Europe/Berlin:20260102T100000\r\nSUMMARY:"+uid+"\r\nEND:VEVENT\r\n")
	}
	f.put(t, cal.Ref, "b.ics", "ev-b", zoned("ev-b"))
	f.put(t, cal.Ref, "a.ics", "ev-a", zoned("ev-a"))
	f.put(t, cal.Ref, "c.ics", "ev-c", calendar(vevent("ev-c", "Plain")))
	book := f.create(t, "sub-1", store.KindAddressBook, "contacts", store.Props{})
	f.put(t, book.Ref, "1.vcf", "card-1", vcardOf("card-1", "One"))
	f.put(t, book.Ref, "2.vcf", "card-2", vcardOf("card-2", "Two"))

	rec := f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name=personal", "")
	assertStatus(t, rec, http.StatusOK)
	if mt, _, _ := mime.ParseMediaType(rec.Header().Get("Content-Type")); mt != "text/calendar" {
		t.Errorf("Content-Type = %q", rec.Header().Get("Content-Type"))
	}
	parsed, err := ical.Parse(rec.Body.Bytes())
	if err != nil {
		t.Fatalf("export does not parse: %v\n%s", err, rec.Body.String())
	}
	if n := len(parsed.Comps("VTIMEZONE")); n != 1 {
		t.Errorf("export has %d time zones, want 1:\n%s", n, rec.Body.String())
	}
	var uids []string
	for _, e := range parsed.Comps("VEVENT") {
		uids = append(uids, e.Prop("UID").Value)
	}
	if !slices.Equal(uids, []string{"ev-a", "ev-b", "ev-c"}) {
		t.Errorf("exported events = %v, want ev-a, ev-b, ev-c in object name order", uids)
	}
	items, err := objectfile.SplitCalendar(rec.Body.Bytes())
	if err != nil || len(items) != 3 {
		t.Fatalf("the export does not split back into 3 events: %d, %v", len(items), err)
	}

	rec = f.do(http.MethodGet, "/v1/bulk/export?user=ocis-alice&kind=addressbook&name=contacts", "")
	assertStatus(t, rec, http.StatusOK)
	if mt, _, _ := mime.ParseMediaType(rec.Header().Get("Content-Type")); mt != "text/vcard" {
		t.Errorf("Content-Type = %q", rec.Header().Get("Content-Type"))
	}
	if got, want := rec.Body.String(), vcardOf("card-1", "One")+vcardOf("card-2", "Two"); got != want {
		t.Errorf("exported cards = %q, want %q", got, want)
	}

	// An empty calendar is still a calendar file.
	f.create(t, "sub-1", store.KindCalendar, "empty", store.Props{})
	rec = f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name=empty", "")
	assertStatus(t, rec, http.StatusOK)
	if _, err := ical.Parse(rec.Body.Bytes()); err != nil {
		t.Errorf("empty export does not parse: %v\n%s", err, rec.Body.String())
	}
}

func TestBulkExportUnknownUser404(t *testing.T) {
	f := newBulkFixture(t)
	team := f.create(t, "sub-2", store.KindCalendar, "team", store.Props{})
	f.put(t, team.Ref, "x.ics", "x", calendar(vevent("x", "X")))
	if err := f.shares.Grant(context.Background(), team.Ref, team.ID,
		sharing.Member{Type: sharing.User, ID: "ocis-alice", Name: "Alice", Access: sharing.Read}); err != nil {
		t.Fatalf("Grant: %v", err)
	}

	assertError(t, f.do(http.MethodGet, "/v1/bulk/export?user=nobody&kind=calendar&name=team", ""), http.StatusNotFound, "user not found")
	assertError(t, f.do(http.MethodGet, "/v1/bulk/collections?user=nobody", ""), http.StatusNotFound, "user not found")
	assertError(t, f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name=missing", ""), http.StatusNotFound, "collection not found")
	// A collection shared with the user is not the user's.
	assertError(t, f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name="+sharing.SharedPrefix+team.ID, ""),
		http.StatusNotFound, "collection not found")
}

func TestBulkImportCreatesCollectionWithMetadata(t *testing.T) {
	f := newBulkFixture(t)
	q := map[string]string{"user": "alice", "kind": "calendar", "name": "work",
		"display_name": "Work", "description": "Office", "color": "#00ff00", "order": "5"}
	got := f.importFile(t, q, calendar(berlin, vevent("e1", "One"), vevent("e2", "Two"), vtodo("t1")), nil)

	if got.Collection != "created" || got.Owner != "sub-1" || got.Principal != "existing" {
		t.Errorf("import = %+v", got)
	}
	if got.Objects.Added != 2 || got.Objects.Skipped != 1 || got.Objects.Failed != 0 {
		t.Errorf("counts = %+v, want 2 added and the task skipped", got.Objects)
	}
	if len(got.Problems) != 1 || !strings.Contains(got.Problems[0], "not an event") {
		t.Errorf("problems = %q, want the task", got.Problems)
	}
	col, err := f.fs.GetCollection(context.Background(), store.CollectionRef{Owner: "sub-1", Kind: store.KindCalendar, Name: "work"})
	if err != nil {
		t.Fatalf("GetCollection: %v", err)
	}
	want := store.Props{DisplayName: "Work", Description: "Office", Color: "#00ff00", Order: 5, Components: []string{"VEVENT"}}
	if col.Props.DisplayName != want.DisplayName || col.Props.Description != want.Description || col.Props.Color != want.Color ||
		col.Props.Order != want.Order || !slices.Equal(col.Props.Components, want.Components) {
		t.Errorf("props = %+v, want %+v", col.Props, want)
	}
	objs := f.objects(t, col.Ref)
	if len(objs) != 2 || objs["e1.ics"] == "" || objs["e2.ics"] == "" {
		t.Errorf("objects = %v, want e1.ics and e2.ics", slices.Collect(mapKeys(objs)))
	}

	// Without a display name the collection is shown by its name.
	got = f.importFile(t, map[string]string{"user": "alice", "kind": "addressbook", "name": "people"},
		vcardOf("c1", "One")+vcardOf("c2", "Two"), nil)
	if got.Collection != "created" || got.Objects.Added != 2 {
		t.Errorf("address book import = %+v", got)
	}
	book, err := f.fs.GetCollection(context.Background(), store.CollectionRef{Owner: "sub-1", Kind: store.KindAddressBook, Name: "people"})
	if err != nil || book.Props.DisplayName != "people" {
		t.Errorf("address book = %+v, %v", book.Props, err)
	}
	if objs := f.objects(t, book.Ref); objs["c1.vcf"] != vcardOf("c1", "One") {
		t.Errorf("card c1 = %q", objs["c1.vcf"])
	}
}

func mapKeys(m map[string]string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func TestBulkImportIntoExistingKeepsMetadata(t *testing.T) {
	f := newBulkFixture(t)
	f.create(t, "sub-1", store.KindCalendar, "work", store.Props{DisplayName: "Old", Color: "#111111", Order: 1})
	got := f.importFile(t, map[string]string{"user": "alice", "kind": "calendar", "name": "work",
		"display_name": "New", "color": "#222222", "order": "9"}, calendar(vevent("e1", "One")), nil)
	if got.Collection != "existing" || got.Objects.Added != 1 {
		t.Errorf("import = %+v", got)
	}
	col, err := f.fs.GetCollection(context.Background(), store.CollectionRef{Owner: "sub-1", Kind: store.KindCalendar, Name: "work"})
	if err != nil || col.Props.DisplayName != "Old" || col.Props.Color != "#111111" || col.Props.Order != 1 {
		t.Errorf("props = %+v, %v; want them unchanged", col.Props, err)
	}
}

func TestBulkImportIdenticalSkippedDifferentKept(t *testing.T) {
	f := newBulkFixture(t)
	q := map[string]string{"user": "alice", "kind": "calendar", "name": "work"}
	first := f.importFile(t, q, calendar(vevent("a", "A"), vevent("b", "B")), nil)
	if first.Objects.Added != 2 {
		t.Fatalf("first import = %+v", first)
	}
	ref := store.CollectionRef{Owner: "sub-1", Kind: store.KindCalendar, Name: "work"}
	before := f.objects(t, ref)
	// An event a client stored under a name of its own.
	f.put(t, ref, "client-made.ics", "d",
		"BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//client//EN\r\n"+vevent("d", "D")+"END:VCALENDAR\r\n")

	got := f.importFile(t, q, calendar(vevent("a", "A"), vevent("b", "B changed"), vevent("c", "C"), vevent("d", "D")), nil)
	if got.Collection != "existing" || got.Objects.Unchanged != 1 || got.Objects.Different != 2 || got.Objects.Added != 1 {
		t.Errorf("rerun = %+v, want a unchanged, b and d different, c added", got.Objects)
	}
	after := f.objects(t, ref)
	if after["b.ics"] != before["b.ics"] {
		t.Errorf("b was overwritten: %q", after["b.ics"])
	}
	if _, dup := after["d.ics"]; dup || len(after) != 4 {
		t.Errorf("objects = %v, want a, b, c and client-made; the event with UID d is not copied twice",
			slices.Sorted(mapKeys(after)))
	}
}

func TestBulkImportDryRunWritesNothing(t *testing.T) {
	f := newBulkFixture(t)
	got := f.importFile(t, map[string]string{"user": "alice", "kind": "calendar", "name": "work", "dry_run": "1"},
		calendar(vevent("a", "A"), vevent("b", "B")), nil)
	if got.Collection != "created" || got.Objects.Added != 2 {
		t.Errorf("dry run = %+v", got)
	}
	if _, err := f.fs.GetCollection(context.Background(), store.CollectionRef{Owner: "sub-1", Kind: store.KindCalendar, Name: "work"}); err == nil {
		t.Error("a dry run created the collection")
	}

	f.dir.users["carol"] = "ocis-carol"
	got = f.importFile(t, map[string]string{"user": "carol", "kind": "addressbook", "name": "contacts", "dry_run": "1"},
		vcardOf("c1", "One"), map[string]string{"X-OCIS-Token": "tok"})
	if got.Owner != "migrated-ocis-carol" || got.Principal != "created" || got.Collection != "created" || got.Objects.Added != 1 {
		t.Errorf("dry run for a new user = %+v", got)
	}
	if _, err := f.reg.Get("migrated-ocis-carol"); err == nil {
		t.Error("a dry run created the principal")
	}
}

func TestBulkImportCreatesMigratedPrincipal(t *testing.T) {
	f := newBulkFixture(t)
	q := func(user string) map[string]string {
		return map[string]string{"user": user, "kind": "addressbook", "name": "contacts"}
	}

	// Neither a principal nor a way to map the user.
	rec := f.send(http.MethodPost, bulkURL("/v1/bulk/import", q("carol")), []byte(vcardOf("c1", "One")), nil)
	assertStatus(t, rec, http.StatusNotFound)

	// Through the oCIS directory, with the caller's token.
	f.dir.users["carol"] = "ocis-carol"
	got := f.importFile(t, q("carol"), vcardOf("c1", "One"), map[string]string{"X-OCIS-Token": "admin-token"})
	if got.Owner != "migrated-ocis-carol" || got.Principal != "created" || got.Objects.Added != 1 {
		t.Errorf("import = %+v", got)
	}
	if !slices.Contains(f.dir.tokens, "admin-token") {
		t.Errorf("directory was asked with %q, want the caller's token", f.dir.tokens)
	}
	p, err := f.reg.Get("migrated-ocis-carol")
	if err != nil || p.Username != "carol" {
		t.Fatalf("principal = %+v, %v", p, err)
	}
	if id, _ := f.reg.Identity(p.Owner); id.OCISID != "ocis-carol" {
		t.Errorf("identity = %+v", id)
	}
	// The second file finds the principal by username.
	got = f.importFile(t, map[string]string{"user": "carol", "kind": "calendar", "name": "cal"}, calendar(vevent("a", "A")), nil)
	if got.Owner != "migrated-ocis-carol" || got.Principal != "existing" {
		t.Errorf("second import = %+v", got)
	}

	// With the oCIS id the caller mapped itself, for instance from a users CSV.
	dq := q("dave")
	dq["ocis_id"] = "ocis-dave"
	got = f.importFile(t, dq, vcardOf("d1", "D"), nil)
	if got.Owner != "migrated-ocis-dave" || got.Principal != "created" {
		t.Errorf("import with ocis_id = %+v", got)
	}
	if id, _ := f.reg.Identity("migrated-ocis-dave"); id.OCISID != "ocis-dave" {
		t.Errorf("identity = %+v", id)
	}
	// Export finds the new principal by oCIS id.
	rec = f.do(http.MethodGet, "/v1/bulk/export?user=ocis-dave&kind=addressbook&name=contacts", "")
	assertStatus(t, rec, http.StatusOK)

	// The path parameter of earlier drafts is gone: the service reads no files
	// the caller names.
	eq := q("erin")
	eq["users_csv"] = filepath.Join(t.TempDir(), "users.csv")
	rec = f.send(http.MethodPost, bulkURL("/v1/bulk/import", eq), []byte(vcardOf("e1", "E")), nil)
	assertStatus(t, rec, http.StatusNotFound)

	// An oCIS id that contradicts the principal the name finds.
	aq := q("alice")
	aq["ocis_id"] = "ocis-someone-else"
	rec = f.send(http.MethodPost, bulkURL("/v1/bulk/import", aq), []byte(vcardOf("a1", "A")), nil)
	assertStatus(t, rec, http.StatusConflict)
	aq["ocis_id"] = "ocis-alice"
	if got := f.importFile(t, aq, vcardOf("a1", "A"), nil); got.Owner != "sub-1" {
		t.Errorf("import with alice's own oCIS id = %+v", got)
	}

	// A disabled user gets no data.
	f.disable(t, "sub-2")
	rec = f.send(http.MethodPost, bulkURL("/v1/bulk/import", q("bob")), []byte(vcardOf("b1", "B")), nil)
	assertError(t, rec, http.StatusConflict, "the user is disabled in the service")
}

func TestBulkImportRejectsUnsplittableFile(t *testing.T) {
	f := newBulkFixture(t)
	got := f.importFile(t, map[string]string{"user": "alice", "kind": "calendar", "name": "work"}, "this is not a calendar", nil)
	if got.Collection != "failed" || len(got.Problems) != 1 || !strings.Contains(got.Problems[0], "not valid") {
		t.Errorf("import = %+v", got)
	}
	if _, err := f.fs.GetCollection(context.Background(), store.CollectionRef{Owner: "sub-1", Kind: store.KindCalendar, Name: "work"}); err == nil {
		t.Error("the collection was created for a file that does not split")
	}
}

func TestBulkImportObjectSizeLimit(t *testing.T) {
	f := newBulkFixture(t)
	fill := strings.Repeat("NOTE:"+strings.Repeat("a", 200)+"\r\n", objectfile.MaxObject/200+1)
	big := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:big\r\nFN:Big\r\n" + fill + "END:VCARD\r\n"
	got := f.importFile(t, map[string]string{"user": "alice", "kind": "addressbook", "name": "contacts"},
		big+vcardOf("small", "Small"), nil)
	if got.Objects.Added != 1 || got.Objects.Failed != 1 {
		t.Errorf("counts = %+v, want the small card added and the big one failed", got.Objects)
	}
	if len(got.Problems) != 1 || !strings.Contains(got.Problems[0], "larger than 10 MB") {
		t.Errorf("problems = %q", got.Problems)
	}
}

func TestBulkImportBodyTooLarge(t *testing.T) {
	f := newBulkFixture(t, func(h *handler) { h.bulk.maxFile = 1 << 10 })
	body := calendar(strings.Repeat(vevent("a", "A"), 20))
	rec := f.send(http.MethodPost, bulkURL("/v1/bulk/import", map[string]string{"user": "alice", "kind": "calendar", "name": "work"}),
		[]byte(body), nil)
	assertError(t, rec, http.StatusRequestEntityTooLarge, "request body too large")
	if _, err := f.fs.GetCollection(context.Background(), store.CollectionRef{Owner: "sub-1", Kind: store.KindCalendar, Name: "work"}); err == nil {
		t.Error("the collection was created for a body that was refused")
	}
}

func TestBulkBadRequests(t *testing.T) {
	f := newBulkFixture(t)
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/v1/bulk/collections", http.StatusBadRequest},
		{http.MethodGet, "/v1/bulk/export?user=alice&kind=folder&name=x", http.StatusBadRequest},
		{http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar", http.StatusBadRequest},
		{http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name=a%2Fb", http.StatusBadRequest},
		{http.MethodPost, "/v1/bulk/import?user=alice&kind=calendar&name=x&order=first", http.StatusBadRequest},
		{http.MethodPost, "/v1/bulk/import?user=alice&kind=calendar&name=x&dry_run=maybe", http.StatusBadRequest},
		{http.MethodPost, "/v1/bulk/collections?user=alice", http.StatusMethodNotAllowed},
		{http.MethodPost, "/v1/bulk/export?user=alice&kind=calendar&name=x", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v1/bulk/import?user=alice&kind=calendar&name=x", http.StatusMethodNotAllowed},
	} {
		rec := f.send(tc.method, tc.path, []byte(calendar(vevent("a", "A"))), nil)
		if rec.Code != tc.status {
			t.Errorf("%s %s = %d %s, want %d", tc.method, tc.path, rec.Code, rec.Body.String(), tc.status)
			continue
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" {
			t.Errorf("%s %s: body %q is not a JSON error", tc.method, tc.path, rec.Body.String())
		}
	}
}

func TestBulkRoutesNeedConfiguration(t *testing.T) {
	f := newFixture(t)
	assertError(t, f.do(http.MethodGet, "/v1/bulk/collections?user=alice", ""), http.StatusNotFound, "not found")
}

func TestBulkExportReportsSkippedObjectsInTrailer(t *testing.T) {
	f := newBulkFixture(t)
	cal := f.create(t, "sub-1", store.KindCalendar, "personal", store.Props{})
	f.put(t, cal.Ref, "a.ics", "a", calendar(vevent("a", "A")))
	f.put(t, cal.Ref, "broken.ics", "", "this is not a calendar")
	f.put(t, cal.Ref, "c.ics", "c", calendar(vevent("c", "C")))

	rec := f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name=personal", "")
	assertStatus(t, rec, http.StatusOK)
	res := rec.Result()
	if got := res.Trailer.Get("X-Export-Skipped"); got != "1" {
		t.Errorf("X-Export-Skipped = %q, want 1 (trailers %v)", got, res.Trailer)
	}
	if got := res.Trailer.Get("X-Export-Skipped-Names"); got != "broken.ics" {
		t.Errorf("X-Export-Skipped-Names = %q, want broken.ics", got)
	}
	parsed, err := ical.Parse(rec.Body.Bytes())
	if err != nil || len(parsed.Comps("VEVENT")) != 2 {
		t.Errorf("export = %v, %v; want the two good events", parsed, err)
	}

	// A complete export says so.
	f.create(t, "sub-1", store.KindCalendar, "clean", store.Props{})
	rec = f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name=clean", "")
	if got := rec.Result().Trailer.Get("X-Export-Skipped"); got != "0" {
		t.Errorf("X-Export-Skipped of a clean export = %q, want 0", got)
	}
}

func TestBulkImportRerunKeepsItemsWithoutUID(t *testing.T) {
	f := newBulkFixture(t)
	for _, tc := range []struct {
		kind, body string
	}{
		{"addressbook", vcardNoUID("Nobody") + vcardOf("u1", "One")},
		{"calendar", calendar(veventNoUID("Floating"), vevent("e1", "One"))},
	} {
		q := map[string]string{"user": "alice", "kind": tc.kind, "name": "c-" + tc.kind}
		first := f.importFile(t, q, tc.body, nil)
		if first.Objects.Added != 2 {
			t.Fatalf("%s: first import = %+v", tc.kind, first.Objects)
		}
		again := f.importFile(t, q, tc.body, nil)
		if again.Objects.Added != 0 || again.Objects.Unchanged != 2 {
			t.Errorf("%s: rerun = %+v, want both unchanged", tc.kind, again.Objects)
		}
		ref := store.CollectionRef{Owner: "sub-1", Kind: store.Kind(tc.kind), Name: "c-" + tc.kind}
		if objs := f.objects(t, ref); len(objs) != 2 {
			t.Errorf("%s: %d objects after the rerun, want 2", tc.kind, len(objs))
		}
	}
}

func TestBulkImportTakenNameFallsBackToHash(t *testing.T) {
	f := newBulkFixture(t)
	book := f.create(t, "sub-1", store.KindAddressBook, "contacts", store.Props{})
	// A client stored a card with another UID under the name the import would use.
	f.put(t, book.Ref, "x.vcf", "other", vcardOf("other", "Other"))

	q := map[string]string{"user": "alice", "kind": "addressbook", "name": "contacts"}
	got := f.importFile(t, q, vcardOf("x", "X"), nil)
	if got.Objects.Added != 1 || got.Objects.Different != 0 {
		t.Errorf("import = %+v, want the card added under another name", got.Objects)
	}
	objs := f.objects(t, book.Ref)
	if objs["x.vcf"] != vcardOf("other", "Other") || len(objs) != 2 {
		t.Errorf("objects = %v", slices.Sorted(mapKeys(objs)))
	}
	if again := f.importFile(t, q, vcardOf("x", "X"), nil); again.Objects.Unchanged != 1 {
		t.Errorf("rerun = %+v, want unchanged", again.Objects)
	}
}

func TestBulkImportOneAtATime(t *testing.T) {
	var h *handler
	f := newBulkFixture(t, func(x *handler) { h = x })
	h.importMu.Lock()
	rec := f.send(http.MethodPost, bulkURL("/v1/bulk/import", map[string]string{"user": "alice", "kind": "calendar", "name": "w"}),
		[]byte(calendar(vevent("a", "A"))), nil)
	h.importMu.Unlock()
	assertError(t, rec, http.StatusConflict, "an import is running")
	// The principals API is not held up by the import.
	h.importMu.Lock()
	defer h.importMu.Unlock()
	assertStatus(t, f.do(http.MethodGet, "/v1/principals", ""), http.StatusOK)
}

func TestBulkRoundTrip(t *testing.T) {
	f := newBulkFixture(t)
	cal := f.create(t, "sub-1", store.KindCalendar, "personal",
		store.Props{DisplayName: "Personal", Description: "Mine", Color: "#ff0000", Order: 3, Components: []string{"VEVENT"}})
	f.put(t, cal.Ref, "a.ics", "a", calendar(berlin, "BEGIN:VEVENT\r\nUID:a\r\nDTSTAMP:20260101T000000Z\r\n"+
		"DTSTART;TZID=Europe/Berlin:20260102T100000\r\nSUMMARY:A\r\nEND:VEVENT\r\n"))
	f.put(t, cal.Ref, "b.ics", "b", calendar(vevent("b", "B")))
	book := f.create(t, "sub-1", store.KindAddressBook, "contacts", store.Props{DisplayName: "Contacts", Order: 1})
	f.put(t, book.Ref, "1.vcf", "c1", vcardOf("c1", "One"))
	f.put(t, book.Ref, "2.vcf", "", vcardNoUID("Two"))

	list := func(user string) []bulkCollection {
		rec := f.do(http.MethodGet, "/v1/bulk/collections?user="+user, "")
		assertStatus(t, rec, http.StatusOK)
		var out []bulkCollection
		decode(t, rec, &out)
		return out
	}
	src := list("alice")
	for _, c := range src {
		rec := f.do(http.MethodGet, bulkURL("/v1/bulk/export", map[string]string{"user": "alice", "kind": c.Kind, "name": c.Name}), "")
		assertStatus(t, rec, http.StatusOK)
		q := map[string]string{"user": "carol", "ocis_id": "ocis-carol", "kind": c.Kind, "name": c.Name,
			"display_name": c.DisplayName, "description": c.Description, "color": c.Color, "order": strconv.Itoa(c.Order)}
		got := f.importFile(t, q, rec.Body.String(), nil)
		if got.Collection != "created" || got.Objects.Added != 2 || len(got.Problems) != 0 {
			t.Errorf("%s/%s: import = %+v, want two objects added", c.Kind, c.Name, got)
		}
	}
	carolCal := store.CollectionRef{Owner: "migrated-ocis-carol", Kind: store.KindCalendar, Name: "personal"}
	a := f.objects(t, carolCal)["a.ics"]
	if !strings.Contains(a, "BEGIN:VTIMEZONE") || !strings.Contains(a, "TZID:Europe/Berlin") ||
		!strings.Contains(a, "DTSTART;TZID=Europe/Berlin:20260102T100000") || !strings.Contains(a, "SUMMARY:A") {
		t.Errorf("event a after the round trip = %q, want its time zone and fields", a)
	}
	carolBook := store.CollectionRef{Owner: "migrated-ocis-carol", Kind: store.KindAddressBook, Name: "contacts"}
	if got := f.objects(t, carolBook)["c1.vcf"]; got != vcardOf("c1", "One") {
		t.Errorf("card c1 after the round trip = %q", got)
	}
	if dst := list("carol"); !slices.Equal(dst, src) {
		t.Errorf("carol's collections = %+v, want %+v", dst, src)
	}
}

// slowStore makes every object read take a while.
type slowStore struct {
	store.Store
	delay time.Duration
}

func (s slowStore) GetObject(ctx context.Context, ref store.CollectionRef, name string) (store.Object, error) {
	time.Sleep(s.delay)
	return s.Store.GetObject(ctx, ref, name)
}

func TestBulkExportOutlivesTheWriteTimeout(t *testing.T) {
	f := newBulkFixture(t)
	cal := f.create(t, "sub-1", store.KindCalendar, "personal", store.Props{})
	const n = 8
	for i := range n {
		uid := "e" + strconv.Itoa(i)
		f.put(t, cal.Ref, uid+".ics", uid, calendar(vevent(uid, uid)))
	}
	path := filepath.Join(shortDir(t), "admin.sock")
	l := mustListen(t, path)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	// The export takes n*100ms, well past the 300ms write timeout; each
	// object moves the deadline 300ms on.
	go func() {
		done <- Serve(ctx, l, f.reg, nil,
			WithBulk(Bulk{Store: slowStore{Store: f.view, delay: 100 * time.Millisecond}, Principals: f.reg}),
			func(h *handler) {
				h.timeouts.write = 300 * time.Millisecond
				h.bulk.step = 300 * time.Millisecond
			})
	}()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Serve: %v", err)
		}
	}()

	resp, err := socketClient(path).Get("http://admin/v1/bulk/export?user=alice&kind=calendar&name=personal")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("reading the export: %v", err)
	}
	parsed, err := ical.Parse(body)
	if err != nil || len(parsed.Comps("VEVENT")) != n {
		t.Fatalf("export = %d bytes, %v; want %d events", len(body), err, n)
	}
	if got := resp.Trailer.Get("X-Export-Skipped"); got != "0" {
		t.Errorf("X-Export-Skipped = %q, want 0", got)
	}
}

// TestBulkImportRepeatedObjectsInOneFile covers a file that names one object
// twice: identical UID-less items get the same stable UID, and two cards
// may share a UID with different content. Neither may stop the import.
func TestBulkImportRepeatedObjectsInOneFile(t *testing.T) {
	f := newBulkFixture(t)
	type counts struct{ added, unchanged, different int }
	for _, tc := range []struct {
		label, kind, body string
		run, rerun        counts
	}{
		{"identical UID-less cards", "addressbook", vcardNoUID("Twin") + vcardNoUID("Twin"), counts{1, 1, 0}, counts{0, 2, 0}},
		{"identical UID-less events", "calendar", calendar(veventNoUID("Twin"), veventNoUID("Twin")), counts{1, 1, 0}, counts{0, 2, 0}},
		{"cards sharing a UID", "addressbook", vcardOf("dup", "First") + vcardOf("dup", "Second"), counts{1, 0, 1}, counts{0, 1, 1}},
	} {
		name := "c" + strconv.Itoa(len(tc.label))
		q := map[string]string{"user": "alice", "kind": tc.kind, "name": name}
		check := func(step string, got bulkImport, want counts) {
			t.Helper()
			o := got.Objects
			if o.Added != want.added || o.Unchanged != want.unchanged || o.Different != want.different || o.Failed != 0 || len(got.Problems) != 0 {
				t.Errorf("%s, %s: %+v %q, want %+v and no problems", tc.label, step, o, got.Problems, want)
			}
		}
		dq := map[string]string{"dry_run": "1"}
		for k, v := range q {
			dq[k] = v
		}
		check("dry run", f.importFile(t, dq, tc.body, nil), tc.run)
		check("run", f.importFile(t, q, tc.body, nil), tc.run)
		check("rerun", f.importFile(t, q, tc.body, nil), tc.rerun)
		ref := store.CollectionRef{Owner: "sub-1", Kind: store.Kind(tc.kind), Name: name}
		if objs := f.objects(t, ref); len(objs) != 1 {
			t.Errorf("%s: %d objects, want 1", tc.label, len(objs))
		} else if tc.label == "cards sharing a UID" && objs["dup.vcf"] != vcardOf("dup", "First") {
			t.Errorf("%s: kept %q, want the first", tc.label, objs["dup.vcf"])
		}
	}
}

func TestBulkImportHashedNameTakenToo(t *testing.T) {
	f := newBulkFixture(t)
	book := f.create(t, "sub-1", store.KindAddressBook, "contacts", store.Props{})
	f.put(t, book.Ref, "x.vcf", "other", vcardOf("other", "Other"))
	f.put(t, book.Ref, objectfile.HashName("x", ".vcf"), "third", vcardOf("third", "Third"))

	got := f.importFile(t, map[string]string{"user": "alice", "kind": "addressbook", "name": "contacts"}, vcardOf("x", "X"), nil)
	if got.Objects.Failed != 1 || got.Objects.Different != 0 || got.Objects.Added != 0 {
		t.Errorf("counts = %+v, want the card failed", got.Objects)
	}
	want := "x.vcf: the name and its hashed fallback are taken by other objects; not copied"
	if len(got.Problems) != 1 || got.Problems[0] != want {
		t.Errorf("problems = %q, want %q", got.Problems, want)
	}
}

func TestBulkExportSkippedNamesAreEscaped(t *testing.T) {
	f := newBulkFixture(t)
	cal := f.create(t, "sub-1", store.KindCalendar, "personal", store.Props{})
	f.put(t, cal.Ref, "bad, one.ics", "", "not a calendar")
	f.put(t, cal.Ref, "bad2.ics", "", "not a calendar either")
	rec := f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name=personal", "")
	if got := rec.Result().Trailer.Get("X-Export-Skipped-Names"); got != "bad%2C%20one.ics, bad2.ics" {
		t.Errorf("X-Export-Skipped-Names = %q", got)
	}
}

// An ocis_id the service could not use as a principal's owner is refused
// before anything is looked up or created, in a dry run too.
func TestBulkImportRejectsBadOCISID(t *testing.T) {
	f := newBulkFixture(t)
	for _, id := range []string{"", "/", "../../x/y", "a\x01b", strings.Repeat("x", 1024)} {
		for _, dry := range []string{"0", "1"} {
			q := url.Values{"user": {"newbie"}, "kind": {"calendar"}, "name": {"work"}, "ocis_id": {id}, "dry_run": {dry}}
			rec := f.send(http.MethodPost, "/v1/bulk/import?"+q.Encode(), []byte(calendar(vevent("u1", "s"))), nil)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("ocis_id %q, dry_run %s = %d %s, want 400", id, dry, rec.Code, rec.Body.String())
			}
		}
	}
	if _, ok := f.reg.LookupUsername("newbie"); ok {
		t.Error("a principal was created for a bad ocis_id")
	}
}

// vanishingStore answers that the named objects are gone, as if a purge or
// a client's DELETE removed them after the export listed the collection.
type vanishingStore struct {
	store.Store
	gone map[string]bool
}

func (s vanishingStore) GetObject(ctx context.Context, ref store.CollectionRef, name string) (store.Object, error) {
	if s.gone[name] {
		return store.Object{}, store.ErrNotFound
	}
	return s.Store.GetObject(ctx, ref, name)
}

func TestBulkExportCountsVanishedObjects(t *testing.T) {
	f := newBulkFixture(t)
	cal := f.create(t, "sub-1", store.KindCalendar, "personal", store.Props{})
	f.put(t, cal.Ref, "a.ics", "a", calendar(vevent("a", "A")))
	f.put(t, cal.Ref, "b.ics", "b", calendar(vevent("b", "B")))
	book := f.create(t, "sub-1", store.KindAddressBook, "contacts", store.Props{})
	f.put(t, book.Ref, "a.vcf", "a", vcardOf("a", "A"))
	f.put(t, book.Ref, "b.vcf", "b", vcardOf("b", "B"))
	gone := vanishingStore{Store: f.view, gone: map[string]bool{"b.ics": true, "b.vcf": true}}
	f.handler = Handler(f.reg, nil, WithBulk(Bulk{Store: gone, Principals: f.reg}))

	for _, kind := range []string{"calendar", "addressbook"} {
		name := map[string]string{"calendar": "personal", "addressbook": "contacts"}[kind]
		rec := f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind="+kind+"&name="+name, "")
		assertStatus(t, rec, http.StatusOK)
		tr := rec.Result().Trailer
		if got := tr.Get("X-Export-Vanished"); got != "1" {
			t.Errorf("%s: X-Export-Vanished = %q, want 1 (trailers %v)", kind, got, tr)
		}
		if got := tr.Get("X-Export-Skipped"); got != "0" {
			t.Errorf("%s: X-Export-Skipped = %q, want 0", kind, got)
		}
	}

	// A complete export says none vanished.
	f.create(t, "sub-1", store.KindCalendar, "clean", store.Props{})
	rec := f.do(http.MethodGet, "/v1/bulk/export?user=alice&kind=calendar&name=clean", "")
	if got := rec.Result().Trailer.Get("X-Export-Vanished"); got != "0" {
		t.Errorf("X-Export-Vanished of a clean export = %q, want 0", got)
	}
}

// A refusal that comes from the user rather than the collection says so with
// "scope": "user", since every other file of the user would meet it too.
func TestBulkImportMarksUserRefusals(t *testing.T) {
	f := newBulkFixture(t)
	f.disable(t, "sub-2")
	for _, tc := range []struct {
		label  string
		q      map[string]string
		status int
		scope  string
	}{
		{"no way to map the user", map[string]string{"user": "carol"}, http.StatusNotFound, "user"},
		{"not a valid username", map[string]string{"user": "a/b", "ocis_id": "ocis-x"}, http.StatusBadRequest, "user"},
		{"oCIS id mismatch", map[string]string{"user": "alice", "ocis_id": "ocis-other"}, http.StatusConflict, "user"},
		{"disabled", map[string]string{"user": "bob"}, http.StatusConflict, "user"},
		{"bad collection name", map[string]string{"user": "alice", "name": "a/b"}, http.StatusBadRequest, ""},
	} {
		q := map[string]string{"kind": "addressbook", "name": "contacts"}
		for k, v := range tc.q {
			q[k] = v
		}
		rec := f.send(http.MethodPost, bulkURL("/v1/bulk/import", q), []byte(vcardOf("x", "X")), nil)
		var body struct{ Error, Scope string }
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != tc.status || body.Scope != tc.scope {
			t.Errorf("%s: %d %s, want %d with scope %q", tc.label, rec.Code, rec.Body.String(), tc.status, tc.scope)
		}
	}
}
