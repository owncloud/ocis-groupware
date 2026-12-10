//go:build stack

package stack

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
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
	"github.com/owncloud/ocis-groupware/internal/ocisgraph"
)

// radicaleStorage is one storage folder of test/radicale/storage.
type radicaleStorage struct {
	// name is the folder's name, the type of the sharing database it was
	// written with.
	name string
	// shares says whether the folder holds a sharing database.
	shares bool
	// want is what the run reports. Every tree holds the same collections
	// (test/radicale/README.md): alice's personal, work and contacts, bob's
	// projects and contacts, which are 9 objects in 5 collections; carol has no
	// oCIS user. The shares and the notes about what was left behind differ.
	want migrate.Totals
}

var radicaleStorages = []radicaleStorage{
	// 3 shares; not migrated: the disabled share, the group collection, the
	// public link, the rights rules and the task list.
	{name: "csv", shares: true, want: migrate.Totals{Users: 3, UsersSkipped: 1, Collections: 5, ObjectsAdded: 9, Shares: 3, NotMigrated: 5}},
	// No sharing database: no shares and no links; not migrated: the group
	// collection, the rights rules and the task list.
	{name: "none", want: migrate.Totals{Users: 3, UsersSkipped: 1, Collections: 5, ObjectsAdded: 9, NotMigrated: 3}},
}

// radicaleMount is where the storage folder appears inside the migration's
// container.
const radicaleMount = "/radicale"

// radicaleStack runs `docker compose` against the stack with a data volume of
// its own, for one run.
type radicaleStack struct {
	root   string
	files  []string
	volume string
}

func newRadicaleStack(t *testing.T, root string, s radicaleStorage) radicaleStack {
	t.Helper()
	files := composeFiles(t, root)
	// composeFiles ends with the classic database, which this test does not use.
	files = append(files[:len(files)-1], filepath.Join(root, "test", "stack", "radicale-data.yml"))
	return radicaleStack{root: root, files: files,
		volume: fmt.Sprintf("radicale-migrate-%s-%d", s.name, os.Getpid())}
}

// compose returns what the command printed. A failure is returned, not fatal,
// so that the refusal of a running service can be checked.
func (s radicaleStack) compose(ctx context.Context, args ...string) (string, error) {
	full := []string{"compose"}
	for _, f := range s.files {
		full = append(full, "-f", f)
	}
	cmd := exec.CommandContext(ctx, "docker", append(full, args...)...)
	cmd.Dir = s.root
	cmd.Env = append(os.Environ(), "RADICALE_DATA_VOLUME="+s.volume)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// The arguments can carry a token, so only the subcommand is named.
		err = fmt.Errorf("docker compose %s: %w\n%s", args[0], err, out)
	}
	return string(out), err
}

func (s radicaleStack) mustCompose(ctx context.Context, t *testing.T, args ...string) string {
	t.Helper()
	out, err := s.compose(ctx, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// dataFiles lists the files of the service's data directory, which may be
// stopped, with their sizes and content hashes.
func (s radicaleStack) dataFiles(ctx context.Context, t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	s.mustCompose(ctx, t, "cp", "ocis-groupware:/data/.", dir)
	var files []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		files = append(files, fmt.Sprintf("%s %d %x", rel, len(raw), sha256.Sum256(raw)))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

// migrate runs `admin migrate radicale` in a container of the service, with
// the storage folder mounted read-only, and returns the text report and the
// JSON report. The container is not removed before the JSON is copied out:
// the host cannot read a file the container's user wrote into a shared
// directory.
func (s radicaleStack) migrate(ctx context.Context, t *testing.T, storage string, st radicaleStorage, admin string, extra ...string) (string, migrate.Report, error) {
	t.Helper()
	name := fmt.Sprintf("radicale-migrate-%s-%d-%d", st.name, os.Getpid(), time.Now().UnixNano())
	args := []string{"run", "--no-deps", "-T", "--name", name,
		"-e", "GROUPWARE_MIGRATE_OCIS_TOKEN=" + admin,
		"-v", storage + ":" + radicaleMount + ":ro",
		"ocis-groupware", "admin", "migrate", "radicale", "--storage", radicaleMount,
		"--report-json", "/tmp/report.json"}
	args = append(args, extra...)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if out, err := exec.CommandContext(ctx, "docker", "rm", "--force", "--volumes", name).CombinedOutput(); err != nil {
			t.Errorf("removing the migration container %s: %v\n%s", name, err, out)
		}
	}()

	out, runErr := s.compose(ctx, args...)
	var rep migrate.Report
	local := filepath.Join(t.TempDir(), "report.json")
	// Only a run that got as far as the report leaves one.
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

// TestMigrateRadicale moves each storage folder of test/radicale into the
// stack with the service stopped, starts the service and checks what the
// users of that installation see. Every folder gets its own data volume and
// fresh oCIS users, so the folders do not affect each other.
//
// Like TestMigrateClassicInstance it changes the stack, so it runs only with
// STACK_MIGRATE=true, as its own step after the other stack tests, and needs
// Docker access to the stack's compose project. Radicale has no classic
// paths: the users reach their data through /dav.
func TestMigrateRadicale(t *testing.T) {
	if os.Getenv("STACK_MIGRATE") != "true" {
		t.Skip("STACK_MIGRATE is not true; the test changes the stack's data")
	}
	needsReport(t)
	root := repoRoot(t)
	// The cleanups: the service restored once, and per storage folder its
	// container and volume, and two users and a group in oCIS. Only one folder
	// runs at a time.
	ctx, cancel := budget(t, restoreBudget+storageCleanup+3*removeBudget)
	defer cancel()
	t.Cleanup(func() {
		// Back to the stack as it was before, with its own data.
		ctx, cancel := context.WithTimeout(context.Background(), restoreBudget)
		defer cancel()
		cmd := exec.CommandContext(ctx, "docker", "compose", "up", "--detach", "--no-deps", "--force-recreate", "ocis-groupware")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("restoring the service: %v\n%s", err, out)
		}
	})
	for _, st := range radicaleStorages {
		if !runStep(t, ctx, st.name, func(t *testing.T) { migrateRadicaleStorage(ctx, t, root, st) }) {
			break
		}
	}
}

// storageCleanup is how long removing what one storage folder added to the
// stack may take.
const storageCleanup = 2 * time.Minute

func migrateRadicaleStorage(ctx context.Context, t *testing.T, root string, st radicaleStorage) {
	s := newRadicaleStack(t, root, st)
	storage := copyStorage(t, filepath.Join(root, "test", "radicale", "storage", st.name))

	// The Radicale users exist in oCIS under the same login. A user with no
	// Radicale account is in the oCIS group the Radicale group team is matched
	// to by name; the group exists before they sign in, since the service
	// reads a user's groups when they sign in.
	admin := signIn(t, "admin", "admin")
	for _, login := range []string{"alice", "bob"} {
		createOCISUser(t, admin, login)
	}
	if st.shares {
		idClient, err := ocisgraph.New(ocisgraph.Config{
			BaseURL:    baseURL,
			HTTPClient: &http.Client{Transport: transport, Timeout: 30 * time.Second},
		})
		if err != nil {
			t.Fatal(err)
		}
		me, err := idClient.Me(ctx, signIn(t, memberUser, memberPassword))
		if err != nil {
			t.Fatal(err)
		}
		createOCISGroup(t, admin, classicTeam, me.ID)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), storageCleanup)
		defer cancel()
		// A failure is reported, but the other cleanups still run.
		if out, err := s.compose(ctx, "rm", "--stop", "--force", "ocis-groupware"); err != nil {
			t.Errorf("removing the service: %v\n%s", err, out)
		}
		if out, err := exec.CommandContext(ctx, "docker", "volume", "rm", "--force", s.volume).CombinedOutput(); err != nil {
			t.Errorf("removing volume %s: %v\n%s", s.volume, err, out)
		}
	})
	// The service with its empty data volume.
	s.mustCompose(ctx, t, "up", "--detach", "--no-deps", "--force-recreate", "ocis-groupware")
	if err := waitForStack(within(ctx, 5*time.Minute)); err != nil {
		t.Fatal(err)
	}

	// The service owns the data directory, so the migration refuses to run.
	out, _, err := s.migrate(ctx, t, storage, st, admin)
	if err == nil || !strings.Contains(out, "stop the ocis-groupware service") {
		t.Fatalf("the migration ran against a running service: %v\n%s", err, out)
	}

	s.mustCompose(ctx, t, "stop", "ocis-groupware")
	before := s.dataFiles(ctx, t)
	out, dry, err := s.migrate(ctx, t, storage, st, admin, "--dry-run")
	t.Logf("dry run:\n%s", out)
	if err != nil {
		t.Fatal(err)
	}
	if !dry.DryRun {
		t.Error("the report of the dry run does not say it was one")
	}
	if after := s.dataFiles(ctx, t); !slices.Equal(before, after) {
		t.Errorf("the dry run wrote to the data directory:\nbefore %v\nafter  %v", before, after)
	}

	out, rep, err := s.migrate(ctx, t, storage, st, admin)
	t.Logf("migration:\n%s", out)
	if err != nil {
		t.Fatal(err)
	}
	if rep.DryRun {
		t.Error("the report of the real run says it was a dry run")
	}
	checkRadicaleReport(t, st, rep, dry)

	// Only the items of the user asked for are listed, and the notes that
	// concern the whole installation stay.
	_, one, err := s.migrate(ctx, t, storage, st, admin, "--dry-run", "--user", "bob")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range one.NotMigrated {
		if n.Owner != "" && n.Owner != "bob" {
			t.Errorf("the run for bob lists %+v of another owner", n)
		}
	}
	if !slices.ContainsFunc(one.NotMigrated, func(n migrate.NotMigrated) bool { return n.What == "rights rules" }) {
		t.Errorf("the run for bob does not mention the rights rules: %+v", one.NotMigrated)
	}
	if !slices.Contains(one.Warnings, "no app passwords in Radicale; devices need a new app password") {
		t.Errorf("the run for bob lacks the app password warning: %v", one.Warnings)
	}

	s.mustCompose(ctx, t, "up", "--detach", "--no-deps", "ocis-groupware")
	if err := waitForStack(within(ctx, 5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	waitForDAVRoute(ctx, t)

	// Radicale had no app passwords, so the users sign in to oCIS and make
	// one. That binds the migrated data to their oCIS accounts.
	alice := signInWithAppPassword(t, "alice", classicPassword)
	bob := signInWithAppPassword(t, "bob", classicPassword)

	runStep(t, ctx, "alice", func(t *testing.T) {
		ctx := ctxWithin(t, ctx)
		cals := radicaleCalendars(t, ctx, alice)
		for name, want := range map[string][]string{
			"Personal": {"Café with Zoë in Köln", "Standup", "Weekly review"},
			"Work":     {"Design review", "Planning"},
		} {
			path := radicaleFind(t, cals, name)
			if got := radicaleEvents(t, ctx, alice, path); !slices.Equal(got, want) {
				t.Errorf("alice's %s holds %v, want %v", name, got, want)
			}
		}
		if names := radicaleNames(cals); slices.Contains(names, "Tasks") || slices.Contains(names, "Team calendar") {
			t.Errorf("alice sees %v, which holds a calendar that was not migrated", names)
		}
		books := radicaleBooks(t, ctx, alice)
		if n := radicaleCards(t, ctx, alice, radicaleFind(t, books, "Contacts")); n != 2 {
			t.Errorf("alice's contacts hold %d cards, want 2", n)
		}
	})

	runStep(t, ctx, "bob", func(t *testing.T) {
		ctx := ctxWithin(t, ctx)
		cals := radicaleCalendars(t, ctx, bob)
		if got := radicaleEvents(t, ctx, bob, radicaleFind(t, cals, "Projects")); !slices.Equal(got, []string{"Kickoff"}) {
			t.Errorf("bob's Projects holds %v, want the kickoff", got)
		}
		books := radicaleBooks(t, ctx, bob)
		if n := radicaleCards(t, ctx, bob, radicaleFind(t, books, "Contacts")); n != 1 {
			t.Errorf("bob's contacts hold %d card, want 1", n)
		}
		if !st.shares {
			if names := radicaleNames(cals); slices.Contains(names, "Work") {
				t.Errorf("bob sees %v, but a storage folder without a sharing database shares nothing", names)
			}
			return
		}
		// Alice's work calendar, shared read-write, is among his.
		work := radicaleFindPrefix(t, cals, "Work")
		if got := radicaleEvents(t, ctx, bob, work); !slices.Equal(got, []string{"Design review", "Planning"}) {
			t.Errorf("bob reads %v from the shared calendar", got)
		}
		if status := davStatus(t, bob, http.MethodPut, work+"from-bob.ics", utcEvent("radicale-1", "20261201T110000Z", "From Bob")); status != http.StatusCreated {
			t.Errorf("bob writes to the read-write share: %d, want 201", status)
		}
		if status := davStatus(t, bob, http.MethodDelete, work+"from-bob.ics", ""); status != http.StatusNoContent {
			t.Errorf("bob removes his event: %d, want 204", status)
		}
		// The address book alice shared with him was never enabled by her.
		if names := radicaleNames(books); len(names) != 1 {
			t.Errorf("bob sees the address books %v, want only his own", names)
		}
	})

	if !st.shares {
		return
	}
	runStep(t, ctx, "alice sees what bob shared", func(t *testing.T) {
		ctx := ctxWithin(t, ctx)
		cals := radicaleCalendars(t, ctx, alice)
		projects := radicaleFindPrefix(t, cals, "Projects")
		if got := radicaleEvents(t, ctx, alice, projects); !slices.Equal(got, []string{"Kickoff"}) {
			t.Errorf("alice reads %v from bob's calendar", got)
		}
		if status := davStatus(t, alice, http.MethodPut, projects+"from-alice.ics", utcEvent("radicale-2", "20261201T130000Z", "From Alice")); status != http.StatusCreated {
			t.Errorf("alice writes to the read-write share: %d, want 201", status)
		}
		if status := davStatus(t, alice, http.MethodDelete, projects+"from-alice.ics", ""); status != http.StatusNoContent {
			t.Errorf("alice removes her event: %d, want 204", status)
		}
	})

	runStep(t, ctx, "the group sees the calendar read-only", func(t *testing.T) {
		ctx := ctxWithin(t, ctx)
		member := signInWithAppPassword(t, memberUser, memberPassword)
		work := radicaleFindPrefix(t, radicaleCalendars(t, ctx, member), "Work")
		if got := radicaleEvents(t, ctx, member, work); !slices.Equal(got, []string{"Design review", "Planning"}) {
			t.Errorf("the group member reads %v from the shared calendar", got)
		}
		if status := davStatus(t, member, http.MethodPut, work+"not-allowed.ics", utcEvent("radicale-3", "20261201T120000Z", "Not allowed")); status != http.StatusForbidden {
			t.Errorf("the group member writes to a read-only share: %d, want 403", status)
		}
	})
}

// checkRadicaleReport checks the JSON reports of the real run and the dry run
// against what test/radicale/README.md says was seeded.
func checkRadicaleReport(t *testing.T, st radicaleStorage, rep, dry migrate.Report) {
	t.Helper()
	if rep.Totals != st.want {
		t.Errorf("totals of the run: %+v, want %+v", rep.Totals, st.want)
	}
	if dry.Totals != st.want {
		t.Errorf("totals of the dry run: %+v, want %+v", dry.Totals, st.want)
	}
	if !slices.Contains(rep.Warnings, "no app passwords in Radicale; devices need a new app password") {
		t.Errorf("the report lacks the warning that Radicale has no app passwords: %v", rep.Warnings)
	}
	statuses := map[string]string{}
	for _, u := range rep.Users {
		statuses[u.Login] = u.Status
	}
	for login, want := range map[string]string{"alice": migrate.StatusCreated, "bob": migrate.StatusCreated, "carol": migrate.StatusSkipped} {
		if statuses[login] != want {
			t.Errorf("%s is %q in the report, want %q", login, statuses[login], want)
		}
	}
	if !slices.ContainsFunc(rep.Unmapped, func(u migrate.UnmappedID) bool { return u.ID == "carol" }) {
		t.Errorf("carol is not listed without an oCIS counterpart: %+v", rep.Unmapped)
	}
	for _, u := range rep.Users {
		for _, c := range u.Calendars {
			if c.Name == "tasks" {
				t.Errorf("the task list was migrated: %+v", c)
			}
			if u.Login == "alice" && c.Name == "work" && c.Objects.Skipped != 1 {
				t.Errorf("alice's work calendar skipped %d objects, want the task", c.Objects.Skipped)
			}
		}
	}

	left := func(what, owner, name string) {
		t.Helper()
		if !slices.ContainsFunc(rep.NotMigrated, func(n migrate.NotMigrated) bool {
			return n.What == what && n.Owner == owner && n.Name == name
		}) {
			t.Errorf("%s %s/%s is not listed as not migrated: %+v", what, owner, name, rep.NotMigrated)
		}
	}
	left("task list", "alice", "tasks")
	left("group collection", "team", "team-cal")
	left("rights rules", "", "")
	if !st.shares {
		if len(rep.Shares) != 0 {
			t.Errorf("the report lists shares of a storage folder without a sharing database: %+v", rep.Shares)
		}
		return
	}
	left("public link", "alice", "personal")
	left("disabled share", "alice", "contacts")

	for _, want := range []struct{ owner, collection, grantee, access string }{
		{"alice", "work", "bob", "read-write"},
		{"alice", "work", classicTeam, "read-only"},
		{"bob", "projects", "alice", "read-write"},
	} {
		if !slices.ContainsFunc(rep.Shares, func(s migrate.ShareReport) bool {
			return s.Owner == want.owner && s.Collection == want.collection &&
				strings.Contains(s.Grantee, want.grantee) && s.Access == want.access && s.Status == migrate.StatusCreated
		}) {
			t.Errorf("the report lacks the share of %s/%s with %s (%s): %+v", want.owner, want.collection, want.grantee, want.access, rep.Shares)
		}
	}
}

// radicaleCalendars lists the calendars in the account's home, path to name.
func radicaleCalendars(t *testing.T, ctx context.Context, a account) map[string]string {
	t.Helper()
	cals, err := calClient(t, a.basic()).FindCalendars(ctx, davPrefix+"calendars/"+a.user+"/")
	if err != nil {
		t.Fatalf("FindCalendars of %s: %v", a.user, err)
	}
	out := map[string]string{}
	for _, c := range cals {
		out[c.Path] = c.Name
	}
	return out
}

// radicaleBooks lists the address books in the account's home, path to name.
func radicaleBooks(t *testing.T, ctx context.Context, a account) map[string]string {
	t.Helper()
	books, err := cardClient(t, a.basic()).FindAddressBooks(ctx, davPrefix+"addressbooks/"+a.user+"/")
	if err != nil {
		t.Fatalf("FindAddressBooks of %s: %v", a.user, err)
	}
	out := map[string]string{}
	for _, b := range books {
		out[b.Path] = b.Name
	}
	return out
}

func radicaleNames(m map[string]string) []string {
	var names []string
	for _, n := range m {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// radicaleFind returns the path of the collection with exactly this name.
func radicaleFind(t *testing.T, m map[string]string, name string) string {
	t.Helper()
	for p, n := range m {
		if n == name {
			return p
		}
	}
	t.Fatalf("no collection %q among %v", name, radicaleNames(m))
	return ""
}

// radicaleFindPrefix returns the path of the collection whose name starts
// with this one; a shared collection carries its owner in the name.
func radicaleFindPrefix(t *testing.T, m map[string]string, prefix string) string {
	t.Helper()
	for p, n := range m {
		if strings.HasPrefix(n, prefix) {
			return p
		}
	}
	t.Fatalf("no collection starting with %q among %v", prefix, radicaleNames(m))
	return ""
}

// radicaleEvents returns the sorted summaries of the events of a calendar.
func radicaleEvents(t *testing.T, ctx context.Context, a account, path string) []string {
	t.Helper()
	objs, err := calClient(t, a.basic()).QueryCalendar(ctx, path, &caldav.CalendarQuery{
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

func radicaleCards(t *testing.T, ctx context.Context, a account, book string) int {
	t.Helper()
	objs, err := cardClient(t, a.basic()).QueryAddressBook(ctx, book, &carddav.AddressBookQuery{
		DataRequest: carddav.AddressDataRequest{Props: []string{"UID"}},
	})
	if err != nil {
		t.Fatalf("QueryAddressBook %s: %v", book, err)
	}
	return len(objs)
}

// waitForDAVRoute waits until the ingress sends /dav to the new container. The
// container was replaced, and the ingress learns about it a moment after
// /healthz answers; until then oCIS answers.
func waitForDAVRoute(ctx context.Context, t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(within(ctx, time.Minute))
	for {
		_, headers, _ := do(t, ctxWithin(t, ctx), "PROPFIND", davPrefix, map[string]string{"Depth": "0"}, nil)
		if answeredByService(headers) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("/dav still reaches oCIS a while after the restart: %q", headers.Get("WWW-Authenticate"))
		}
		time.Sleep(time.Second)
	}
}

// copyStorage copies a storage folder into a temporary directory that every
// user can read, since the migration runs as the service's unprivileged user
// and must not depend on the permissions of the checkout. The copy is checked
// when the test ends: the migration has to leave the folder as it found it.
func copyStorage(t *testing.T, src string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "storage")
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			return os.Chmod(target, 0o755)
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	before := hashTree(t, dst)
	t.Cleanup(func() {
		if after := hashTree(t, dst); !slices.Equal(before, after) {
			t.Errorf("the migration changed the storage folder:\nbefore %v\nafter  %v", before, after)
		}
	})
	return dst
}

// hashTree lists the files of a folder with their modes, sizes and content hashes.
func hashTree(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		out = append(out, fmt.Sprintf("%s %v %d %x", rel, info.Mode(), info.Size(), sha256.Sum256(raw)))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}
