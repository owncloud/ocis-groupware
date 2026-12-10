//go:build stack

package stack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-webdav/caldav"
	"github.com/emersion/go-webdav/carddav"

	"github.com/owncloud/ocis-groupware/internal/migrate"
)

// The Nextcloud accounts get oCIS users with the same login. Carol is the
// member of the oCIS group "team", as in Nextcloud.
const (
	nextcloudTeam = "team"
	nextcloudHome = "/remote.php/dav/calendars/"
)

// nextcloudDump is one dump of test/nextcloud/dumps and how to reach it.
type nextcloudDump struct {
	// name is the file name without extension, such as 35-mariadb.
	name string
	// file is the dump's file name.
	file string
	// dbType is the --db-type of the migration.
	dbType string
	// service is the compose service that holds the loaded dump; empty for
	// SQLite, whose file is mounted into the migration's container.
	service string
	// dsn is the --db-dsn for a database service.
	dsn string
}

var nextcloudDumps = []nextcloudDump{
	{name: "35-mariadb", file: "35-mariadb.sql", dbType: "mysql", service: "nextcloud-mariadb",
		dsn: "root:root@tcp(nextcloud-mariadb:3306)/nextcloud"},
	{name: "35-postgres", file: "35-postgres.sql", dbType: "postgres", service: "nextcloud-postgres",
		dsn: "postgres://nextcloud:nextcloud@nextcloud-postgres:5432/nextcloud?sslmode=disable"},
	{name: "35-sqlite", file: "35-sqlite.db", dbType: "sqlite", dsn: sqliteMount},
	{name: "34-mariadb", file: "34-mariadb.sql", dbType: "mysql", service: "nextcloud-mariadb",
		dsn: "root:root@tcp(nextcloud-mariadb:3306)/nextcloud"},
}

// sqliteMount is where the SQLite dump appears inside the migration's container.
const sqliteMount = "/nextcloud/nextcloud.db"

// nextcloudStack runs `docker compose` against the stack with the Nextcloud
// databases added, for one dump.
type nextcloudStack struct {
	root  string
	files []string
	env   []string
}

func newNextcloudStack(t *testing.T, root string, d nextcloudDump, secret string) nextcloudStack {
	t.Helper()
	files := composeFiles(t, root)
	// composeFiles ends with the classic database, which this test does not use.
	files = append(files[:len(files)-1], filepath.Join(root, "test", "stack", "nextcloud-db.yml"))
	return nextcloudStack{root: root, files: files, env: []string{
		"NEXTCLOUD_DUMP=" + filepath.Join(root, "test", "nextcloud", "dumps", d.file),
		"NEXTCLOUD_SECRET=" + secret,
		fmt.Sprintf("NEXTCLOUD_DATA_VOLUME=nextcloud-migrate-%s-%d", d.name, os.Getpid()),
	}}
}

func (s nextcloudStack) dataVolume() string {
	for _, e := range s.env {
		if v, ok := strings.CutPrefix(e, "NEXTCLOUD_DATA_VOLUME="); ok {
			return v
		}
	}
	return ""
}

// command builds a `docker compose` command with the dump's environment.
func (s nextcloudStack) command(ctx context.Context, args ...string) *exec.Cmd {
	full := []string{"compose"}
	for _, f := range s.files {
		full = append(full, "-f", f)
	}
	cmd := exec.CommandContext(ctx, "docker", append(full, args...)...)
	cmd.Dir = s.root
	cmd.Env = append(os.Environ(), s.env...)
	return cmd
}

// compose returns what the command printed. A failure is returned, not fatal,
// so that the refusal of a running service can be checked.
func (s nextcloudStack) compose(ctx context.Context, args ...string) (string, error) {
	out, err := s.command(ctx, args...).CombinedOutput()
	if err != nil {
		// The arguments can carry a token, so only the subcommand is named.
		err = fmt.Errorf("docker compose %s: %w\n%s", args[0], err, out)
	}
	return string(out), err
}

func (s nextcloudStack) mustCompose(ctx context.Context, t *testing.T, args ...string) string {
	t.Helper()
	out, err := s.compose(ctx, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// dataFiles lists the files of the service's data directory, which may be
// stopped, with their sizes.
func (s nextcloudStack) dataFiles(ctx context.Context, t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	s.mustCompose(ctx, t, "cp", "ocis-groupware:/data/.", dir)
	var files []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		files = append(files, fmt.Sprintf("%s %d", rel, info.Size()))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

// migrate runs `admin migrate nextcloud` in a container of the service and
// returns the text report and the JSON report. The container is not removed
// before the JSON is copied out: the host cannot read a file the container's
// user wrote into a shared directory.
func (s nextcloudStack) migrate(ctx context.Context, t *testing.T, d nextcloudDump, admin string, extra ...string) (string, migrate.Report, error) {
	t.Helper()
	name := fmt.Sprintf("nextcloud-migrate-%s-%d-%d", d.name, os.Getpid(), time.Now().UnixNano())
	args := []string{"run", "--no-deps", "-T", "--name", name,
		"-e", "GROUPWARE_MIGRATE_OCIS_TOKEN=" + admin}
	if d.service == "" {
		args = append(args, "-v", filepath.Join(s.root, "test", "nextcloud", "dumps", d.file)+":"+sqliteMount+":ro")
	} else {
		args = append(args, "-e", "GROUPWARE_MIGRATE_DB_DSN="+d.dsn)
	}
	args = append(args, "ocis-groupware", "admin", "migrate", "nextcloud", "--db-type", d.dbType)
	if d.service == "" {
		args = append(args, "--db-dsn", d.dsn)
	}
	args = append(args, "--report-json", "/tmp/report.json")
	args = append(args, extra...)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		_ = exec.CommandContext(ctx, "docker", "rm", "--force", "--volumes", name).Run()
	}()

	out, runErr := s.compose(ctx, args...)
	var rep migrate.Report
	local := filepath.Join(t.TempDir(), "report.json")
	if err := exec.CommandContext(ctx, "docker", "cp", name+":/tmp/report.json", local).Run(); err == nil {
		raw, err := os.ReadFile(local)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &rep); err != nil {
			t.Fatalf("the JSON report: %v\n%s", err, raw)
		}
	}
	return out, rep, runErr
}

// fixtureFor reads the instance secret and the plain app passwords that
// belong to a dump.
func nextcloudFixture(t *testing.T, root string, d nextcloudDump) classicFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "test", "nextcloud", "dumps", d.name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var f classicFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// TestMigrateNextcloud moves each Nextcloud dump of test/nextcloud into the
// stack with the service stopped, starts the service and checks what the
// users of that instance see. Every dump gets its own data volume and fresh
// oCIS users, so the dumps do not affect each other.
//
// Like TestMigrateClassicInstance it changes the stack, so it runs only with
// STACK_MIGRATE=true, as its own step after the other stack tests, and needs
// the classic paths (STACK_COMPAT) and Docker access to the stack's compose
// project.
func TestMigrateNextcloud(t *testing.T) {
	if os.Getenv("STACK_MIGRATE") != "true" {
		t.Skip("STACK_MIGRATE is not true; the test changes the stack's data")
	}
	needsCompat(t)
	root := repoRoot(t)
	// The cleanups: the service restored once, and per dump its database, its
	// volumes, and three users and a group in oCIS. Only one dump runs at a time.
	ctx, cancel := budget(t, restoreBudget+dumpCleanup+4*removeBudget)
	defer cancel()
	t.Cleanup(func() {
		// Back to the stack as it was before, with its own data.
		ctx, cancel := context.WithTimeout(context.Background(), restoreBudget)
		defer cancel()
		cmd := exec.CommandContext(ctx, "docker", "compose", "up", "--detach", "--no-deps", "--force-recreate", "ocis-groupware")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Logf("restoring the service: %v\n%s", err, out)
		}
	})
	for _, d := range nextcloudDumps {
		if !runStep(t, ctx, d.name, func(t *testing.T) { migrateNextcloudDump(ctx, t, root, d) }) {
			break
		}
	}
}

// restoreBudget is how long bringing the service back with its own data may
// take when a migration test ends.
const restoreBudget = time.Minute

// dumpCleanup is how long removing what one dump added to the stack may take.
const dumpCleanup = 2 * time.Minute

func migrateNextcloudDump(ctx context.Context, t *testing.T, root string, d nextcloudDump) {
	fx := nextcloudFixture(t, root, d)
	s := newNextcloudStack(t, root, d, fx.Secret)
	alicePhone := fx.token(t, "alice", "Phone One")
	bobThunderbird := fx.token(t, "bob", "Thunderbird")

	// The Nextcloud users exist in oCIS, and carol is in the group the
	// Nextcloud group team is matched to. The group exists before carol signs
	// in, since the service reads a user's groups when they sign in.
	admin := signIn(t, "admin", "admin")
	for _, login := range []string{"alice", "bob", "carol"} {
		createOCISUser(t, admin, login)
	}
	createOCISGroup(t, admin, nextcloudTeam, ocisUserID(t, admin, "carol"))

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), dumpCleanup)
		defer cancel()
		// A failure is logged, not fatal: the other cleanups still have to run.
		if d.service != "" {
			if out, err := s.compose(ctx, "rm", "--stop", "--force", "--volumes", d.service); err != nil {
				t.Errorf("removing %s: %v\n%s", d.service, err, out)
			}
		}
		if out, err := s.compose(ctx, "rm", "--stop", "--force", "ocis-groupware"); err != nil {
			t.Errorf("removing the service: %v\n%s", err, out)
		}
		for _, v := range []string{s.dataVolume(), s.dataVolume() + "-db"} {
			if out, err := exec.CommandContext(ctx, "docker", "volume", "rm", "--force", v).CombinedOutput(); err != nil {
				t.Errorf("removing volume %s: %v\n%s", v, err, out)
			}
		}
	})
	if d.service != "" {
		s.mustCompose(ctx, t, "up", "--detach", "--wait", "--no-deps", d.service)
	}
	// The service with the dump's secret and its empty data volume.
	s.mustCompose(ctx, t, "up", "--detach", "--no-deps", "--force-recreate", "ocis-groupware")
	if err := waitForStack(within(ctx, 5*time.Minute)); err != nil {
		t.Fatal(err)
	}

	// The service owns the data directory, so the migration refuses to run.
	out, _, err := s.migrate(ctx, t, d, admin)
	if err == nil || !strings.Contains(out, "stop the ocis-groupware service") {
		t.Fatalf("the migration ran against a running service: %v\n%s", err, out)
	}

	s.mustCompose(ctx, t, "stop", "ocis-groupware")
	before := s.dataFiles(ctx, t)
	out, dry, err := s.migrate(ctx, t, d, admin, "--dry-run")
	t.Logf("dry run:\n%s", out)
	if err != nil {
		t.Fatal(err)
	}
	if !dry.DryRun || dry.Totals.ObjectsAdded == 0 {
		t.Errorf("the dry run reports nothing to add: %+v", dry.Totals)
	}
	if after := s.dataFiles(ctx, t); !slices.Equal(before, after) {
		t.Errorf("the dry run wrote to the data directory:\nbefore %v\nafter  %v", before, after)
	}

	out, rep, err := s.migrate(ctx, t, d, admin)
	t.Logf("migration:\n%s", out)
	if err != nil {
		t.Fatal(err)
	}
	checkNextcloudReport(t, rep, dry)

	// Only the skipped items of the user asked for are listed.
	_, one, err := s.migrate(ctx, t, d, admin, "--dry-run", "--user", "bob")
	if err != nil {
		t.Fatal(err)
	}
	if len(one.NotMigrated) == 0 {
		t.Error("the run for bob lists nothing that was left behind")
	}
	for _, n := range one.NotMigrated {
		if n.Owner != "bob" {
			t.Errorf("the run for bob lists %+v of another owner", n)
		}
	}

	s.mustCompose(ctx, t, "up", "--detach", "--no-deps", "ocis-groupware")
	if err := waitForStack(within(ctx, 5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	waitForClassicPaths(ctx, t)

	// An imported app password signs in with Basic, with the secret of the
	// dump, and the user sees what was in Nextcloud.
	alice := account{user: "alice", appPassword: alicePhone}
	runStep(t, ctx, "alice", func(t *testing.T) {
		ctx := ctxWithin(t, ctx)
		cals := calendarPaths(t, ctx, alice, nextcloudHome+"alice/")
		for uri, want := range map[string][]string{
			"personal": {"Besprechung Café ü", "Dentist", "Summer holiday"},
			"work":     {"Planning 1", "Planning 2", "Planning 3"},
			"archive":  {"Alter Termin 1", "Alter Termin 2"},
		} {
			path := nextcloudHome + "alice/" + uri + "/"
			if _, ok := cals[path]; !ok {
				t.Errorf("alice's calendars %v lack %s", cals, path)
				continue
			}
			got := eventSummaries(t, ctx, alice, path)
			for _, w := range want {
				if !slices.Contains(got, w) {
					t.Errorf("alice's %s lacks %q, has %v", uri, w, got)
				}
			}
			for _, unwanted := range []string{"Cancelled trip", "Buy milk", "Scratch event"} {
				if slices.Contains(got, unwanted) {
					t.Errorf("alice's %s holds %q from the trash bin or the task list", uri, unwanted)
				}
			}
		}
		for p, name := range cals {
			if strings.Contains(p, "tasks") || strings.Contains(p, "scratch") || strings.Contains(p, "contact_birthdays") {
				t.Errorf("alice has the calendar %q at %s, which is not migrated", name, p)
			}
		}
		if n := addressBookCount(t, ctx, alice, compatPrefix+"addressbooks/users/alice/contacts/"); n != 12 {
			t.Errorf("alice's contacts hold %d cards, want 12", n)
		}
		if n := addressBookCount(t, ctx, alice, compatPrefix+"addressbooks/users/alice/friends/"); n != 5 {
			t.Errorf("alice's friends hold %d cards, want 5", n)
		}
		wrong := account{user: "alice", appPassword: alicePhone + "x"}
		if status := davStatus(t, wrong, "PROPFIND", nextcloudHome+"alice/work/", ""); status != http.StatusUnauthorized {
			t.Errorf("a wrong app password: %d, want 401", status)
		}
	})

	runStep(t, ctx, "bob", func(t *testing.T) {
		ctx := ctxWithin(t, ctx)
		bob := account{user: "bob", appPassword: bobThunderbird}
		cals := calendarPaths(t, ctx, bob, nextcloudHome+"bob/")
		if _, ok := cals[nextcloudHome+"bob/projects/"]; !ok {
			t.Fatalf("bob's calendars %v lack projects", cals)
		}
		// Alice's work calendar, shared read-write, is among his.
		var work string
		for p, n := range cals {
			if n == "Work (Alice)" {
				work = p
			}
		}
		if work == "" {
			t.Fatalf("bob does not see alice's Work calendar among %v", cals)
		}
		if got := eventSummaries(t, ctx, bob, work); !slices.Contains(got, "Planning 1") {
			t.Errorf("bob reads %v from the shared calendar", got)
		}
		if status := davStatus(t, bob, http.MethodPut, work+"from-bob.ics", utcEvent("nextcloud-1", "20261201T110000Z", "From Bob")); status != http.StatusCreated {
			t.Errorf("bob writes to the read-write share: %d, want 201", status)
		}
		if status := davStatus(t, bob, http.MethodDelete, work+"from-bob.ics", ""); status != http.StatusNoContent {
			t.Errorf("bob removes his event: %d, want 204", status)
		}
		// The address book alice shared with him.
		var friends string
		books := findAddressBooks(t, ctx, bob, compatPrefix+"addressbooks/users/bob/")
		for p, n := range books {
			if n == "Friends (Alice)" {
				friends = p
			}
		}
		if friends == "" {
			t.Fatalf("bob does not see alice's friends among %v", books)
		}
		if n := addressBookCount(t, ctx, bob, friends); n != 5 {
			t.Errorf("bob reads %d cards of the shared address book, want 5", n)
		}
	})

	runStep(t, ctx, "carol", func(t *testing.T) {
		ctx := ctxWithin(t, ctx)
		// Carol removed the group share for herself in Nextcloud. The service
		// shares with the whole group, read-only.
		carol := signInWithAppPassword(t, "carol", classicPassword)
		cals := calendarPaths(t, ctx, carol, nextcloudHome+"carol/")
		var work string
		for p, n := range cals {
			if n == "Work (Alice)" {
				work = p
			}
		}
		if work == "" {
			t.Fatalf("carol does not see alice's Work calendar among %v", cals)
		}
		if got := eventSummaries(t, ctx, carol, work); len(got) != 3 {
			t.Errorf("carol reads %v from the group's calendar, want 3 events", got)
		}
		if status := davStatus(t, carol, http.MethodPut, work+"not-allowed.ics", utcEvent("nextcloud-2", "20261201T120000Z", "Not allowed")); status != http.StatusForbidden {
			t.Errorf("carol writes to a read-only share: %d, want 403", status)
		}
	})

	runStep(t, ctx, "sign-in binds the migrated user", func(t *testing.T) {
		a := account{token: signIn(t, "alice", classicPassword)}
		var tokens struct {
			AppPasswords []struct{ Name string } `json:"app_passwords"`
		}
		if status := graphJSON(t, a, http.MethodGet, "/groupware/v1/app-passwords", "", &tokens); status != http.StatusOK {
			t.Fatalf("app passwords: %d", status)
		}
		var names []string
		for _, ap := range tokens.AppPasswords {
			names = append(names, ap.Name)
		}
		slices.Sort(names)
		if want := []string{"DAVx5 on Pixel", "Phone One"}; !slices.Equal(names, want) {
			t.Errorf("alice's app passwords after the sign-in are %v, want %v", names, want)
		}
		if status := davStatus(t, alice, "PROPFIND", nextcloudHome+"alice/work/", ""); status != http.StatusMultiStatus {
			t.Errorf("the phone after the sign-in: %d", status)
		}
	})
}

// checkNextcloudReport checks the JSON report of the real run against what
// test/nextcloud/README.md says was seeded.
func checkNextcloudReport(t *testing.T, rep, dry migrate.Report) {
	t.Helper()
	if rep.DryRun {
		t.Error("the report of the real run says it was a dry run")
	}
	if rep.Totals.Problems != 0 {
		t.Errorf("the report counts %d problems", rep.Totals.Problems)
	}
	if rep.Totals.Tokens != 3 {
		t.Errorf("%d app passwords imported, want 3", rep.Totals.Tokens)
	}
	// Every dump holds the same seeded data (test/nextcloud/README.md): the
	// users alice, bob, carol and admin, and dave skipped; their calendars
	// without the task list, trash bin, birthdays and subscription (admin 1
	// event, alice 5 + 3 + 2, bob 1 + 2, carol 1) and the address books
	// (alice 12 + 5, bob 3, carol 0), which are 15 + 20 objects in 12
	// collections; 3 app passwords; 4 shares.
	want := migrate.Totals{Users: 5, UsersSkipped: 1, Collections: 12, ObjectsAdded: 35, Tokens: 3, Shares: 4, NotMigrated: 12}
	if rep.Totals != want {
		t.Errorf("totals of the run: %+v, want %+v", rep.Totals, want)
	}
	if dry.Totals != want {
		t.Errorf("totals of the dry run: %+v, want %+v", dry.Totals, want)
	}
	if rep.Totals.ObjectsAdded != dry.Totals.ObjectsAdded {
		t.Errorf("the run added %d objects, the dry run announced %d", rep.Totals.ObjectsAdded, dry.Totals.ObjectsAdded)
	}
	statuses := map[string]string{}
	for _, u := range rep.Users {
		statuses[u.Login] = u.Status
		if u.Login == "dave" && !strings.Contains(u.Reason, "disabled") {
			t.Errorf("dave is skipped for %q, want the disabled account", u.Reason)
		}
	}
	for _, login := range []string{"alice", "bob", "carol"} {
		if statuses[login] != migrate.StatusCreated {
			t.Errorf("%s is %q in the report, want created", login, statuses[login])
		}
	}
	// The oCIS demo user admin maps to the Nextcloud admin account, so the
	// admin's calendar and address book are expected to migrate as well.
	if statuses["admin"] != migrate.StatusCreated {
		t.Errorf("admin is %q in the report, want created", statuses["admin"])
	}
	if statuses["dave"] != migrate.StatusSkipped {
		t.Errorf("dave is %q in the report, want skipped", statuses["dave"])
	}
	for _, u := range rep.Users {
		if u.Login != "alice" {
			continue
		}
		for _, c := range u.Calendars {
			if c.Name == "tasks" {
				t.Errorf("the task calendar was migrated: %+v", c)
			}
		}
		if u.Tokens.Imported != 2 {
			t.Errorf("alice's tokens: %+v, want 2 imported", u.Tokens)
		}
	}

	left := func(what, owner, name string) *migrate.NotMigrated {
		for i := range rep.NotMigrated {
			n := &rep.NotMigrated[i]
			if n.What == what && n.Owner == owner && n.Name == name {
				return n
			}
		}
		t.Errorf("%s %s/%s is not listed as not migrated: %+v", what, owner, name, rep.NotMigrated)
		return &migrate.NotMigrated{}
	}
	left("public link", "alice", "archive")
	left("subscription", "alice", "Holidays")
	left("birthday calendar", "alice", "contact_birthdays")
	left("task list", "alice", "tasks")
	left("calendar in the trash bin", "alice", "scratch")
	left("objects in the trash bin", "alice", "personal")
	if n := left("group share removed by a member", "alice", "work"); !strings.Contains(n.Detail, "carol") {
		t.Errorf("the removed group share does not name carol: %q", n.Detail)
	}
	left("calendar delegation", "alice", "bob")

	for _, want := range []struct{ owner, collection, grantee, access string }{
		{"alice", "work", "bob", "read-write"},
		{"alice", "work", "team", "read-only"},
		{"bob", "projects", "alice", "read-write"},
		{"alice", "friends", "bob", "read-write"},
	} {
		if !slices.ContainsFunc(rep.Shares, func(s migrate.ShareReport) bool {
			return s.Owner == want.owner && s.Collection == want.collection &&
				strings.Contains(s.Grantee, want.grantee) && s.Access == want.access && s.Status == migrate.StatusCreated
		}) {
			t.Errorf("the report lacks the share of %s/%s with %s (%s): %+v", want.owner, want.collection, want.grantee, want.access, rep.Shares)
		}
	}
}

// ocisUserID returns the oCIS id of the user with the login.
func ocisUserID(t *testing.T, admin, login string) string {
	t.Helper()
	status, _, text := do(t, ctxTimeout(t), http.MethodGet, "/graph/v1.0/users/"+login, bearerJSON(admin), nil)
	var u struct {
		ID string `json:"id"`
	}
	if status != http.StatusOK || json.Unmarshal([]byte(text), &u) != nil || u.ID == "" {
		t.Fatalf("looking up oCIS user %s: %d: %s", login, status, text)
	}
	return u.ID
}

// eventSummaries returns the sorted summaries of the events of a calendar.
func eventSummaries(t *testing.T, ctx context.Context, a account, path string) []string {
	t.Helper()
	objs, err := calClientAt(t, a).QueryCalendar(ctx, path, &caldav.CalendarQuery{
		CompRequest: caldav.CalendarCompRequest{Name: "VCALENDAR", AllProps: true, AllComps: true},
		CompFilter:  caldav.CompFilter{Name: "VCALENDAR", Comps: []caldav.CompFilter{{Name: "VEVENT"}}},
	})
	if err != nil {
		t.Fatalf("QueryCalendar %s: %v", path, err)
	}
	var out []string
	for _, o := range objs {
		out = append(out, eventSummary(t, o.Data))
	}
	slices.Sort(out)
	return out
}

// findAddressBooks returns the address books below a home, path to name.
func findAddressBooks(t *testing.T, ctx context.Context, a account, home string) map[string]string {
	t.Helper()
	c, err := carddav.NewClient(a.basic(), baseURL+compatPrefix)
	if err != nil {
		t.Fatal(err)
	}
	books, err := c.FindAddressBooks(ctx, home)
	if err != nil {
		t.Fatalf("FindAddressBooks %s: %v", home, err)
	}
	out := map[string]string{}
	for _, b := range books {
		out[b.Path] = b.Name
	}
	return out
}
