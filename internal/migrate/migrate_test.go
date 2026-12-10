package migrate

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LukasHirt/groupkit/store"

	"github.com/owncloud/ocis-groupware/internal/migrate/idmap"
	"github.com/owncloud/ocis-groupware/internal/migrate/source"
	"github.com/owncloud/ocis-groupware/internal/sharing"
)

func small() *fakeSource {
	return &fakeSource{
		users:  []source.User{user("alice"), user("bob")},
		groups: []source.Group{{ID: "team", Members: []string{"alice", "bob"}}},
		cals: []source.Calendar{
			{ID: "1", Owner: userP("alice"), URI: "work", DisplayName: "Work", Color: "#112233", Order: 3, Timezone: ""},
		},
		objects: map[string][]source.Object{"1": {
			{URI: "a.ics", Data: ics("a", "A")},
			{URI: "b.ics", Data: ics("b", "B")},
		}},
		books: []source.AddressBook{{ID: "7", Owner: userP("alice"), URI: "contacts", DisplayName: "Contacts"}},
		cards: map[string][]source.Card{"7": {{URI: "c.vcf", Data: vcf("c", "Carl")}}},
		shares: []source.Share{
			{Kind: source.ResourceCalendar, ResourceID: "1", Target: userP("bob"), Access: source.ReadWrite},
			{Kind: source.ResourceCalendar, ResourceID: "1", Target: source.Principal{Kind: source.PrincipalGroup, Name: "team"}, Access: source.ReadOnly},
		},
	}
}

func runIt(t *testing.T, e *env, src Source, mut func(*Config)) *Report {
	t.Helper()
	cfg := e.config(src, csvMapper(t, []string{"alice", "bob"}, []string{"team"}))
	if mut != nil {
		mut(&cfg)
	}
	rep, err := Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

var importedAt = time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)

func TestRunCopiesCollectionsObjectsAndShares(t *testing.T) {
	e := newEnv(t, "s")
	rep := runIt(t, e, small(), func(c *Config) { c.Now = func() time.Time { return importedAt } })

	p, err := e.reg.Get("migrated-ocis-alice")
	if err != nil || p.Username != "alice" || p.Sub != "" || p.DisplayName != "Alice" {
		t.Fatalf("principal = %+v, %v", p, err)
	}
	ref := store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindCalendar, Name: "work"}
	c, err := e.st.GetCollection(context.Background(), ref)
	if err != nil || c.Props.DisplayName != "Work" || c.Props.Color != "#112233" || c.Props.Order != 3 {
		t.Fatalf("collection = %+v, %v", c, err)
	}
	o, err := e.st.GetObject(context.Background(), ref, "b.ics")
	if err != nil || string(o.Data) != string(ics("b", "B")) || o.UID != "b" {
		t.Fatalf("object = %+v, %v", o, err)
	}
	if _, err := e.st.GetObject(context.Background(), store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindAddressBook, Name: "contacts"}, "c.vcf"); err != nil {
		t.Fatal(err)
	}
	// No default "personal" calendar is added next to the migrated ones.
	cals, _ := e.st.ListCollections(context.Background(), "migrated-ocis-alice", store.KindCalendar)
	if len(cals) != 1 {
		t.Fatalf("%d calendars, want only the migrated one", len(cals))
	}

	members := e.shares.Members(ref)
	if len(members) != 2 || members[0] != (sharing.Member{Type: sharing.User, ID: "ocis-bob", Name: "Bob", Access: sharing.ReadWrite}) ||
		members[1] != (sharing.Member{Type: sharing.Group, ID: "ocis-team", Name: "team", Access: sharing.Read}) {
		t.Fatalf("members = %+v", members)
	}
	id, _ := e.reg.Identity("migrated-ocis-bob")
	// bob was in the classic group "team", but that is not carried over.
	if id.OCISID != "ocis-bob" || len(id.Groups) != 0 || !id.At.Equal(importedAt) {
		t.Fatalf("identity = %+v", id)
	}
	if rep.Totals.ObjectsAdded != 3 || rep.Totals.Shares != 2 || rep.Totals.Collections != 2 || rep.Totals.Problems != 0 {
		t.Fatalf("totals = %+v", rep.Totals)
	}
}

func TestRerunChangesNothing(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	runIt(t, e, src, nil)
	before := snapshot(t, e.dir)

	e.open(t, "s") // a new process
	rep := runIt(t, e, src, nil)
	if after := snapshot(t, e.dir); after != before {
		t.Fatalf("a rerun changed the data directory:\n%s\n---\n%s", before, after)
	}
	tt := rep.Totals
	if tt.ObjectsAdded != 0 || tt.Shares != 0 || tt.Tokens != 0 {
		t.Fatalf("totals = %+v, want nothing new", tt)
	}
	for _, u := range rep.Users {
		if u.Status != StatusExisting {
			t.Errorf("%s: %s", u.Login, u.Status)
		}
	}
}

func TestRerunAddsOnlyWhatIsNew(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	runIt(t, e, src, nil)
	src.objects["1"] = append(src.objects["1"], source.Object{URI: "c.ics", Data: ics("c", "C")})
	rep := runIt(t, e, src, nil)
	if rep.Totals.ObjectsAdded != 1 {
		t.Fatalf("totals = %+v, want one new object", rep.Totals)
	}
	if c := rep.Users[0].Calendars[0]; c.Objects.Unchanged != 2 {
		t.Fatalf("calendar = %+v", c)
	}
}

func TestRerunKeepsEditedObjects(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	runIt(t, e, src, nil)
	ref := store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindCalendar, Name: "work"}
	edited := ics("a", "edited in the new service")
	if _, err := e.st.PutObject(context.Background(), ref, "a.ics", edited, store.PutOptions{UID: "a"}); err != nil {
		t.Fatal(err)
	}
	rep := runIt(t, e, src, nil)
	o, _ := e.st.GetObject(context.Background(), ref, "a.ics")
	if string(o.Data) != string(edited) {
		t.Fatal("the rerun overwrote an object changed since")
	}
	if c := rep.Users[0].Calendars[0]; c.Objects.Different != 1 || c.Objects.Unchanged != 1 {
		t.Fatalf("calendar = %+v", c)
	}
}

func TestDryRunWritesNothingAndPredictsTheRun(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.tokens = []source.AppToken{{User: "alice", Name: "Phone", Digest: strings.Repeat("ab", 64)}}
	before := snapshot(t, e.dir)
	dry := runIt(t, e, src, func(c *Config) { c.DryRun = true })
	if after := snapshot(t, e.dir); after != before {
		t.Fatalf("a dry run wrote files:\n%s", after)
	}
	if len(e.reg.ListPrincipals(context.Background())) != 0 {
		t.Fatal("a dry run created a principal")
	}
	real := runIt(t, e, src, nil)
	dry.DryRun = false
	var a, b strings.Builder
	if err := dry.WriteJSON(&a); err != nil {
		t.Fatal(err)
	}
	if err := real.WriteJSON(&b); err != nil {
		t.Fatal(err)
	}
	if a.String() != b.String() {
		t.Fatalf("the dry run predicted something else:\n%s\n---\n%s", a.String(), b.String())
	}
}

func TestPerUserRun(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.cals = append(src.cals, source.Calendar{ID: "2", Owner: userP("bob"), URI: "projects"})
	src.objects["2"] = []source.Object{{URI: "p.ics", Data: ics("p", "P")}}
	src.shares = append(src.shares, source.Share{Kind: source.ResourceCalendar, ResourceID: "2", Target: userP("alice"), Access: source.ReadOnly})
	rep := runIt(t, e, src, func(c *Config) { c.Users = []string{"bob"} })

	if len(rep.Users) != 1 || rep.Users[0].Login != "bob" {
		t.Fatalf("users = %+v", rep.Users)
	}
	if _, err := e.reg.Get("migrated-ocis-alice"); !errors.Is(err, errNotFound) {
		t.Fatalf("alice was migrated in a run for bob: %v", err)
	}
	ref := store.CollectionRef{Owner: "migrated-ocis-bob", Kind: store.KindCalendar, Name: "projects"}
	if m := e.shares.Members(ref); len(m) != 1 || m[0].ID != "ocis-alice" {
		t.Fatalf("members = %+v", m)
	}
	// A second run for alice completes the picture without touching bob.
	runIt(t, e, src, func(c *Config) { c.Users = []string{"alice"} })
	if m := e.shares.Members(store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindCalendar, Name: "work"}); len(m) != 2 {
		t.Fatalf("members = %+v", m)
	}
}

func TestUnknownUserIsAnError(t *testing.T) {
	e := newEnv(t, "s")
	_, err := Run(context.Background(), func() Config {
		c := e.config(small(), csvMapper(t, nil, nil))
		c.Users = []string{"nobody"}
		return c
	}())
	if err == nil || !strings.Contains(err.Error(), "nobody") {
		t.Fatalf("err = %v", err)
	}
}

func TestUnmappedDisabledAndTakenUsersAreSkipped(t *testing.T) {
	e := newEnv(t, "s")
	if _, _, err := e.reg.Provision(context.Background(), "sub-x", "dave", "Dave"); err != nil {
		t.Fatal(err)
	}
	src := &fakeSource{
		users: []source.User{user("alice"), user("carol"), user("dave"), {ID: "erin", Enabled: false}, user("frank")},
		cals: []source.Calendar{
			{ID: "1", Owner: userP("carol"), URI: "c"}, {ID: "2", Owner: userP("dave"), URI: "d"},
		},
		objects: map[string][]source.Object{"1": {{URI: "x.ics", Data: ics("x", "X")}}, "2": {{URI: "y.ics", Data: ics("y", "Y")}}},
	}
	// carol and frank are unknown to oCIS; dave's name is held by a user who
	// signed in already (with another oCIS id).
	m := csvMapper(t, []string{"alice", "dave"}, nil)
	rep, err := Run(context.Background(), e.config(src, m))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, u := range rep.Users {
		got[u.Login] = u.Status + ": " + u.Reason
	}
	for login, want := range map[string]string{"carol": "no oCIS user", "erin": "disabled", "dave": "belongs to another user", "frank": "no oCIS user"} {
		if g := got[login]; !strings.Contains(g, want) || !strings.HasPrefix(g, StatusSkipped) {
			t.Errorf("%s: %q, want skipped with %q", login, g, want)
		}
	}
	if len(rep.Unmapped) != 2 || rep.Unmapped[0].ID != "carol" || rep.Unmapped[1].ID != "frank" {
		t.Fatalf("unmapped = %+v", rep.Unmapped)
	}
	if rep.Totals.ObjectsAdded != 0 {
		t.Fatalf("objects were copied for skipped users: %+v", rep.Totals)
	}
}

func TestSignedInUserKeepsTheirOwnerAndData(t *testing.T) {
	e := newEnv(t, "s")
	ctx := context.Background()
	if _, _, err := e.reg.Provision(ctx, "sub-alice", "alice", "Alice"); err != nil {
		t.Fatal(err)
	}
	if err := e.reg.SetIdentity(ctx, "sub-alice", principalsIdentity("ocis-alice")); err != nil {
		t.Fatal(err)
	}
	rep := runIt(t, e, small(), nil)
	if rep.Users[0].Owner != "sub-alice" || rep.Users[0].Status != StatusExisting {
		t.Fatalf("alice = %+v", rep.Users[0])
	}
	if _, err := e.st.GetObject(ctx, store.CollectionRef{Owner: "sub-alice", Kind: store.KindCalendar, Name: "work"}, "a.ics"); err != nil {
		t.Fatal(err)
	}
}

func TestObjectsTheEngineWouldRefuse(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	todo := []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//t//EN\r\nBEGIN:VTODO\r\nUID:t\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:t\r\nEND:VTODO\r\nEND:VCALENDAR\r\n")
	src.objects["1"] = []source.Object{
		{URI: "ok.ics", Data: ics("u1", "ok")},
		{URI: "todo.ics", Data: todo},
		{URI: "junk.ics", Data: []byte("not a calendar")},
		{URI: "twin.ics", Data: ics("u1", "same uid as ok")},
	}
	rep := runIt(t, e, src, nil)
	c := rep.Users[0].Calendars[0]
	if c.Objects.Added != 2 || c.Objects.Skipped != 1 || c.Objects.Failed != 1 {
		t.Fatalf("counts = %+v, problems %v", c.Objects, c.Problems)
	}
	if rep.Totals.Problems != 1 {
		t.Fatalf("totals = %+v", rep.Totals)
	}
	if _, err := e.st.GetObject(context.Background(), store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindCalendar, Name: "work"}, "twin.ics"); err != nil {
		t.Fatalf("an object with a duplicate UID was dropped: %v", err)
	}
}

func TestSharesToUnmappedRecipientsAndPublicLinks(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.shares = append(src.shares,
		source.Share{Kind: source.ResourceCalendar, ResourceID: "1", Target: userP("zed"), Access: source.ReadOnly},
		source.Share{Kind: source.ResourceCalendar, ResourceID: "1", Target: userP("alice"), Access: source.ReadOnly, Public: true},
		source.Share{Kind: source.ResourceCalendar, ResourceID: "1", Target: userP("alice"), Access: source.ReadOnly},
	)
	src.subs = []source.Subscription{{Owner: userP("alice"), URI: "holidays", DisplayName: "Holidays", Source: "https://example.org/h.ics"}}
	src.cals = append(src.cals,
		source.Calendar{ID: "9", Owner: source.Principal{Kind: source.PrincipalSystem, Name: "system"}, URI: birthdayCalendar},
		source.Calendar{ID: "10", Owner: userP("alice"), URI: birthdayCalendar})
	rep := runIt(t, e, src, nil)

	status := map[string]string{}
	for _, s := range rep.Shares {
		status[s.Grantee] = s.Status + " " + s.Reason
	}
	if !strings.HasPrefix(status["user zed"], StatusSkipped) || !strings.HasPrefix(status["user alice"], StatusSkipped) {
		t.Fatalf("shares = %+v", rep.Shares)
	}
	if !strings.Contains(status["user alice"], "owner") {
		t.Fatalf("share with the owner: %q", status["user alice"])
	}
	kinds := map[string]int{}
	for _, n := range rep.NotMigrated {
		kinds[n.What]++
	}
	if kinds["public link"] != 1 || kinds["subscription"] != 1 || kinds["birthday calendar"] != 2 {
		t.Fatalf("not migrated = %+v", rep.NotMigrated)
	}
	// A run for one user lists only that user's items.
	rep = runIt(t, e, src, func(c *Config) { c.Users = []string{"bob"} })
	if len(rep.NotMigrated) != 0 {
		t.Fatalf("not migrated for bob = %+v", rep.NotMigrated)
	}
}

func TestImportsTokensOnceByName(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.tokens = []source.AppToken{
		{User: "alice", Name: "Phone", Digest: strings.Repeat("ab", 64)},
		{User: "alice", Name: "Phone", Digest: strings.Repeat("cd", 64)},
		{User: "alice", Name: "Laptop", Digest: strings.Repeat("ef", 64)},
		{User: "alice", Name: "Broken", Digest: "xyz"},
	}
	rep := runIt(t, e, src, nil)
	if tk := rep.Users[0].Tokens; tk.Imported != 3 || tk.Failed != 1 {
		t.Fatalf("tokens = %+v", tk)
	}
	list, _ := e.reg.ListAppPasswords("migrated-ocis-alice")
	if len(list) != 3 {
		t.Fatalf("%d app passwords", len(list))
	}
	// The digests are gone once a token was used; a rerun finds them by name.
	rep = runIt(t, e, src, nil)
	if tk := rep.Users[0].Tokens; tk.Imported != 0 || tk.Existing != 3 {
		t.Fatalf("rerun tokens = %+v", tk)
	}
}

func TestWarnsWhenTokensCannotWork(t *testing.T) {
	e := newEnv(t, "")
	src := small()
	src.tokens = []source.AppToken{{User: "alice", Name: "Phone", Digest: strings.Repeat("ab", 64)}}
	rep := runIt(t, e, src, func(c *Config) { c.LegacyTokensEnabled = false })
	if len(rep.Warnings) != 1 || !strings.Contains(rep.Warnings[0], "GROUPWARE_LEGACY_TOKEN_SECRET") {
		t.Fatalf("warnings = %v", rep.Warnings)
	}
}

// byNameMapper reports the given groups as matched by display name.
type byNameMapper struct {
	Mapper
	groups []string
}

func (m byNameMapper) Map(ctx context.Context, users, groups []string) (idmap.Result, error) {
	res, err := m.Mapper.Map(ctx, users, groups)
	res.GroupsByName = m.groups
	return res, err
}

func TestReportListsGroupsMatchedByName(t *testing.T) {
	e := newEnv(t, "s")
	m := byNameMapper{Mapper: csvMapper(t, []string{"alice", "bob"}, []string{"team"}), groups: []string{"team"}}
	rep, err := Run(context.Background(), e.config(small(), m))
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	if err := rep.WriteText(&text); err != nil {
		t.Fatal(err)
	}
	if want := "Groups matched to oCIS by display name\n  team\n"; !strings.Contains(text.String(), want) {
		t.Fatalf("report lacks %q:\n%s", want, text.String())
	}
	// The share to the group is still written, and nobody gets its members.
	members := e.shares.Members(store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindCalendar, Name: "work"})
	if len(members) != 2 {
		t.Fatalf("members = %+v", members)
	}
	for _, owner := range []string{"migrated-ocis-alice", "migrated-ocis-bob"} {
		if id, _ := e.reg.Identity(owner); len(id.Groups) != 0 {
			t.Fatalf("%s has groups %+v", owner, id.Groups)
		}
	}
}

func TestGroupShareWithExcludedMemberIsCopiedAndReported(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.shares[1].ExcludedMembers = []string{"carol"}
	rep := runIt(t, e, namedSource{fakeSource: src, name: "Nextcloud"}, nil)

	// The service cannot leave one member out, so the whole group gets it.
	ref := store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindCalendar, Name: "work"}
	if !slices.ContainsFunc(e.shares.Members(ref), func(m sharing.Member) bool {
		return m.Type == sharing.Group && m.ID == "ocis-team" && m.Access == sharing.Read
	}) {
		t.Fatalf("members = %+v", e.shares.Members(ref))
	}
	want := NotMigrated{What: "group share removed by a member", Owner: "alice", Name: "work",
		Detail: "carol had removed the share to group team for themselves; the service shares it with the whole group"}
	if !slices.Contains(rep.NotMigrated, want) {
		t.Fatalf("not migrated = %+v", rep.NotMigrated)
	}
	var text strings.Builder
	if err := rep.WriteText(&text); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text.String(), "group share removed by a member alice/work: carol had removed") {
		t.Fatalf("the report does not name carol:\n%s", text.String())
	}

	// A share that is not written names nobody.
	e2 := newEnv(t, "s")
	rep = runIt(t, e2, namedSource{fakeSource: src, name: "Nextcloud"}, func(c *Config) {
		c.Mapper = csvMapper(t, []string{"alice", "bob"}, nil)
	})
	if slices.ContainsFunc(rep.NotMigrated, func(n NotMigrated) bool { return n.What == want.What }) {
		t.Fatalf("an unmapped group share names its members: %+v", rep.NotMigrated)
	}
}

// failingSource stops with an error after the given number of calendar
// objects, like a database connection that drops halfway.
type failingSource struct {
	*fakeSource
	after int
}

func (f failingSource) CalendarObjects(ctx context.Context, id string, fn func(source.Object) error) error {
	n := 0
	return f.fakeSource.CalendarObjects(ctx, id, func(o source.Object) error {
		if n == f.after {
			return errors.New("connection lost")
		}
		n++
		return fn(o)
	})
}

func TestRerunAfterPartialRunCopiesOnlyMissing(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.objects["1"] = append(src.objects["1"], source.Object{URI: "c.ics", Data: ics("c", "C")})
	cfg := e.config(failingSource{fakeSource: src, after: 1}, csvMapper(t, []string{"alice", "bob"}, []string{"team"}))
	if _, err := Run(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "connection lost") {
		t.Fatalf("err = %v", err)
	}
	ref := store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindCalendar, Name: "work"}
	if objs, _ := e.st.ListObjects(context.Background(), ref, store.ListOptions{}); len(objs) != 1 {
		t.Fatalf("the failed run left %d objects, want 1", len(objs))
	}

	e.open(t, "s")
	rep := runIt(t, e, src, nil)
	u := rep.Users[0]
	if u.Login != "alice" || u.Status != StatusExisting {
		t.Fatalf("user = %+v", u)
	}
	if c := u.Calendars[0]; c.Status != StatusExisting || c.Objects.Added != 2 || c.Objects.Unchanged != 1 {
		t.Fatalf("calendar = %+v", c)
	}
	if b := u.AddressBooks[0]; b.Status != StatusCreated || b.Objects.Added != 1 {
		t.Fatalf("address book = %+v", b)
	}
	if rep.Totals.Shares != 2 || rep.Totals.Problems != 0 {
		t.Fatalf("totals = %+v", rep.Totals)
	}
	for _, name := range []string{"a.ics", "b.ics", "c.ics"} {
		if _, err := e.st.GetObject(context.Background(), ref, name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestUnusualUserNamesMapThroughCSV(t *testing.T) {
	const (
		mail  = "Alice.Smith@example.org"
		space = "user with space"
		uuid  = "5b1f3c0e-8d2a-4e6b-9f7c-1a2b3c4d5e6f"
	)
	e := newEnv(t, "s")
	src := &fakeSource{
		users: []source.User{
			{ID: mail, DisplayName: "Alice Smith", Enabled: true},
			{ID: space, Enabled: true},
			{ID: uuid, DisplayName: "Lena LDAP", Enabled: true},
		},
		cals: []source.Calendar{
			{ID: "1", Owner: userP(mail), URI: "personal"},
			{ID: "2", Owner: userP(space), URI: "personal"},
			{ID: "3", Owner: userP(uuid), URI: "personal"},
		},
		objects: map[string][]source.Object{
			"1": {{URI: "a.ics", Data: ics("a", "A")}},
			"2": {{URI: "b.ics", Data: ics("b", "B")}},
			"3": {{URI: "c.ics", Data: ics("c", "C")}},
		},
		shares: []source.Share{{Kind: source.ResourceCalendar, ResourceID: "1", Target: userP(uuid), Access: source.ReadWrite}},
		tokens: []source.AppToken{{User: space, Name: "Phone", Digest: strings.Repeat("ab", 64)}},
	}
	m := idmap.New()
	csv := "classic_id,ocis_id\n" + mail + ",u-alice\n\"" + space + "\",u-space\n" + uuid + ",u-lena\n"
	if err := m.LoadUsersCSV(strings.NewReader(csv)); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(context.Background(), e.config(namedSource{fakeSource: src, name: "Nextcloud"}, m))
	if err != nil {
		t.Fatal(err)
	}
	for login, ocisID := range map[string]string{mail: "u-alice", space: "u-space", uuid: "u-lena"} {
		p, err := e.reg.Get("migrated-" + ocisID)
		if err != nil || p.Username != login {
			t.Errorf("%s: principal %+v, %v", login, p, err)
		}
		ref := store.CollectionRef{Owner: "migrated-" + ocisID, Kind: store.KindCalendar, Name: "personal"}
		if objs, _ := e.st.ListObjects(context.Background(), ref, store.ListOptions{}); len(objs) != 1 {
			t.Errorf("%s: %d objects", login, len(objs))
		}
	}
	if m := e.shares.Members(store.CollectionRef{Owner: "migrated-u-alice", Kind: store.KindCalendar, Name: "personal"}); len(m) != 1 || m[0].ID != "u-lena" {
		t.Fatalf("members = %+v", m)
	}
	if list, _ := e.reg.ListAppPasswords("migrated-u-space"); len(list) != 1 {
		t.Fatalf("app passwords of %q = %+v", space, list)
	}
	var text strings.Builder
	if err := rep.WriteText(&text); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"User " + mail + " (owner migrated-u-alice): created",
		"User " + space + " (owner migrated-u-space): created",
		"User " + uuid + " (owner migrated-u-lena): created",
		"calendar " + mail + "/personal with user " + uuid + " (read-write): created",
	} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, text.String())
		}
	}
	if rep.Totals.Problems != 0 || len(rep.Unmapped) != 0 {
		t.Fatalf("totals = %+v, unmapped = %+v", rep.Totals, rep.Unmapped)
	}
}

func TestSecondSourceTokensWarn(t *testing.T) {
	e := newEnv(t, "s")
	classicSrc := small()
	classicSrc.tokens = []source.AppToken{{User: "alice", Name: "Phone", Digest: strings.Repeat("ab", 64)}}
	rep := runIt(t, e, classicSrc, nil)
	if len(rep.Warnings) != 0 {
		t.Fatalf("first run warnings = %v", rep.Warnings)
	}
	// A rerun of the same source finds its own tokens and does not warn.
	if rep = runIt(t, e, classicSrc, nil); len(rep.Warnings) != 0 {
		t.Fatalf("rerun warnings = %v", rep.Warnings)
	}

	nc := small()
	nc.tokens = []source.AppToken{
		{User: "alice", Name: "Thunderbird", Digest: strings.Repeat("cd", 64)},
		// The same name as the classic token, which is no reason to skip it.
		{User: "alice", Name: "Phone", Digest: strings.Repeat("12", 64)},
		{User: "bob", Name: "Laptop", Digest: strings.Repeat("ef", 64)},
	}
	src := namedSource{fakeSource: nc, name: "Nextcloud"}
	for _, dry := range []bool{true, false} {
		rep = runIt(t, e, src, func(c *Config) { c.DryRun = dry })
		want := "user alice (owner migrated-ocis-alice) already has app tokens imported from another installation that were never used; " +
			"only one GROUPWARE_LEGACY_TOKEN_SECRET can be set, so either those or the Nextcloud tokens will not sign in"
		if len(rep.Warnings) != 1 || rep.Warnings[0] != want {
			t.Fatalf("dry run %v: warnings = %q", dry, rep.Warnings)
		}
		if rep.Totals.Tokens != 3 {
			t.Fatalf("dry run %v: totals = %+v", dry, rep.Totals)
		}
	}
	if list, _ := e.reg.ListAppPasswords("migrated-ocis-alice"); len(list) != 3 {
		t.Fatalf("alice has %d app passwords, want all three", len(list))
	}
	// A rerun of the second source finds its tokens by digest.
	rep = runIt(t, e, src, nil)
	if tk := rep.Users[0].Tokens; tk.Imported != 0 || tk.Existing != 2 {
		t.Fatalf("rerun tokens of alice = %+v", tk)
	}
	// A token that signed in once has a bcrypt hash and needs no secret any
	// more, so it does not count.
	e2 := newEnv(t, "s")
	used := small()
	sum := sha512.Sum512([]byte("classic-token" + "s"))
	used.tokens = []source.AppToken{{User: "alice", Name: "Phone", Digest: hex.EncodeToString(sum[:])}}
	runIt(t, e2, used, nil)
	if _, err := e2.reg.VerifyBasic(context.Background(), "alice", "classic-token"); err != nil {
		t.Fatal(err)
	}
	// Its digest is gone, so a rerun finds it by name.
	if tk := runIt(t, e2, used, nil).Users[0].Tokens; tk.Imported != 0 || tk.Existing != 1 {
		t.Fatalf("rerun after a sign-in: tokens = %+v", tk)
	}
	if rep = runIt(t, e2, src, nil); len(rep.Warnings) != 0 {
		t.Fatalf("warnings after the classic token was used = %v", rep.Warnings)
	}
}

func vtodo(uid string) []byte {
	return []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//test//EN\r\nBEGIN:VTODO\r\nUID:" + uid +
		"\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Task\r\nEND:VTODO\r\nEND:VCALENDAR\r\n")
}

func TestTaskListsAreNotCreated(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.cals = append(src.cals,
		// Tasks only: an events calendar made from it would stay one after
		// tasks are supported, since a rerun keeps the target's metadata.
		source.Calendar{ID: "2", Owner: userP("alice"), URI: "tasks", Components: []string{"VTODO"}},
		// Events and tasks: created, the tasks skipped as before.
		source.Calendar{ID: "3", Owner: userP("alice"), URI: "mixed", Components: []string{"VEVENT", "VTODO"}},
	)
	src.objects["2"] = []source.Object{{URI: "t1.ics", Data: vtodo("t1")}, {URI: "t2.ics", Data: vtodo("t2")}}
	src.objects["3"] = []source.Object{{URI: "e.ics", Data: ics("e", "E")}, {URI: "t3.ics", Data: vtodo("t3")}}
	src.shares = append(src.shares, source.Share{Kind: source.ResourceCalendar, ResourceID: "2", Target: userP("bob"), Access: source.ReadOnly})
	for _, dry := range []bool{true, false} {
		rep := runIt(t, e, src, func(c *Config) { c.DryRun = dry })
		want := NotMigrated{What: "task list", Owner: "alice", Name: "tasks", Detail: "2 tasks; the service does not support tasks yet"}
		if !slices.Contains(rep.NotMigrated, want) {
			t.Fatalf("dry run %v: not migrated = %+v", dry, rep.NotMigrated)
		}
		var names []string
		for _, c := range rep.Users[0].Calendars {
			names = append(names, c.Name)
		}
		if !slices.Equal(names, []string{"work", "mixed"}) {
			t.Fatalf("dry run %v: calendars = %v", dry, names)
		}
		if c := rep.Users[0].Calendars[1]; c.Objects.Added != 1 || c.Objects.Skipped != 1 {
			t.Fatalf("dry run %v: mixed = %+v", dry, c)
		}
		i := slices.IndexFunc(rep.Shares, func(s ShareReport) bool { return s.Collection == "tasks" })
		if i < 0 || rep.Shares[i].Status != StatusSkipped {
			t.Fatalf("dry run %v: shares = %+v", dry, rep.Shares)
		}
	}
	if _, err := e.st.GetCollection(context.Background(), store.CollectionRef{Owner: "migrated-ocis-alice", Kind: store.KindCalendar, Name: "tasks"}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("the task list was created: %v", err)
	}
	// One task is counted in the singular.
	src.objects["2"] = src.objects["2"][:1]
	rep := runIt(t, e, src, nil)
	if !slices.Contains(rep.NotMigrated, NotMigrated{What: "task list", Owner: "alice", Name: "tasks", Detail: "1 task; the service does not support tasks yet"}) {
		t.Fatalf("not migrated = %+v", rep.NotMigrated)
	}
}
