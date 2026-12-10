package main

import (
	"context"
	"encoding/json"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LukasHirt/groupkit/store"
	"github.com/LukasHirt/groupkit/store/filestore"

	"github.com/owncloud/ocis-groupware/internal/migrate/classic/classictest"
	"github.com/owncloud/ocis-groupware/internal/principals"
)

func migrateEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("GROUPWARE_DATA_DIR", dir)
	t.Setenv("GROUPWARE_ADMIN_SOCKET", "")
	t.Setenv("GROUPWARE_OIDC_ISSUER", "")
	t.Setenv("GROUPWARE_OCIS_URL", "")
	t.Setenv("GROUPWARE_MIGRATE_OCIS_TOKEN", "")
	t.Setenv("GROUPWARE_MIGRATE_DB_DSN", "")
	t.Setenv("GROUPWARE_LEGACY_TOKEN_SECRET", "")
	return dir
}

func TestMigrateUsageErrors(t *testing.T) {
	migrateEnv(t)
	for name, args := range map[string][]string{
		"no noun":        {"admin", "migrate"},
		"unknown source": {"admin", "migrate", "oracle"},
		"no db type":     {"admin", "migrate", "classic", "--db-dsn", "x"},
		"bad db type":    {"admin", "migrate", "classic", "--db-type", "sqlite", "--db-dsn", "x"},
		"no dsn":         {"admin", "migrate", "classic", "--db-type", "mysql"},
		"stray argument": {"admin", "migrate", "classic", "--db-type", "mysql", "--db-dsn", "x", "alice"},
		"empty user":     {"admin", "migrate", "classic", "--db-type", "mysql", "--db-dsn", "x", "--user", " "},

		"nextcloud no db type":     {"admin", "migrate", "nextcloud", "--db-dsn", "x"},
		"nextcloud bad db type":    {"admin", "migrate", "nextcloud", "--db-type", "oracle", "--db-dsn", "x"},
		"nextcloud no dsn":         {"admin", "migrate", "nextcloud", "--db-type", "sqlite"},
		"nextcloud stray argument": {"admin", "migrate", "nextcloud", "--db-type", "sqlite", "--db-dsn", "x", "alice"},
		"nextcloud empty user":     {"admin", "migrate", "nextcloud", "--db-type", "sqlite", "--db-dsn", "x", "--user", ""},
	} {
		t.Run(name, func(t *testing.T) {
			code, _, stderr := runMain(t, args...)
			if code != 2 || !strings.Contains(stderr, "usage:") {
				t.Fatalf("code %d, stderr %q", code, stderr)
			}
		})
	}
}

func TestMigrateNeedsAWayToMapUsers(t *testing.T) {
	migrateEnv(t)
	code, _, stderr := runMain(t, "admin", "migrate", "classic", "--db-type", "mysql", "--db-dsn", "x")
	if code != 1 || !strings.Contains(stderr, "GROUPWARE_MIGRATE_OCIS_TOKEN") || !strings.Contains(stderr, "--users") {
		t.Fatalf("code %d, stderr %q", code, stderr)
	}
}

func TestMigrateRefusesWhileTheServiceHoldsTheDataDirectory(t *testing.T) {
	dir := migrateEnv(t)
	st, err := filestore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	csv := filepath.Join(t.TempDir(), "users.csv")
	if err := os.WriteFile(csv, []byte("alice,ocis-alice\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runMain(t, "admin", "migrate", "classic", "--db-type", "mysql", "--db-dsn", "x", "--users", csv)
	if code != 1 || !strings.Contains(stderr, "stop the ocis-groupware service") {
		t.Fatalf("code %d, stderr %q", code, stderr)
	}
}

func TestMigrateFixtureThroughTheCommand(t *testing.T) {
	classictest.Each(t, "classic_cmd", func(t *testing.T, db classictest.DB) {
		dir := migrateEnv(t)
		t.Setenv("GROUPWARE_MIGRATE_DB_DSN", db.DSN)
		t.Setenv("GROUPWARE_LEGACY_TOKEN_SECRET", db.Fixture.Secret)
		work := t.TempDir()
		users := filepath.Join(work, "users.csv")
		groups := filepath.Join(work, "groups.csv")
		if err := os.WriteFile(users, []byte("classic_id,ocis_id\nalice,u-alice\nbob,u-bob\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(groups, []byte("team,g-team\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		report := filepath.Join(work, "report.json")
		args := []string{"admin", "migrate", "classic", "--db-type", db.Type, "--users", users, "--groups", groups,
			"--user", "bob", "--report-json", report}

		code, stdout, stderr := runMain(t, append(args, "--dry-run")...)
		if code != 0 || !strings.Contains(stdout, "Dry run") {
			t.Fatalf("dry run: code %d, stdout %q, stderr %q", code, stdout, stderr)
		}
		if entries, _ := os.ReadDir(filepath.Join(dir, "owners")); len(entries) != 0 {
			t.Fatalf("the dry run wrote %d owners", len(entries))
		}

		code, stdout, stderr = runMain(t, args...)
		if code != 0 || !strings.Contains(stdout, "User bob (owner migrated-u-bob): created") {
			t.Fatalf("run: code %d, stdout %q, stderr %q", code, stdout, stderr)
		}
		raw, err := os.ReadFile(report)
		if err != nil {
			t.Fatal(err)
		}
		var rep struct {
			Totals struct {
				Users        int `json:"users"`
				ObjectsAdded int `json:"objects_added"`
			} `json:"totals"`
		}
		if err := json.Unmarshal(raw, &rep); err != nil || rep.Totals.Users != 1 || rep.Totals.ObjectsAdded != 13 {
			t.Fatalf("report = %s, %v", raw, err)
		}

		// A second run finds everything there.
		code, stdout, _ = runMain(t, args...)
		if code != 0 || !strings.Contains(stdout, "already there") {
			t.Fatalf("rerun: code %d, stdout %q", code, stdout)
		}
	})
}

func TestMigrateNextcloudRefusesWhileTheServiceHoldsTheDataDirectory(t *testing.T) {
	dir := migrateEnv(t)
	st, err := filestore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	csv := filepath.Join(t.TempDir(), "users.csv")
	if err := os.WriteFile(csv, []byte("alice,ocis-alice\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	db := nextcloudDB(t)
	code, _, stderr := runMain(t, "admin", "migrate", "nextcloud", "--db-type", "sqlite", "--db-dsn", db, "--users", csv)
	if code != 1 || !strings.Contains(stderr, "stop the ocis-groupware service") {
		t.Fatalf("code %d, stderr %q", code, stderr)
	}
}

// nextcloudFixture is the description of the SQLite dump of
// test/nextcloud.
type nextcloudFixture struct {
	Secret    string `json:"secret"`
	AppTokens []struct {
		User, Name, Token string
	} `json:"app_tokens"`
}

// nextcloudDB copies the SQLite dump of test/nextcloud into a temporary
// folder, so that no test can change the fixture, and returns the copy.
func nextcloudDB(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "test", "nextcloud", "dumps", "35-sqlite.db"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "nextcloud.db")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMigrateNextcloudSQLiteEndToEnd(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "test", "nextcloud", "dumps", "35-sqlite.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx nextcloudFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	dir := migrateEnv(t)
	db := nextcloudDB(t)
	t.Setenv("GROUPWARE_MIGRATE_DB_DSN", db)
	t.Setenv("GROUPWARE_LEGACY_TOKEN_SECRET", fx.Secret)
	work := t.TempDir()
	users := filepath.Join(work, "users.csv")
	groups := filepath.Join(work, "groups.csv")
	if err := os.WriteFile(users, []byte("nextcloud_id,ocis_id\nalice,u-alice\nbob,u-bob\ncarol,u-carol\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(groups, []byte("team,g-team\nstaff,g-staff\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"admin", "migrate", "nextcloud", "--db-type", "sqlite", "--users", users, "--groups", groups}

	// A run for bob lists only what bob leaves behind.
	code, stdout, stderr := runMain(t, append(args, "--user", "bob", "--dry-run")...)
	if code != 0 || !strings.Contains(stdout, "User bob (owner migrated-u-bob): would be created") {
		t.Fatalf("dry run for bob: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	for _, other := range []string{"alice", "carol", "dave"} {
		if strings.Contains(stdout, " "+other+"/") {
			t.Errorf("the run for bob lists %s's data:\n%s", other, stdout)
		}
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "owners")); len(entries) != 0 {
		t.Fatalf("the dry run wrote %d owners", len(entries))
	}

	reportJSON := filepath.Join(work, "report.json")
	code, stdout, stderr = runMain(t, append(args, "--report-json", reportJSON)...)
	if code != 0 {
		t.Fatalf("run: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	golden(t, filepath.Join("..", "..", "internal", "migrate", "testdata", "report_nextcloud.golden"), stdout)
	js, err := os.ReadFile(reportJSON)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, filepath.Join("..", "..", "internal", "migrate", "testdata", "report_nextcloud.json.golden"), string(js))

	st, err := filestore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := principals.NewRegistry(dir, st, st.OwnerDir, discardLogger(), principals.WithLegacyTokens(fx.Secret, 0))
	if err != nil {
		t.Fatal(err)
	}
	shares, err := openShares(st, reg, discardLogger())
	if err != nil {
		t.Fatal(err)
	}
	reg.SetShares(shares)
	ctx := context.Background()

	var owners []string
	for _, p := range reg.ListPrincipals(ctx) {
		owners = append(owners, p.Owner+"="+p.Username)
	}
	slices.Sort(owners)
	if want := []string{"migrated-u-alice=alice", "migrated-u-bob=bob", "migrated-u-carol=carol"}; !slices.Equal(owners, want) {
		t.Fatalf("principals = %v, want %v", owners, want)
	}

	count := func(owner string, kind store.Kind, name string) int {
		objs, err := st.ListObjects(ctx, store.CollectionRef{Owner: owner, Kind: kind, Name: name}, store.ListOptions{})
		if err != nil {
			t.Fatalf("%s/%s: %v", owner, name, err)
		}
		return len(objs)
	}
	for _, c := range []struct {
		owner string
		kind  store.Kind
		name  string
		want  int
	}{
		{"migrated-u-alice", store.KindCalendar, "personal", 5},
		{"migrated-u-alice", store.KindCalendar, "work", 3},
		{"migrated-u-alice", store.KindCalendar, "archive", 2},
		{"migrated-u-alice", store.KindAddressBook, "contacts", 12},
		{"migrated-u-alice", store.KindAddressBook, "friends", 5},
		{"migrated-u-bob", store.KindCalendar, "projects", 2},
		{"migrated-u-bob", store.KindAddressBook, "contacts", 3},
		{"migrated-u-carol", store.KindCalendar, "personal", 1},
	} {
		if got := count(c.owner, c.kind, c.name); got != c.want {
			t.Errorf("%s/%s holds %d objects, want %d", c.owner, c.name, got, c.want)
		}
	}
	// alice/tasks holds only tasks and waits for tasks to be supported.
	for _, missing := range []string{"scratch", "contact_birthdays", "tasks"} {
		if _, err := st.GetCollection(ctx, store.CollectionRef{Owner: "migrated-u-alice", Kind: store.KindCalendar, Name: missing}); err == nil {
			t.Errorf("alice/%s was copied", missing)
		}
	}

	members := func(owner string, kind store.Kind, name string) []string {
		var out []string
		for _, m := range shares.Members(store.CollectionRef{Owner: owner, Kind: kind, Name: name}) {
			out = append(out, string(m.Type)+":"+m.ID+":"+string(m.Access))
		}
		slices.Sort(out)
		return out
	}
	for _, c := range []struct {
		owner string
		kind  store.Kind
		name  string
		want  []string
	}{
		// carol had removed the group share for herself; the group gets it.
		{"migrated-u-alice", store.KindCalendar, "work", []string{"group:g-team:read", "user:u-bob:readwrite"}},
		{"migrated-u-alice", store.KindAddressBook, "friends", []string{"user:u-bob:readwrite"}},
		{"migrated-u-bob", store.KindCalendar, "projects", []string{"user:u-alice:readwrite"}},
		{"migrated-u-alice", store.KindCalendar, "archive", nil},
	} {
		if got := members(c.owner, c.kind, c.name); !slices.Equal(got, c.want) {
			t.Errorf("%s/%s members = %v, want %v", c.owner, c.name, got, c.want)
		}
	}

	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	// A rerun before any sign-in finds the tokens by digest and does not
	// take them for those of another installation.
	code, stdout, _ = runMain(t, args...)
	if code != 0 || !strings.Contains(stdout, "app tokens: 0 imported, 2 existing") || strings.Contains(stdout, "another installation") {
		t.Fatalf("rerun before sign-in: code %d, stdout %q", code, stdout)
	}
	if st, err = filestore.Open(dir); err != nil {
		t.Fatal(err)
	}
	if reg, err = principals.NewRegistry(dir, st, st.OwnerDir, discardLogger(), principals.WithLegacyTokens(fx.Secret, 0)); err != nil {
		t.Fatal(err)
	}

	// The Nextcloud app passwords sign in with their old values.
	if len(fx.AppTokens) != 3 {
		t.Fatalf("the fixture lists %d app tokens", len(fx.AppTokens))
	}
	for _, tk := range fx.AppTokens {
		p, err := reg.VerifyBasic(ctx, tk.User, tk.Token)
		if err != nil || p.Username != tk.User {
			t.Errorf("token %q of %s: %+v, %v", tk.Name, tk.User, p, err)
		}
	}
	if _, err := reg.VerifyBasic(ctx, "alice", "wrong"); err == nil {
		t.Error("a wrong password signed in")
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	// A run after the sign-ins finds everything there.
	code, stdout, _ = runMain(t, args...)
	if code != 0 || !strings.Contains(stdout, "User alice (owner migrated-u-alice): already there") ||
		!strings.Contains(stdout, "0 objects added, 0 app tokens imported, 0 shares written") ||
		strings.Contains(stdout, "another installation") {
		t.Fatalf("rerun: code %d, stdout %q", code, stdout)
	}
}

var update = flag.Bool("update", false, "rewrite the golden files")

// golden compares got with the file at path. With -update it rewrites the
// file.
func golden(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs from the report:\n%s", path, got)
	}
}

func TestOnlyNextcloudMapsByEmail(t *testing.T) {
	for src, want := range map[string]bool{sourceClassic: false, sourceNextcloud: true, sourceRadicale: false} {
		if got := (&migrateOptions{source: src}).mapsByEmail(); got != want {
			t.Errorf("%s maps by e-mail: %v, want %v", src, got, want)
		}
	}
}

func TestMigrateNextcloudMapsUsersByEmail(t *testing.T) {
	// oCIS knows alice and bob under other logins, with the addresses they
	// have in Nextcloud.
	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		users := map[string]string{
			`"alice@example.org"`: `{"id":"o-alice","mail":"Alice@example.org","onPremisesSamAccountName":"asmith"}`,
			`"bob@example.org"`:   `{"id":"o-bob","mail":"bob@example.org","onPremisesSamAccountName":"bjones"}`,
		}
		_, _ = w.Write([]byte(`{"value":[` + users[r.URL.Query().Get("$search")] + `]}`))
	}))
	defer graph.Close()
	migrateEnv(t)
	t.Setenv("GROUPWARE_OCIS_URL", graph.URL)
	t.Setenv("GROUPWARE_MIGRATE_OCIS_TOKEN", "adm")
	code, stdout, stderr := runMain(t, "admin", "migrate", "nextcloud", "--db-type", "sqlite", "--db-dsn", nextcloudDB(t),
		"--user", "alice", "--dry-run")
	if code != 0 || !strings.Contains(stdout, "User alice (owner migrated-o-alice): would be created") ||
		!strings.Contains(stdout, "calendar alice/work with user bob (read-write): would create") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	// A match by e-mail address brings the data but not the app passwords.
	if want := "\nUsers matched to oCIS by e-mail address\n" +
		"  alice: app passwords not imported; devices need a new app password\n" +
		"  bob: app passwords not imported; devices need a new app password\n"; !strings.Contains(stdout, want) ||
		strings.Contains(stdout, "app tokens:") || !strings.Contains(stdout, " 0 app tokens to import,") {
		t.Fatalf("stdout %q lacks %q or lists app tokens", stdout, want)
	}
}

// An address leading to the oCIS account named like another Nextcloud user
// is not taken: bob could have set alice's address on his account.
func TestMigrateNextcloudRejectsTheEmailOfAnotherUser(t *testing.T) {
	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		users := map[string]string{
			`"bob@example.org"`: `{"id":"o-alice","mail":"bob@example.org","onPremisesSamAccountName":"alice"}`,
		}
		_, _ = w.Write([]byte(`{"value":[` + users[r.URL.Query().Get("$search")] + `]}`))
	}))
	defer graph.Close()
	migrateEnv(t)
	t.Setenv("GROUPWARE_OCIS_URL", graph.URL)
	t.Setenv("GROUPWARE_MIGRATE_OCIS_TOKEN", "adm")
	code, stdout, stderr := runMain(t, "admin", "migrate", "nextcloud", "--db-type", "sqlite", "--db-dsn", nextcloudDB(t),
		"--user", "bob", "--dry-run")
	want := "  user bob: the e-mail address leads to oCIS user \"alice\", the id of another source user; give the right oCIS id in a --users file\n"
	if code != 0 || !strings.Contains(stdout, "User bob: skipped") || !strings.Contains(stdout, want) ||
		strings.Contains(stdout, "o-alice") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}
