package nextcloud

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

// testDB is a Nextcloud database on SQLite, built in the test from the
// schema in testdata. The test writes rows through db and reads them back
// through a Reader opened on path.
type testDB struct {
	t      *testing.T
	path   string
	prefix string
	db     *sql.DB
}

func newTestDB(t *testing.T, prefix string) *testDB {
	t.Helper()
	schema, err := os.ReadFile(filepath.Join("testdata", "schema-sqlite.sql"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "owncloud.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(strings.ReplaceAll(string(schema), "oc_", prefix)); err != nil {
		t.Fatal(err)
	}
	return &testDB{t: t, path: path, prefix: prefix, db: db}
}

// exec runs query with {table} expanded to the prefixed name.
func (d *testDB) exec(query string, args ...any) int64 {
	d.t.Helper()
	query = strings.NewReplacer("{", d.prefix, "}", "").Replace(query)
	res, err := d.db.Exec(query, args...)
	if err != nil {
		d.t.Fatalf("%s: %v", query, err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (d *testDB) calendar(principal, uri string, deletedAt any) int64 {
	return d.exec(`INSERT INTO {calendars} (principaluri, uri, displayname, components, deleted_at) VALUES (?, ?, ?, 'VEVENT', ?)`,
		principal, uri, strings.ToUpper(uri[:1])+uri[1:], deletedAt)
}

func (d *testDB) object(calendarID int64, calendarType int, uri string, data []byte, deletedAt any) {
	d.exec(`INSERT INTO {calendarobjects} (calendarid, calendartype, uri, calendardata, etag, size, componenttype, uid, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, 'VEVENT', ?, ?)`, calendarID, calendarType, uri, data, "etag-"+uri, len(data), "uid-"+uri, deletedAt)
}

func (d *testDB) addressBook(principal, uri string) int64 {
	return d.exec(`INSERT INTO {addressbooks} (principaluri, uri, displayname) VALUES (?, ?, ?)`, principal, uri, uri)
}

func (d *testDB) share(principal, kind string, access int, resource int64, publicURI, token any) {
	d.exec(`INSERT INTO {dav_shares} (principaluri, type, access, resourceid, publicuri, token) VALUES (?, ?, ?, ?, ?, ?)`,
		principal, kind, access, resource, publicURI, token)
}

func (d *testDB) open(opts ...Option) *Reader {
	d.t.Helper()
	if d.prefix != DefaultTablePrefix {
		opts = append(opts, WithTablePrefix(d.prefix))
	}
	r, err := Open(context.Background(), SQLite, d.path, opts...)
	if err != nil {
		d.t.Fatal(err)
	}
	d.t.Cleanup(func() { _ = r.Close() })
	return r
}

func ical(uid string) []byte {
	return []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:" + uid + "\r\nDTSTART:20261210T090000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n")
}

func user(name string) source.Principal {
	return source.Principal{Kind: source.PrincipalUser, Name: name}
}
func group(name string) source.Principal {
	return source.Principal{Kind: source.PrincipalGroup, Name: name}
}

func objectURIs(t *testing.T, r *Reader, calendarID string) []string {
	t.Helper()
	var out []string
	if err := r.CalendarObjects(context.Background(), calendarID, func(o source.Object) error {
		out = append(out, o.URI)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func skipped(t *testing.T, r *Reader) []source.Skipped {
	t.Helper()
	s, err := r.Skipped(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestParseDriver(t *testing.T) {
	for in, want := range map[string]Driver{
		"mysql": MySQL, "MariaDB": MySQL, "postgres": Postgres, "postgresql": Postgres, "pgsql": Postgres,
		"sqlite": SQLite, "sqlite3": SQLite,
	} {
		got, err := ParseDriver(in)
		if err != nil || got != want {
			t.Errorf("ParseDriver(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := ParseDriver("oci"); err == nil {
		t.Error("ParseDriver(oci) accepted")
	}
}

func TestName(t *testing.T) {
	r := newTestDB(t, DefaultTablePrefix).open()
	if r.Name() != "Nextcloud" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestUsersReadsDisplayNameEmailAndDisabled(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	for _, u := range [][2]any{{"alice", "Alice"}, {"bob", nil}, {"dave", "Dave"}, {"erin", "Erin"}, {"frank", "Frank"}} {
		d.exec(`INSERT INTO {users} (uid, displayname, uid_lower) VALUES (?, ?, ?)`, u[0], u[1], u[0])
	}
	d.exec(`INSERT INTO {accounts} (uid, data) VALUES ('alice', ?)`, `{"displayname":{"value":"Alice A."},"email":{"value":"alice@example.org","scope":"v2-federated"}}`)
	d.exec(`INSERT INTO {accounts} (uid, data) VALUES ('bob', ?)`, `{"email":{"value":null}}`)
	d.exec(`INSERT INTO {accounts} (uid, data) VALUES ('dave', 'not json')`)
	// An account of another user backend, such as LDAP, has no row in users.
	d.exec(`INSERT INTO {accounts} (uid, data) VALUES ('ldap-1f3e', ?)`, `{"displayname":{"value":"Lena Ldap"},"email":{"value":"lena@example.org"}}`)
	for _, p := range [][2]string{{"dave", "false"}, {"erin", "true"}, {"frank", "0"}} {
		d.exec(`INSERT INTO {preferences} (userid, appid, configkey, configvalue) VALUES (?, 'core', 'enabled', ?)`, p[0], p[1])
	}
	// A user whose deletion did not finish: the backend row is gone, the
	// account row and the core deleted flag are left (lib/private/User/User.php,
	// delete()).
	d.exec(`INSERT INTO {accounts} (uid, data) VALUES ('gone', ?)`, `{"email":{"value":"gone@example.org"}}`)
	d.exec(`INSERT INTO {preferences} (userid, appid, configkey, configvalue) VALUES ('gone', 'core', 'deleted', 'true')`)
	// Other preferences do not disable anyone.
	d.exec(`INSERT INTO {preferences} (userid, appid, configkey, configvalue) VALUES ('alice', 'dav', 'enabled', 'false')`)

	users, err := d.open().Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []source.User{
		{ID: "alice", DisplayName: "Alice", Email: "alice@example.org", Enabled: true},
		{ID: "bob", Enabled: true},
		{ID: "dave", DisplayName: "Dave", Enabled: false},
		{ID: "erin", DisplayName: "Erin", Enabled: true},
		{ID: "frank", DisplayName: "Frank", Enabled: false},
		{ID: "ldap-1f3e", DisplayName: "Lena Ldap", Email: "lena@example.org", Enabled: true},
	}
	if !reflect.DeepEqual(users, want) {
		t.Errorf("users =\n%+v\nwant\n%+v", users, want)
	}
}

func TestGroups(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	d.exec(`INSERT INTO {groups} (gid, displayname) VALUES ('team', 'Team'), ('empty', 'Empty')`)
	d.exec(`INSERT INTO {group_user} (gid, uid) VALUES ('team', 'dave'), ('team', 'carol'), ('gone', 'eve')`)
	groups, err := d.open().Groups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []source.Group{{ID: "empty"}, {ID: "team", Members: []string{"carol", "dave"}}, {ID: "gone", Members: []string{"eve"}}}
	if !reflect.DeepEqual(groups, want) {
		t.Errorf("groups = %+v, want %+v", groups, want)
	}
}

func TestCalendarsSkipTrashBin(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	d.exec(`INSERT INTO {calendars} (principaluri, uri, displayname, description, calendarcolor, timezone, calendarorder, components, transparent)
		VALUES ('principals/users/alice', 'personal', 'Persönlich', 'Mine', '#0082c9', 'BEGIN:VCALENDAR', 3, 'VEVENT,VTODO', 1)`)
	scratch := d.calendar("principals/users/alice", "scratch", 1796914605)
	d.object(scratch, 0, "a.ics", ical("a"), nil)
	d.object(scratch, 0, "b-deleted.ics", ical("b"), 1796914600)
	// Nextcloud keeps each user's birthday calendar under the user.
	d.calendar("principals/users/alice", "contact_birthdays", nil)

	r := d.open()
	cals, err := r.Calendars(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []source.Calendar{
		{ID: "1", Owner: user("alice"), URI: "personal", DisplayName: "Persönlich", Description: "Mine", Color: "#0082c9",
			Timezone: "BEGIN:VCALENDAR", Order: 3, Components: []string{"VEVENT", "VTODO"}, Transparent: true},
		{ID: "3", Owner: user("alice"), URI: "contact_birthdays", DisplayName: "Contact_birthdays", Components: []string{"VEVENT"}},
	}
	if !reflect.DeepEqual(cals, want) {
		t.Errorf("calendars =\n%+v\nwant\n%+v", cals, want)
	}
	wantSkipped := []source.Skipped{{What: "calendar in the trash bin", Owner: "alice", Name: "scratch",
		Detail: "2 objects; restore the calendar in Nextcloud first to migrate it"}}
	if got := skipped(t, r); !reflect.DeepEqual(got, wantSkipped) {
		t.Errorf("skipped = %+v, want %+v", got, wantSkipped)
	}
}

func TestObjectsSkipTrashBinAndSubscriptions(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	personal := d.calendar("principals/users/alice", "personal", nil)
	work := d.calendar("principals/users/alice", "work", nil)
	d.object(personal, 0, "standup.ics", ical("standup"), nil)
	d.object(personal, 0, "cancelled-deleted.ics", ical("cancelled"), 1796914605)
	d.object(personal, 0, "dentist.ics", ical("dentist"), nil)
	d.object(work, 0, "old-deleted.ics", ical("old1"), 1796914605)
	d.object(work, 0, "older-deleted.ics", ical("old2"), 1796914606)
	// Objects of a subscription carry the subscription's id in calendarid.
	sub := d.exec(`INSERT INTO {calendarsubscriptions} (principaluri, uri, displayname, source) VALUES ('principals/users/alice', 'holidays', 'Holidays', 'https://calendar.invalid/h.ics')`)
	if sub != personal {
		t.Fatalf("subscription id %d, want it to equal the calendar id %d", sub, personal)
	}
	d.object(sub, 1, "christmas.ics", ical("christmas"), nil)

	r := d.open()
	if got := objectURIs(t, r, "1"); fmt.Sprint(got) != "[standup.ics dentist.ics]" {
		t.Errorf("objects = %v", got)
	}
	want := []source.Skipped{
		{What: "objects in the trash bin", Owner: "alice", Name: "personal", Detail: "1 object; restore it in Nextcloud first to migrate it"},
		{What: "objects in the trash bin", Owner: "alice", Name: "work", Detail: "2 objects; restore them in Nextcloud first to migrate them"},
	}
	if got := skipped(t, r); !reflect.DeepEqual(got, want) {
		t.Errorf("skipped =\n%+v\nwant\n%+v", got, want)
	}
	subs, err := r.Subscriptions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	wantSubs := []source.Subscription{{Owner: user("alice"), URI: "holidays", Source: "https://calendar.invalid/h.ics", DisplayName: "Holidays"}}
	if !reflect.DeepEqual(subs, wantSubs) {
		t.Errorf("subscriptions = %+v", subs)
	}
	if err := r.CalendarObjects(context.Background(), "x", func(source.Object) error { return nil }); err == nil {
		t.Error("a calendar id that is not a number was accepted")
	}
}

func TestSharesMapAccessAndExcludedMembers(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	d.exec(`INSERT INTO {group_user} (gid, uid) VALUES ('team', 'carol'), ('team', 'dave'), ('staff', 'erin')`)
	work := d.calendar("principals/users/alice", "work", nil)
	friends := d.addressBook("principals/users/alice", "friends")
	d.share("principals/users/alice", "calendar", 1, work, nil, nil)
	d.share("principals/users/bob", "calendar", 2, work, nil, nil)
	d.share("principals/groups/team", "calendar", 3, work, nil, nil)
	d.share("principals/groups/staff", "calendar", 2, work, nil, nil)
	d.share("principals/users/carol", "calendar", 5, work, nil, nil)
	d.share("principals/users/dan", "calendar", 7, work, nil, nil)
	d.share("principals/groups/team", "addressbook", 3, friends, nil, nil)
	d.share("principals/users/bob", "addressbook", 3, friends, nil, nil)
	// Someone outside every shared group removed the share of a resource:
	// every group share of it lists them, as group_user may not know them.
	d.share("principals/users/frank", "addressbook", 5, friends, nil, nil)

	shares, err := d.open().Shares(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []source.Share{
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: user("bob"), Access: source.ReadWrite},
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: group("team"), Access: source.ReadOnly, ExcludedMembers: []string{"carol"}},
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: group("staff"), Access: source.ReadWrite},
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: user("dan"), Access: source.ReadOnly},
		{Kind: source.ResourceAddressBook, ResourceID: "1", Target: group("team"), Access: source.ReadOnly, ExcludedMembers: []string{"frank"}},
		{Kind: source.ResourceAddressBook, ResourceID: "1", Target: user("bob"), Access: source.ReadOnly},
	}
	if !reflect.DeepEqual(shares, want) {
		t.Errorf("shares =\n%+v\nwant\n%+v", shares, want)
	}
}

// Nextcloud writes group principals with urlencode($gid)
// (apps/dav/lib/DAV/GroupPrincipalBackend.php), so "Team A" is stored as
// principals/groups/Team+A. User principals are written as they are.
func TestGroupPrincipalsAreDecoded(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	d.exec(`INSERT INTO {groups} (gid, displayname) VALUES ('Team A', 'Team A'), ('R&D/50%', 'R&D')`)
	d.exec(`INSERT INTO {group_user} (gid, uid) VALUES ('Team A', 'carol'), ('Team A', 'dave'), ('R&D/50%', 'erin')`)
	work := d.calendar("principals/users/alice", "work", nil)
	d.calendar("principals/groups/Team+A", "team-calendar", nil)
	d.calendar("principals/groups/Team+A", "old", 1796914605)
	d.addressBook("principals/groups/R%26D%2F50%25", "lab")
	d.share("principals/groups/Team+A", "calendar", 3, work, nil, nil)
	d.share("principals/groups/R%26D%2F50%25", "calendar", 2, work, nil, nil)
	d.share("principals/users/carol", "calendar", 5, work, nil, nil)
	d.share("principals/users/erin", "calendar", 5, work, nil, nil)

	r := d.open()
	ctx := context.Background()
	shares, err := r.Shares(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []source.Share{
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: group("Team A"), Access: source.ReadOnly, ExcludedMembers: []string{"carol"}},
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: group("R&D/50%"), Access: source.ReadWrite, ExcludedMembers: []string{"erin"}},
	}
	if !reflect.DeepEqual(shares, want) {
		t.Errorf("shares =\n%+v\nwant\n%+v", shares, want)
	}
	cals, err := r.Calendars(ctx)
	if err != nil || len(cals) != 2 || cals[1].Owner != group("Team A") {
		t.Errorf("calendars = %+v, %v", cals, err)
	}
	books, err := r.AddressBooks(ctx)
	if err != nil || len(books) != 1 || books[0].Owner != group("R&D/50%") {
		t.Errorf("address books = %+v, %v", books, err)
	}
	wantSkipped := []source.Skipped{{What: "calendar in the trash bin", Owner: "Team A", Name: "old",
		Detail: "0 objects; restore the calendar in Nextcloud first to migrate it"}}
	if got := skipped(t, r); !reflect.DeepEqual(got, wantSkipped) {
		t.Errorf("skipped = %+v", got)
	}
}

// A user principal is not decoded: a + in a user id is a +.
func TestUserPrincipalsAreNotDecoded(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	d.calendar("principals/users/a+b", "personal", nil)
	cals, err := d.open().Calendars(context.Background())
	if err != nil || len(cals) != 1 || cals[0].Owner != user("a+b") {
		t.Errorf("calendars = %+v, %v", cals, err)
	}
}

// A row the reader cannot scan fails with the package's prefix, like every
// other database error.
func TestScanErrorsArePrefixed(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	d.exec(`INSERT INTO {calendars} (principaluri, uri, calendarorder) VALUES ('principals/users/alice', 'x', 'not a number')`)
	_, err := d.open().Calendars(context.Background())
	if err == nil || !strings.HasPrefix(err.Error(), "nextcloud: ") {
		t.Errorf("err = %v", err)
	}
}

func TestPublicSharesMarked(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	archive := d.calendar("principals/users/alice", "archive", nil)
	// A public link: the owner's principal, access 4, a public URI.
	d.share("principals/users/alice", "calendar", 4, archive, "zkBB6EzoxW4eWdn8", nil)
	// A federated share: a remote principal with a token.
	d.share("principals/remote-users/Ym9iQGV4YW1wbGUub3Jn", "calendar", 3, archive, nil, "f00ba7")
	// A remote principal without a token is federated too.
	d.share("principals/remote-users/Y2Fyb2xAZXhhbXBsZS5vcmc", "calendar", 2, archive, nil, nil)

	shares, err := d.open().Shares(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []source.Share{
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: user("alice"), Access: source.ReadOnly, Public: true},
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: user("alice"), Access: source.ReadOnly, Public: true, Federated: true},
		{Kind: source.ResourceCalendar, ResourceID: "1", Target: user("alice"), Access: source.ReadWrite, Public: true, Federated: true},
	}
	if !reflect.DeepEqual(shares, want) {
		t.Errorf("shares =\n%+v\nwant\n%+v", shares, want)
	}
}

func TestNonUserPrincipalsAreSkipped(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	work := d.calendar("principals/users/alice", "work", nil)
	d.calendar("principals/calendar-rooms/db-3", "room-3", nil)
	d.addressBook("principals/circles/c1", "team")
	d.exec(`INSERT INTO {calendarsubscriptions} (principaluri, uri, source) VALUES ('principals/calendar-rooms/db-3', 'feed', 'https://x.invalid')`)
	d.share("principals/circles/c1", "calendar", 2, work, nil, nil)

	r := d.open()
	ctx := context.Background()
	cals, err := r.Calendars(ctx)
	if err != nil || len(cals) != 1 || cals[0].URI != "work" {
		t.Errorf("calendars = %+v, %v", cals, err)
	}
	books, err := r.AddressBooks(ctx)
	if err != nil || len(books) != 0 {
		t.Errorf("address books = %+v, %v", books, err)
	}
	subs, err := r.Subscriptions(ctx)
	if err != nil || len(subs) != 0 {
		t.Errorf("subscriptions = %+v, %v", subs, err)
	}
	shares, err := r.Shares(ctx)
	if err != nil || len(shares) != 0 {
		t.Errorf("shares = %+v, %v", shares, err)
	}
	other := "only users own data here"
	want := []source.Skipped{
		{What: "calendar", Owner: "principals/calendar-rooms/db-3", Name: "room-3", Detail: other},
		{What: "subscription", Owner: "principals/calendar-rooms/db-3", Name: "feed", Detail: other},
		{What: "address book", Owner: "principals/circles/c1", Name: "team", Detail: other},
		{What: "share", Owner: "alice", Name: "work", Detail: "to principals/circles/c1; only users and groups can receive a share"},
	}
	if got := skipped(t, r); !reflect.DeepEqual(got, want) {
		t.Errorf("skipped =\n%+v\nwant\n%+v", got, want)
	}
}

func TestAppTokensOnlyPermanent(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	for i, typ := range []int{0, 1, 2, 1} {
		last := any(1796914610 + i)
		if i == 3 {
			last = 0
		}
		d.exec(`INSERT INTO {authtoken} (uid, login_name, name, token, type, last_activity) VALUES (?, ?, ?, ?, ?, ?)`,
			"alice", "alice", fmt.Sprintf("token %d", i), fmt.Sprintf("digest-%d", i), typ, last)
	}
	tokens, err := d.open().AppTokens(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []source.AppToken{
		{User: "alice", Name: "token 1", Digest: "digest-1", LastActivity: time.Unix(1796914611, 0).UTC()},
		{User: "alice", Name: "token 3", Digest: "digest-3"},
	}
	if !reflect.DeepEqual(tokens, want) {
		t.Errorf("tokens = %+v, want %+v", tokens, want)
	}
}

func TestSkippedListsDelegationFederatedAbsence(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	d.exec(`INSERT INTO {dav_cal_proxy} (owner_id, proxy_id, permissions) VALUES
		('principals/users/alice', 'principals/users/bob', 3),
		('principals/users/alice', 'principals/users/carol', 1),
		('principals/users/bob', 'principals/users/carol', 2)`)
	d.exec(`INSERT INTO {calendars_federated} (display_name, uri, principaluri, remote_Url, token, shared_by, shared_by_display_name, components, permissions)
		VALUES ('Team', 'team_shared_by_x', 'principals/users/alice', 'https://other.invalid/remote.php/dav/remote-calendars/abc', 't', 'x@other.invalid', 'X', 'VEVENT', 1)`)
	d.exec(`INSERT INTO {dav_absence} (user_id, first_day, last_day, status, message) VALUES ('bob', '2026-12-20', '2027-01-03', 'Holidays', 'Back in January')`)

	want := []source.Skipped{
		{What: "calendar delegation", Owner: "alice", Name: "bob", Detail: "read and write; set it up again in the new service"},
		{What: "calendar delegation", Owner: "alice", Name: "carol", Detail: "read; set it up again in the new service"},
		{What: "calendar delegation", Owner: "bob", Name: "carol", Detail: "write; set it up again in the new service"},
		{What: "federated calendar", Owner: "alice", Name: "Team", Detail: "shared by x@other.invalid from https://other.invalid/remote.php/dav/remote-calendars/abc"},
		{What: "out-of-office", Owner: "bob", Name: "2026-12-20 to 2027-01-03", Detail: "Holidays"},
	}
	if got := skipped(t, d.open()); !reflect.DeepEqual(got, want) {
		t.Errorf("skipped =\n%+v\nwant\n%+v", got, want)
	}
}

func TestMissingOptionalTablesAreNotErrors(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	// The tables and the token column came with later versions.
	d.exec(`DROP TABLE {dav_cal_proxy}`)
	d.exec(`DROP TABLE {calendars_federated}`)
	d.exec(`DROP TABLE {dav_absence}`)
	d.exec(`ALTER TABLE {dav_shares} DROP COLUMN token`)
	work := d.calendar("principals/users/alice", "work", nil)
	d.exec(`INSERT INTO {dav_shares} (principaluri, type, access, resourceid, publicuri) VALUES ('principals/users/alice', 'calendar', 4, ?, 'pub')`, work)
	d.exec(`INSERT INTO {dav_shares} (principaluri, type, access, resourceid) VALUES ('principals/users/bob', 'calendar', 2, ?)`, work)

	r := d.open()
	if got := skipped(t, r); len(got) != 0 {
		t.Errorf("skipped = %+v", got)
	}
	shares, err := r.Shares(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(shares) != 2 || !shares[0].Public || shares[1].Public || shares[1].Target != user("bob") {
		t.Errorf("shares = %+v", shares)
	}

	// A table every supported version has is not optional.
	d.exec(`DROP TABLE {authtoken}`)
	if _, err := r.AppTokens(context.Background()); err == nil {
		t.Error("a missing authtoken table was not an error")
	}
}

func TestTablePrefix(t *testing.T) {
	d := newTestDB(t, "nc_")
	d.exec(`INSERT INTO {users} (uid, displayname) VALUES ('alice', 'Alice')`)
	d.exec(`INSERT INTO {dav_cal_proxy} (owner_id, proxy_id, permissions) VALUES ('principals/users/alice', 'principals/users/bob', 1)`)
	r := d.open()
	users, err := r.Users(context.Background())
	if err != nil || len(users) != 1 || users[0].ID != "alice" {
		t.Errorf("users = %+v, %v", users, err)
	}
	if got := skipped(t, r); len(got) != 1 || got[0].What != "calendar delegation" {
		t.Errorf("skipped = %+v", got)
	}

	// The default prefix finds no tables here.
	def, err := Open(context.Background(), SQLite, d.path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = def.Close() }()
	if _, err := def.Users(context.Background()); err == nil {
		t.Error("the default prefix read a database with another prefix")
	}
	if _, err := Open(context.Background(), SQLite, d.path, WithTablePrefix("oc_; DROP")); err == nil {
		t.Error("a prefix with SQL in it was accepted")
	}
}

func TestObjectBytesUnchanged(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	cal := d.calendar("principals/users/alice", "personal", nil)
	event := []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Test//EN\r\nBEGIN:VEVENT\r\nUID:bytes-1\r\n" +
		"SUMMARY:Besprechung über Änderungen – ein sehr langer Titel\r\n  der auf zwei Zeilen gefaltet ist\r\n" +
		"DESCRIPTION:Zeile eins\\nZeile zwei 日本語 🎉\r\nDTSTART:20261210T090000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n")
	d.object(cal, 0, "besprechung.ics", event, nil)
	book := d.addressBook("principals/users/alice", "contacts")
	card := []byte("BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-1\r\nFN:Jürgen Groß\r\nNOTE:a long note that is\r\n  folded\r\nEND:VCARD\r\n")
	d.exec(`INSERT INTO {cards} (addressbookid, uri, carddata, etag, size, uid) VALUES (?, 'card-1.vcf', ?, 'e', ?, 'card-1')`, book, card, len(card))

	r := d.open()
	ctx := context.Background()
	var got []source.Object
	if err := r.CalendarObjects(ctx, "1", func(o source.Object) error { got = append(got, o); return nil }); err != nil {
		t.Fatal(err)
	}
	want := []source.Object{{URI: "besprechung.ics", Data: event, Type: "VEVENT", UID: "uid-besprechung.ics", ETag: "etag-besprechung.ics", Size: int64(len(event))}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("objects =\n%+v\nwant\n%+v", got, want)
	}
	var cards []source.Card
	if err := r.Cards(ctx, "1", func(c source.Card) error { cards = append(cards, c); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || !bytes.Equal(cards[0].Data, card) || cards[0].URI != "card-1.vcf" || cards[0].Size != int64(len(card)) {
		t.Errorf("cards = %+v", cards)
	}
	books, err := r.AddressBooks(ctx)
	if err != nil || len(books) != 1 || books[0].ID != "1" || books[0].Owner != user("alice") || books[0].URI != "contacts" {
		t.Errorf("address books = %+v, %v", books, err)
	}
}

func TestLargeObjectStreams(t *testing.T) {
	d := newTestDB(t, DefaultTablePrefix)
	cal := d.calendar("principals/users/alice", "big", nil)
	big := []byte("BEGIN:VCALENDAR\r\nX-BLOB:" + strings.Repeat("X", 5<<20) + "\r\nEND:VCALENDAR\r\n")
	d.object(cal, 0, "big.ics", big, nil)
	tx, err := d.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := tx.Prepare(`INSERT INTO oc_calendarobjects (calendarid, calendartype, uri, calendardata, etag, size, uid) VALUES (?, 0, ?, ?, 'e', ?, ?)`)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 5000 {
		data := ical(fmt.Sprint(i))
		if _, err := stmt.Exec(cal, fmt.Sprintf("e%04d.ics", i), data, len(data), fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	r := d.open()
	ctx := context.Background()
	n := 0
	err = r.CalendarObjects(ctx, "1", func(o source.Object) error {
		if n == 0 && !bytes.Equal(o.Data, big) {
			return errors.New("the large object changed")
		}
		if int64(len(o.Data)) != o.Size {
			return fmt.Errorf("%s: %d bytes, size %d", o.URI, len(o.Data), o.Size)
		}
		n++
		return nil
	})
	if err != nil || n != 5001 {
		t.Fatalf("read %d objects, %v", n, err)
	}

	// The callback sees one object at a time and can stop the read.
	stop := errors.New("stop")
	calls := 0
	err = r.CalendarObjects(ctx, "1", func(source.Object) error { calls++; return stop })
	if !errors.Is(err, stop) || calls != 1 {
		t.Errorf("after stop: %d calls, %v", calls, err)
	}
}

// readAll reads everything a run reads.
func readAll(t *testing.T, r *Reader) {
	t.Helper()
	ctx := context.Background()
	if _, err := r.Users(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Groups(ctx); err != nil {
		t.Fatal(err)
	}
	cals, err := r.Calendars(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cals {
		if err := r.CalendarObjects(ctx, c.ID, func(source.Object) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	books, err := r.AddressBooks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range books {
		if err := r.Cards(ctx, b.ID, func(source.Card) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Subscriptions(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Shares(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AppTokens(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Skipped(ctx); err != nil {
		t.Fatal(err)
	}
}

func dirState(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = fmt.Sprintf("%s %d %x", info.ModTime().Format(time.RFC3339Nano), info.Size(), raw)
	}
	return out
}

func TestSQLiteOpenIsReadOnly(t *testing.T) {
	t.Run("file unchanged", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "test", "nextcloud", "dumps", "35-sqlite.db"))
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "owncloud.db")
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-time.Hour).Truncate(time.Second)
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		before := dirState(t, dir)
		r, err := Open(context.Background(), SQLite, path)
		if err != nil {
			t.Fatal(err)
		}
		readAll(t, r)
		if _, err := r.db.Exec(`CREATE TABLE written (a)`); err == nil {
			t.Error("the database is writable")
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		after := dirState(t, dir)
		if !reflect.DeepEqual(keys(after), keys(before)) {
			t.Errorf("files before %v, after %v", keys(before), keys(after))
		}
		if after["owncloud.db"] != before["owncloud.db"] {
			t.Error("the database file changed: its bytes or its modification time")
		}
	})

	t.Run("committed rows in the WAL", func(t *testing.T) {
		d := newTestDB(t, DefaultTablePrefix)
		d.db.SetMaxOpenConns(1)
		for _, p := range []string{"PRAGMA journal_mode=WAL", "PRAGMA wal_autocheckpoint=0"} {
			if _, err := d.db.Exec(p); err != nil {
				t.Fatal(err)
			}
		}
		// The writer stays open, as a running Nextcloud would, so the
		// rows stay in the -wal file and are not checkpointed.
		d.exec(`INSERT INTO {users} (uid, displayname) VALUES ('alice', 'Alice'), ('bob', 'Bob')`)
		if info, err := os.Stat(d.path + "-wal"); err != nil || info.Size() == 0 {
			t.Fatalf("no WAL with rows: %v", err)
		}
		r := d.open()
		users, err := r.Users(context.Background())
		if err != nil || len(users) != 2 {
			t.Errorf("users = %+v, %v", users, err)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nope.db")
		if _, err := Open(context.Background(), SQLite, path); err == nil {
			t.Error("a missing database file was opened")
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Open created %s: %v", path, err)
		}
	})
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
