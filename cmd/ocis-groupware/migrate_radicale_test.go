package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LukasHirt/groupkit/store"
	"github.com/LukasHirt/groupkit/store/filestore"

	"github.com/owncloud/ocis-groupware/internal/principals"
	"github.com/owncloud/ocis-groupware/internal/sharing"
)

// radicaleStorage is a storage folder of test/radicale: "csv" has a sharing
// database, "none" has none.
func radicaleStorage(kind string) string {
	return filepath.Join("..", "..", "test", "radicale", "storage", kind)
}

// radicaleArgs writes the CSV files that map the fixture's users and groups
// and returns the command line for the storage folder. carol stays unmapped.
func radicaleArgs(t *testing.T, kind string) []string {
	t.Helper()
	work := t.TempDir()
	users := filepath.Join(work, "users.csv")
	groups := filepath.Join(work, "groups.csv")
	if err := os.WriteFile(users, []byte("radicale_user,ocis_id\nalice,u-alice\nbob,u-bob\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(groups, []byte("team,g-team\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return []string{"admin", "migrate", "radicale", "--storage", radicaleStorage(kind), "--users", users, "--groups", groups}
}

func TestMigrateRadicaleUsageErrors(t *testing.T) {
	migrateEnv(t)
	for name, args := range map[string][]string{
		"no storage":             {"admin", "migrate", "radicale"},
		"empty storage":          {"admin", "migrate", "radicale", "--storage", ""},
		"database flag":          {"admin", "migrate", "radicale", "--storage", "x", "--db-type", "sqlite"},
		"table prefix":           {"admin", "migrate", "radicale", "--storage", "x", "--table-prefix", "oc_"},
		"bad sharing type":       {"admin", "migrate", "radicale", "--storage", "x", "--sharing-type", "sql"},
		"sharing path with auto": {"admin", "migrate", "radicale", "--storage", "x", "--sharing-path", "db.csv"},
		"sharing path with none": {"admin", "migrate", "radicale", "--storage", "x", "--sharing-type", "none", "--sharing-path", "db.csv"},
		"empty groups folder":    {"admin", "migrate", "radicale", "--storage", "x", "--groups-folder", ""},
		"stray argument":         {"admin", "migrate", "radicale", "--storage", "x", "alice"},
		"empty user":             {"admin", "migrate", "radicale", "--storage", "x", "--user", " "},
		"storage for classic":    {"admin", "migrate", "classic", "--db-type", "mysql", "--db-dsn", "x", "--storage", "x"},
	} {
		t.Run(name, func(t *testing.T) {
			code, _, stderr := runMain(t, args...)
			if code != 2 || !strings.Contains(stderr, "usage:") {
				t.Fatalf("code %d, stderr %q", code, stderr)
			}
		})
	}
}

func TestMigrateRadicaleUsageNamesTheCommand(t *testing.T) {
	migrateEnv(t)
	_, _, stderr := runMain(t, "admin", "migrate")
	for _, want := range []string{"migrate radicale --storage <dir>", "--sharing-type", "--sharing-path", "--groups-folder"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the usage does not mention %q:\n%s", want, stderr)
		}
	}
}

func TestMigrateRadicaleParsesTheSharingDatabase(t *testing.T) {
	for _, c := range []struct {
		args       []string
		kind, path string
		groups     string
	}{
		{nil, "auto", "", "GROUPS"},
		{[]string{"--sharing-type", "csv"}, "csv", "", "GROUPS"},
		{[]string{"--sharing-type", "files", "--sharing-path", "/srv/db"}, "files", "/srv/db", "GROUPS"},
		{[]string{"--sharing-type", "none", "--groups-folder", "TEAMS"}, "none", "", "TEAMS"},
	} {
		o, err := parseMigrate(append([]string{"radicale", "--storage", "/srv/radicale"}, c.args...))
		if err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if o.storage != "/srv/radicale" || string(o.sharingType) != c.kind || o.sharingPath != c.path || o.groupsFolder != c.groups {
			t.Errorf("%v: parsed %+v", c.args, o)
		}
	}
}

func TestMigrateRadicaleNeedsAWayToMapUsers(t *testing.T) {
	migrateEnv(t)
	code, _, stderr := runMain(t, "admin", "migrate", "radicale", "--storage", radicaleStorage("csv"))
	if code != 1 || !strings.Contains(stderr, "Radicale users cannot be mapped") || !strings.Contains(stderr, "--users") {
		t.Fatalf("code %d, stderr %q", code, stderr)
	}
}

func TestMigrateRadicaleRefusesWhileTheServiceHoldsTheDataDirectory(t *testing.T) {
	dir := migrateEnv(t)
	st, err := filestore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	code, _, stderr := runMain(t, radicaleArgs(t, "csv")...)
	if code != 1 || !strings.Contains(stderr, "stop the ocis-groupware service") {
		t.Fatalf("code %d, stderr %q", code, stderr)
	}
}

func TestMigrateRadicaleBadStorage(t *testing.T) {
	migrateEnv(t)
	args := radicaleArgs(t, "csv")
	args[4] = t.TempDir() // no collection-root
	code, _, stderr := runMain(t, args...)
	if code != 1 || !strings.Contains(stderr, "collection-root") {
		t.Fatalf("code %d, stderr %q", code, stderr)
	}
	// A sharing database that is not there.
	code, _, stderr = runMain(t, append(radicaleArgs(t, "none"), "--sharing-type", "csv")...)
	if code != 1 || !strings.Contains(stderr, "sharing") {
		t.Fatalf("missing csv: code %d, stderr %q", code, stderr)
	}
}

// openTarget opens the data directory the way the service does.
func openTarget(t *testing.T, dir string) (*filestore.Store, *principals.Registry, *sharing.Shares) {
	t.Helper()
	st, err := filestore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := principals.NewRegistry(dir, st, st.OwnerDir, discardLogger())
	if err != nil {
		t.Fatal(err)
	}
	shares, err := openShares(st, reg, discardLogger())
	if err != nil {
		t.Fatal(err)
	}
	reg.SetShares(shares)
	return st, reg, shares
}

// radicaleCollections checks what the fixture's users have after a run.
func radicaleCollections(t *testing.T, st store.Store) {
	t.Helper()
	ctx := context.Background()
	for _, c := range []struct {
		owner string
		kind  store.Kind
		name  string
		want  int
	}{
		{"migrated-u-alice", store.KindCalendar, "personal", 3},
		{"migrated-u-alice", store.KindCalendar, "work", 2},
		{"migrated-u-alice", store.KindAddressBook, "contacts", 2},
		{"migrated-u-bob", store.KindCalendar, "projects", 1},
		{"migrated-u-bob", store.KindAddressBook, "contacts", 1},
	} {
		objs, err := st.ListObjects(ctx, store.CollectionRef{Owner: c.owner, Kind: c.kind, Name: c.name}, store.ListOptions{})
		if err != nil {
			t.Errorf("%s/%s: %v", c.owner, c.name, err)
			continue
		}
		if len(objs) != c.want {
			t.Errorf("%s/%s holds %d objects, want %d", c.owner, c.name, len(objs), c.want)
		}
	}
	// alice/tasks holds only tasks and waits for tasks to be supported.
	if _, err := st.GetCollection(ctx, store.CollectionRef{Owner: "migrated-u-alice", Kind: store.KindCalendar, Name: "tasks"}); err == nil {
		t.Error("alice/tasks was copied")
	}
	personal, err := st.GetCollection(ctx, store.CollectionRef{Owner: "migrated-u-alice", Kind: store.KindCalendar, Name: "personal"})
	if err != nil {
		t.Fatal(err)
	}
	if p := personal.Props; p.DisplayName != "Personal" || p.Description != "Alice's own appointments" || !strings.HasPrefix(strings.ToLower(p.Color), "#3a87ad") {
		t.Errorf("alice/personal props = %+v", p)
	}
	// The item with non-ASCII text and CRLF line ends is copied byte for byte.
	want, err := os.ReadFile(filepath.Join(radicaleStorage("csv"), "collection-root", "alice", "personal", "cafe.ics"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(want), "Zoë") || !strings.Contains(string(want), "\r\n") {
		t.Fatal("the fixture item has no non-ASCII text or no CRLF line ends")
	}
	got, err := st.GetObject(ctx, store.CollectionRef{Owner: "migrated-u-alice", Kind: store.KindCalendar, Name: "personal"}, "cafe.ics")
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Data) != string(want) {
		t.Errorf("cafe.ics changed on the way:\n%q\nwant\n%q", got.Data, want)
	}
}

func members(shares *sharing.Shares, owner string, kind store.Kind, name string) []string {
	var out []string
	for _, m := range shares.Members(store.CollectionRef{Owner: owner, Kind: kind, Name: name}) {
		out = append(out, string(m.Type)+":"+m.ID+":"+string(m.Access))
	}
	slices.Sort(out)
	return out
}

func TestMigrateRadicaleEndToEnd(t *testing.T) {
	dir := migrateEnv(t)
	args := radicaleArgs(t, "csv")
	report := filepath.Join(t.TempDir(), "report.json")
	before := treeDigest(t, radicaleStorage("csv"))
	t.Cleanup(func() {
		if after := treeDigest(t, radicaleStorage("csv")); after != before {
			t.Error("the runs changed the Radicale storage folder")
		}
	})

	// A dry run for bob lists only what bob leaves behind and writes nothing.
	code, stdout, stderr := runMain(t, append(args, "--user", "bob", "--dry-run")...)
	if code != 0 || !strings.Contains(stdout, "User bob (owner migrated-u-bob): would be created") {
		t.Fatalf("dry run for bob: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "rights rules: access that [rights] rules gave other users") {
		t.Errorf("the run for bob does not say that no rights rules were read:\n%s", stdout)
	}
	for _, other := range []string{"alice", "carol", "team"} {
		if strings.Contains(stdout, " "+other+"/") {
			t.Errorf("the run for bob lists %s's data:\n%s", other, stdout)
		}
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "owners")); len(entries) != 0 {
		t.Fatalf("the dry run wrote %d owners", len(entries))
	}

	code, stdout, stderr = runMain(t, append(args, "--report-json", report)...)
	if code != 0 {
		t.Fatalf("run: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	golden(t, filepath.Join("..", "..", "internal", "migrate", "testdata", "report_radicale.golden"), stdout)
	for _, want := range []string{
		"no app passwords in Radicale; devices need a new app password",
		"rights rules: access that [rights] rules gave other users",
		"task list alice/tasks",
		"public link alice/personal",
		"disabled share alice/contacts",
		"group collection team/team-cal",
		"user carol: not found",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the report does not say %q", want)
		}
	}
	raw, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Warnings []string `json:"warnings"`
		Totals   struct {
			Users        int `json:"users"`
			ObjectsAdded int `json:"objects_added"`
			Tokens       int `json:"tokens_imported"`
			Shares       int `json:"shares_written"`
			Problems     int `json:"problems"`
		} `json:"totals"`
	}
	if err := json.Unmarshal(raw, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Totals.Users != 3 || rep.Totals.ObjectsAdded != 9 || rep.Totals.Tokens != 0 || rep.Totals.Shares != 3 || rep.Totals.Problems != 0 ||
		!slices.Contains(rep.Warnings, "no app passwords in Radicale; devices need a new app password") {
		t.Fatalf("report = %s", raw)
	}

	st, reg, shares := openTarget(t, dir)
	ctx := context.Background()
	var owners []string
	for _, p := range reg.ListPrincipals(ctx) {
		owners = append(owners, p.Owner+"="+p.Username)
	}
	slices.Sort(owners)
	if want := []string{"migrated-u-alice=alice", "migrated-u-bob=bob"}; !slices.Equal(owners, want) {
		t.Fatalf("principals = %v, want %v", owners, want)
	}
	radicaleCollections(t, st)
	for _, c := range []struct {
		owner string
		kind  store.Kind
		name  string
		want  []string
	}{
		{"migrated-u-alice", store.KindCalendar, "work", []string{"group:g-team:read", "user:u-bob:readwrite"}},
		{"migrated-u-bob", store.KindCalendar, "projects", []string{"user:u-alice:readwrite"}},
		// The share of alice/contacts is disabled, the link to alice/personal public.
		{"migrated-u-alice", store.KindAddressBook, "contacts", nil},
		{"migrated-u-alice", store.KindCalendar, "personal", nil},
	} {
		if got := members(shares, c.owner, c.kind, c.name); !slices.Equal(got, c.want) {
			t.Errorf("%s/%s members = %v, want %v", c.owner, c.name, got, c.want)
		}
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	// A second run finds everything there.
	code, stdout, _ = runMain(t, args...)
	if code != 0 || !strings.Contains(stdout, "User alice (owner migrated-u-alice): already there") ||
		!strings.Contains(stdout, "0 objects added, 0 app tokens imported, 0 shares written") {
		t.Fatalf("rerun: code %d, stdout %q", code, stdout)
	}
}

// TestRadicaleRerunCopiesOnlyMissing changes the target between two runs: the
// second run brings back what was deleted, keeps what was edited and leaves
// the collection's properties alone.
func TestRadicaleRerunCopiesOnlyMissing(t *testing.T) {
	dir := migrateEnv(t)
	args := radicaleArgs(t, "csv")
	if code, stdout, stderr := runMain(t, args...); code != 0 {
		t.Fatalf("run: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	st, _, _ := openTarget(t, dir)
	ctx := context.Background()
	personal := store.CollectionRef{Owner: "migrated-u-alice", Kind: store.KindCalendar, Name: "personal"}
	if err := st.DeleteObject(ctx, personal, "standup.ics", store.DeleteOptions{}); err != nil {
		t.Fatal(err)
	}
	edited := []byte(strings.ReplaceAll(readItem(t, "alice", "personal", "cafe.ics"), "Köln", "Bonn"))
	if _, err := st.PutObject(ctx, personal, "cafe.ics", edited, store.PutOptions{}); err != nil {
		t.Fatal(err)
	}
	renamed := "Mine"
	if _, err := st.UpdateCollection(ctx, personal, store.PropsUpdate{DisplayName: &renamed}); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runMain(t, args...)
	if code != 0 || !strings.Contains(stdout, "  calendar personal: existing; 1 added, 1 unchanged, 1 differ and were kept as they are\n") ||
		!strings.Contains(stdout, "  calendar work: existing; 0 added, 2 unchanged, 1 skipped\n") {
		t.Fatalf("rerun: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	st, _, _ = openTarget(t, dir)
	defer func() { _ = st.Close() }()
	if _, err := st.GetObject(ctx, personal, "standup.ics"); err != nil {
		t.Errorf("standup.ics was not copied again: %v", err)
	}
	got, err := st.GetObject(ctx, personal, "cafe.ics")
	if err != nil || string(got.Data) != string(edited) {
		t.Errorf("the edited cafe.ics was overwritten: %v", err)
	}
	c, err := st.GetCollection(ctx, personal)
	if err != nil || c.Props.DisplayName != renamed {
		t.Errorf("the collection's name was overwritten: %+v, %v", c.Props, err)
	}
}

// treeDigest hashes the names, modes, modification times and contents of
// everything under dir.
func treeDigest(t *testing.T, dir string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(h, "%s %v %d\n", path, info.Mode(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			_, _ = h.Write(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func readItem(t *testing.T, path ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{radicaleStorage("csv"), "collection-root"}, path...)...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestRadicaleWithoutSharingDatabase(t *testing.T) {
	dir := migrateEnv(t)
	args := radicaleArgs(t, "none")
	code, stdout, stderr := runMain(t, args...)
	if code != 0 {
		t.Fatalf("run: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if strings.Contains(stdout, "\nShares\n") || strings.Contains(stdout, "public link") || strings.Contains(stdout, "disabled share") {
		t.Errorf("a storage without a sharing database reported shares:\n%s", stdout)
	}
	for _, want := range []string{
		"rights rules: access that [rights] rules gave other users",
		"no app passwords in Radicale; devices need a new app password",
		"group collection team/team-cal",
		"task list alice/tasks",
		"0 shares written",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the report does not say %q:\n%s", want, stdout)
		}
	}
	st, _, shares := openTarget(t, dir)
	radicaleCollections(t, st)
	if got := members(shares, "migrated-u-alice", store.KindCalendar, "work"); len(got) != 0 {
		t.Errorf("alice/work members = %v", got)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	// Naming the type that is there works too.
	code, stdout, stderr = runMain(t, append(radicaleArgs(t, "none"), "--sharing-type", "none", "--dry-run")...)
	if code != 0 || !strings.Contains(stdout, "Dry run") {
		t.Fatalf("--sharing-type none: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// radicaleUsersArgs is radicaleArgs with a --users file of its own.
func radicaleUsersArgs(t *testing.T, users string) []string {
	t.Helper()
	args := radicaleArgs(t, "csv")
	p := filepath.Join(t.TempDir(), "users.csv")
	if err := os.WriteFile(p, []byte("radicale_user,ocis_id\n"+users), 0o600); err != nil {
		t.Fatal(err)
	}
	i := slices.Index(args, "--users")
	args[i+1] = p
	return args
}

// The principal records the Radicale user it holds, and a later run does not
// put another Radicale user's data there.
func TestRadicaleRecordsWhereAPrincipalCameFrom(t *testing.T) {
	dir := migrateEnv(t)
	if code, stdout, stderr := runMain(t, radicaleUsersArgs(t, "alice,u-alice\nbob,u-bob\n")...); code != 0 {
		t.Fatalf("run: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	st, reg, _ := openTarget(t, dir)
	if login, err := reg.MigratedFrom("migrated-u-alice", "radicale"); err != nil || login != "alice" {
		t.Errorf("migrated_from radicale = %q, %v", login, err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "owners", "migrated-u-alice", "principal.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rec struct {
		MigratedFrom map[string]string `json:"migrated_from"`
	}
	if err := json.Unmarshal(raw, &rec); err != nil || rec.MigratedFrom["radicale"] != "alice" {
		t.Errorf("principal.json = %s", raw)
	}

	// carol maps to alice's oCIS user now.
	code, stdout, stderr := runMain(t, append(radicaleUsersArgs(t, "alice,u-alice\nbob,u-bob\ncarol,u-alice\n"), "--user", "carol")...)
	if want := "User carol: skipped, the oCIS user was migrated from Radicale user alice already"; code != 0 || !strings.Contains(stdout, want) {
		t.Errorf("the run for carol does not say %q: code %d, stdout %q, stderr %q", want, code, stdout, stderr)
	}
	st, _, _ = openTarget(t, dir)
	defer func() { _ = st.Close() }()
	cal, err := st.GetCollection(context.Background(), store.CollectionRef{Owner: "migrated-u-alice", Kind: store.KindCalendar, Name: "personal"})
	if err != nil {
		t.Fatal(err)
	}
	objs, err := st.ListObjects(context.Background(), cal.Ref, store.ListOptions{})
	if err != nil || len(objs) != 3 {
		t.Errorf("alice/personal holds %d objects after carol's run, want 3: %v", len(objs), err)
	}
}

// A share to a recipient whose oCIS user holds another Radicale user's data is
// not written.
func TestRadicaleShareToARecipientMigratedElsewhereIsDropped(t *testing.T) {
	dir := migrateEnv(t)
	if code, stdout, stderr := runMain(t, append(radicaleUsersArgs(t, "carol,u-bob\n"), "--user", "carol")...); code != 0 {
		t.Fatalf("carol: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr := runMain(t, append(radicaleUsersArgs(t, "alice,u-alice\nbob,u-bob\n"), "--user", "alice")...)
	if code != 0 || !strings.Contains(stdout, "calendar alice/work with user bob (read-write): skipped") ||
		!strings.Contains(stdout, "user bob: the oCIS user was migrated from Radicale user carol already") {
		t.Errorf("the run for alice does not say why the share to bob is left out: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	st, _, shares := openTarget(t, dir)
	defer func() { _ = st.Close() }()
	if got := members(shares, "migrated-u-alice", store.KindCalendar, "work"); slices.Contains(got, "user:u-bob:readwrite") {
		t.Errorf("alice/work members = %v: the share to bob reached carol's principal", got)
	}
}
