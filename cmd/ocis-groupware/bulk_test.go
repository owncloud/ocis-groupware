package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LukasHirt/groupkit/store"

	"github.com/owncloud/ocis-groupware/internal/principals"
)

func event(uid, summary string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//test//EN\r\nBEGIN:VEVENT\r\nUID:" + uid +
		"\r\nDTSTAMP:20260101T000000Z\r\nDTSTART:20260102T090000Z\r\nSUMMARY:" + summary + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
}

func card(uid, name string) string {
	return "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:" + uid + "\r\nFN:" + name + "\r\nN:" + name + ";;;;\r\nEND:VCARD\r\n"
}

// seedUser provisions a user with an oCIS id and no collections, which
// Provision otherwise creates.
func seedUser(t *testing.T, svc *service, sub, username string) string {
	t.Helper()
	ctx := context.Background()
	p, _, err := svc.reg.Provision(ctx, sub, username, username)
	if err != nil {
		t.Fatal(err)
	}
	owner := p.Owner
	if err := svc.reg.SetIdentity(ctx, sub, principals.Identity{OCISID: "ocis-" + username, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []store.Kind{store.KindCalendar, store.KindAddressBook} {
		cols, err := svc.store.ListCollections(ctx, owner, kind)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cols {
			if err := svc.store.DeleteCollection(ctx, c.Ref); err != nil {
				t.Fatal(err)
			}
		}
	}
	return owner
}

func (s *service) collection(t *testing.T, owner string, kind store.Kind, name string, props store.Props, objects map[string]string) {
	t.Helper()
	ref := store.CollectionRef{Owner: owner, Kind: kind, Name: name}
	if _, err := s.store.CreateCollection(context.Background(), ref, props); err != nil {
		t.Fatal(err)
	}
	for n, data := range objects {
		uid := strings.TrimSuffix(strings.TrimSuffix(n, ".ics"), ".vcf")
		if _, err := s.store.PutObject(context.Background(), ref, n, []byte(data), store.PutOptions{UID: uid}); err != nil {
			t.Fatal(err)
		}
	}
}

// snapshot is what a user holds: collection metadata and object ETags.
func (s *service) snapshot(t *testing.T, owner string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, kind := range []store.Kind{store.KindCalendar, store.KindAddressBook} {
		cols, err := s.store.ListCollections(context.Background(), owner, kind)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cols {
			key := string(kind) + "/" + c.Ref.Name
			out[key] = fmt.Sprintf("%q %q %q %d %v", c.Props.DisplayName, c.Props.Description, c.Props.Color, c.Props.Order, c.Props.Components)
			objs, err := s.store.ListObjects(context.Background(), c.Ref, store.ListOptions{})
			if err != nil {
				t.Fatal(err)
			}
			for _, o := range objs {
				out[key+"/"+o.Name] = o.ETag
			}
		}
	}
	return out
}

func seedAlice(t *testing.T, svc *service) string {
	t.Helper()
	owner := seedUser(t, svc, "sub-10", "zoe")
	svc.collection(t, owner, store.KindCalendar, "work",
		store.Props{DisplayName: "Work", Description: "office", Color: "#ff0000", Order: 2, Components: []string{"VEVENT"}},
		map[string]string{"e1.ics": event("e1", "Standup"), "e2.ics": event("e2", "Review")})
	svc.collection(t, owner, store.KindAddressBook, "people",
		store.Props{DisplayName: "People", Order: 1},
		map[string]string{"c1.vcf": card("c1", "Ann")})
	return owner
}

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func usersCSV(t *testing.T, pairs ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "users.csv")
	var b strings.Builder
	for i := 0; i < len(pairs); i += 2 {
		b.WriteString(pairs[i] + "," + pairs[i+1] + "\n")
	}
	write(t, path, b.String())
	return path
}

func TestExportWritesLayoutAndManifest(t *testing.T) {
	svc := startService(t)
	seedAlice(t, svc)
	dir := filepath.Join(t.TempDir(), "out")

	code, stdout, stderr := runMain(t, "admin", "export", "--user", "zoe", dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"calendar work", "address book people"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
	ics := read(t, filepath.Join(dir, "calendars", "work.ics"))
	if !strings.Contains(ics, "SUMMARY:Standup") || !strings.Contains(ics, "SUMMARY:Review") {
		t.Errorf("work.ics:\n%s", ics)
	}
	if !strings.Contains(read(t, filepath.Join(dir, "addressbooks", "people.vcf")), "FN:Ann") {
		t.Error("people.vcf lacks the card")
	}
	var m struct {
		Version   int              `json:"version"`
		Calendars []map[string]any `json:"calendars"`
		Books     []map[string]any `json:"address_books"`
	}
	if err := json.Unmarshal([]byte(read(t, filepath.Join(dir, "manifest.json"))), &m); err != nil {
		t.Fatal(err)
	}
	wantCal := map[string]any{"file": "calendars/work.ics", "name": "work", "display_name": "Work", "description": "office", "color": "#ff0000", "order": float64(2)}
	wantBook := map[string]any{"file": "addressbooks/people.vcf", "name": "people", "display_name": "People", "description": "", "color": "", "order": float64(1)}
	if m.Version != 1 || len(m.Calendars) != 1 || len(m.Books) != 1 ||
		fmt.Sprint(m.Calendars[0]) != fmt.Sprint(wantCal) || fmt.Sprint(m.Books[0]) != fmt.Sprint(wantBook) {
		t.Errorf("manifest = %+v", m)
	}
}

func TestExportRefusesNonEmptyDir(t *testing.T) {
	svc := startService(t)
	seedAlice(t, svc)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "keep.txt"), "x")

	code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir)
	if code != 1 || !strings.Contains(stderr, "not empty") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if read(t, filepath.Join(dir, "keep.txt")) != "x" {
		t.Error("the existing file changed")
	}
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err == nil {
		t.Error("a manifest was written")
	}
	// An empty directory that exists is fine.
	if code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", t.TempDir()); code != 0 {
		t.Errorf("empty dir: exit %d, stderr %q", code, stderr)
	}
}

func TestExportUnknownUser(t *testing.T) {
	startService(t)
	dir := filepath.Join(t.TempDir(), "out")
	code, _, stderr := runMain(t, "admin", "export", "--user", "nobody", dir)
	if code != 1 || !strings.Contains(stderr, "user not found") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

func TestExportReportsSkippedObjectsAndExitsOne(t *testing.T) {
	svc := startService(t)
	owner := seedAlice(t, svc)
	ref := store.CollectionRef{Owner: owner, Kind: store.KindCalendar, Name: "work"}
	if _, err := svc.store.PutObject(context.Background(), ref, "broken, one.ics", []byte("garbage"), store.PutOptions{}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "out")

	code, stdout, _ := runMain(t, "admin", "export", "--user", "zoe", dir)
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(stdout, "1 object was left out because it does not parse") || !strings.Contains(stdout, "broken, one.ics") {
		t.Errorf("the report does not name the skipped object:\n%s", stdout)
	}
	// The file is complete as far as the service could write it, and kept.
	if !strings.Contains(read(t, filepath.Join(dir, "calendars", "work.ics")), "SUMMARY:Standup") {
		t.Error("work.ics lacks the readable events")
	}
}

// fakeAdmin serves handler on a unix socket and points the admin command at it.
func fakeAdmin(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	dir := shortDir(t)
	t.Setenv("GROUPWARE_DATA_DIR", dir)
	t.Setenv("GROUPWARE_ADMIN_SOCKET", "")
	t.Setenv("GROUPWARE_OIDC_ISSUER", "")
	l, err := net.Listen("unix", filepath.Join(dir, "admin.sock"))
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: time.Minute}
	go func() { _ = srv.Serve(l) }()
	t.Cleanup(func() { _ = srv.Close() })
}

const oneCollection = `[{"kind":"calendar","name":"work","display_name":"Work","description":"","color":"","order":0}]`

func TestExportTruncatedBodyLeavesNoFile(t *testing.T) {
	fakeAdmin(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/collections") {
			_, _ = w.Write([]byte(oneCollection))
			return
		}
		// Promise more than is sent, so the body ends early.
		w.Header().Set("Content-Length", "5000")
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\n"))
	})
	dir := filepath.Join(t.TempDir(), "out")
	code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir)
	if code != 1 || !strings.Contains(stderr, "work") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	entries, _ := filepath.Glob(filepath.Join(dir, "*", "*"))
	if len(entries) > 0 {
		t.Errorf("files left behind: %v", entries)
	}
	if !strings.Contains(stderr, "incomplete") {
		t.Errorf("the error does not say the folder is incomplete: %q", stderr)
	}
	// The manifest lists what completed, which is nothing here.
	if m := read(t, filepath.Join(dir, "manifest.json")); strings.Contains(m, "work") || !strings.Contains(m, `"incomplete": true`) {
		t.Errorf("manifest should be marked incomplete and list nothing:\n%s", m)
	}
}

func TestExportWithoutTrailerIsAnError(t *testing.T) {
	fakeAdmin(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/collections") {
			_, _ = w.Write([]byte(oneCollection))
			return
		}
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
	})
	dir := filepath.Join(t.TempDir(), "out")
	code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir)
	if code != 1 || !strings.Contains(stderr, "complete") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if matches, _ := filepath.Glob(filepath.Join(dir, "calendars", "*")); len(matches) > 0 {
		t.Errorf("files left behind: %v", matches)
	}
}

func TestImportLayoutRoundTrip(t *testing.T) {
	svc := startService(t)
	alice := seedAlice(t, svc)
	dir := filepath.Join(t.TempDir(), "out")
	if code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir); code != 0 {
		t.Fatalf("export: exit %d, %q", code, stderr)
	}
	csv := usersCSV(t, "yan", "ocis-yan")

	code, stdout, stderr := runMain(t, "admin", "import", "--user", "yan", "--users", csv, dir)
	if code != 0 {
		t.Fatalf("import: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "calendar work: created") || !strings.Contains(stdout, "address book people: created") {
		t.Errorf("report:\n%s", stdout)
	}
	p, ok := svc.reg.LookupUsername("yan")
	if !ok || p != "migrated-ocis-yan" {
		t.Fatalf("owner = %q, %v", p, ok)
	}
	want, got := svc.snapshot(t, alice), svc.snapshot(t, p)
	if len(want) != 5 || fmt.Sprint(want) != fmt.Sprint(got) {
		t.Errorf("collections differ:\nwant %v\n got %v", want, got)
	}
}

func TestImportFlatFolder(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "holidays.ics"), event("h1", "Easter"))
	write(t, filepath.Join(dir, "friends.vcf"), card("f1", "Bob"))
	write(t, filepath.Join(dir, "notes.txt"), "ignored")

	code, stdout, stderr := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	snap := svc.snapshot(t, owner)
	for _, k := range []string{"calendar/holidays", "addressbook/friends"} {
		if _, ok := snap[k]; !ok {
			t.Errorf("no %s in %v", k, snap)
		}
	}
	if !strings.Contains(stdout, "calendar holidays: created; 1 added") {
		t.Errorf("report:\n%s", stdout)
	}
}

func TestImportMixedFolderReportsLooseFiles(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "calendars", "work.ics"), event("w1", "Plan"))
	write(t, filepath.Join(dir, "stray.ics"), event("s1", "Stray"))

	code, stdout, stderr := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	snap := svc.snapshot(t, owner)
	if _, ok := snap["calendar/work"]; !ok {
		t.Errorf("work was not imported: %v", snap)
	}
	if _, ok := snap["calendar/stray"]; ok {
		t.Error("the loose file was read")
	}
	if !strings.Contains(stdout, "stray.ics") || !strings.Contains(stdout, "not read") {
		t.Errorf("the loose file is not reported:\n%s", stdout)
	}
}

func TestImportSlugsAndCollisions(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "calendars", "one.ics"), event("a", "A"))
	write(t, filepath.Join(dir, "calendars", "two.ics"), event("b", "B"))
	write(t, filepath.Join(dir, "calendars", "three.ics"), event("c", "C"))
	write(t, filepath.Join(dir, "calendars", "four.ics"), event("d", "D"))
	write(t, filepath.Join(dir, "manifest.json"), `{"version":1,"calendars":[
	  {"file":"calendars/one.ics","name":"Team/Plans","display_name":"One"},
	  {"file":"calendars/two.ics","name":"team-plans","display_name":"Two"},
	  {"file":"calendars/three.ics","name":"Team//Plans","display_name":"Three"},
	  {"file":"calendars/four.ics","name":"fine name","display_name":"Four"}],"address_books":[]}`)

	code, stdout, stderr := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	snap := svc.snapshot(t, owner)
	// Sorted by file: four, one, three, two. "fine name" is a valid name and
	// stays. one -> team-plans, three -> team-plans-2 (slug of "Team//Plans"
	// is team-plans), two ("team-plans", valid, but taken) -> team-plans-3.
	for _, k := range []string{"calendar/fine name", "calendar/team-plans", "calendar/team-plans-2", "calendar/team-plans-3"} {
		if _, ok := snap[k]; !ok {
			t.Errorf("no %s in %v", k, snap)
		}
	}
	if !strings.Contains(snap["calendar/team-plans"], `"One"`) || !strings.Contains(snap["calendar/team-plans-2"], `"Three"`) ||
		!strings.Contains(snap["calendar/team-plans-3"], `"Two"`) {
		t.Errorf("wrong collections under the names: %v", snap)
	}
	for _, want := range []string{"Team/Plans", "team-plans-2", "team-plans-3"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("report lacks %q:\n%s", want, stdout)
		}
	}
}

func TestImportDryRun(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "work.ics"), event("w1", "Plan"))

	code, stdout, stderr := runMain(t, "admin", "import", "--user", "amy", "--dry-run", dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if len(svc.snapshot(t, owner)) != 0 {
		t.Error("a dry run wrote")
	}
	if !strings.Contains(stdout, "Dry run") || !strings.Contains(stdout, "would create") || !strings.Contains(stdout, "1 to add") {
		t.Errorf("report:\n%s", stdout)
	}
	// Nor does it create the user.
	code, _, _ = runMain(t, "admin", "import", "--user", "newbie", "--users", usersCSV(t, "newbie", "ocis-newbie"), "--dry-run", dir)
	if _, ok := svc.reg.LookupUsername("newbie"); code != 0 || ok {
		t.Errorf("exit %d, principal created: %v", code, ok)
	}
}

func TestImportReportJSON(t *testing.T) {
	svc := startService(t)
	seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "work.ics"), event("w1", "Plan"))
	out := filepath.Join(t.TempDir(), "report.json")

	if code, _, stderr := runMain(t, "admin", "import", "--user", "amy", "--report-json", out, dir); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var rep struct {
		DryRun bool `json:"dry_run"`
		Users  []struct {
			Login     string `json:"login"`
			Owner     string `json:"owner"`
			Calendars []struct {
				Name    string `json:"name"`
				Status  string `json:"status"`
				Objects struct {
					Added int `json:"added"`
				} `json:"objects"`
			} `json:"calendars"`
		} `json:"users"`
	}
	if err := json.Unmarshal([]byte(read(t, out)), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Users) != 1 || rep.Users[0].Login != "amy" || len(rep.Users[0].Calendars) != 1 ||
		rep.Users[0].Calendars[0].Name != "work" || rep.Users[0].Calendars[0].Objects.Added != 1 {
		t.Errorf("report = %+v", rep)
	}
	if info, err := os.Stat(out); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v", info, err)
	}
}

func TestImportExitCodeOnProblems(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "good.ics"), event("g1", "Fine"))
	write(t, filepath.Join(dir, "bad.ics"), "this is not a calendar")

	code, stdout, stderr := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(stdout, "bad") || !strings.Contains(stdout, "failed") {
		t.Errorf("report:\n%s", stdout)
	}
	if !strings.Contains(stderr, "problems") {
		t.Errorf("stderr %q", stderr)
	}
	// The rest went on.
	if _, ok := svc.snapshot(t, owner)["calendar/good"]; !ok {
		t.Error("good.ics was not imported")
	}
}

func TestImportSameUserLabelsRecodedEventsAsDifferent(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-11", "amy")
	// Stored the way a client may send it, with bare line feeds, which the
	// service's encoder writes as CRLF.
	svc.collection(t, owner, store.KindCalendar, "work", store.Props{DisplayName: "Work", Components: []string{"VEVENT"}},
		map[string]string{"e1.ics": "BEGIN:VCALENDAR\nPRODID:-//x//EN\nVERSION:2.0\nBEGIN:VEVENT\nSUMMARY:Standup\nUID:e1\nDTSTAMP:20260101T000000Z\nDTSTART:20260102T090000Z\nEND:VEVENT\nEND:VCALENDAR\n"})
	dir := filepath.Join(t.TempDir(), "out")
	if code, _, stderr := runMain(t, "admin", "export", "--user", "amy", dir); code != 0 {
		t.Fatalf("export: %q", stderr)
	}
	code, stdout, _ := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stdout, "1 differ") || !strings.Contains(stdout, "if these files came from this same user, the 1 object that differs is most likely an event") {
		t.Errorf("the report does not explain the difference:\n%s", stdout)
	}
}

// captured is what a fake service saw of an import.
type captured struct {
	mu    sync.Mutex
	query []map[string]string
	token []string
}

func (c *captured) handler(answer func(w http.ResponseWriter, r *http.Request) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := map[string]string{}
		for k, v := range r.URL.Query() {
			q[k] = v[0]
		}
		c.mu.Lock()
		c.query = append(c.query, q)
		c.token = append(c.token, r.Header.Get("X-OCIS-Token"))
		c.mu.Unlock()
		if answer != nil && answer(w, r) {
			return
		}
		_, _ = w.Write([]byte(`{"owner":"migrated-ocis-yan","principal":"created","collection":"created","objects":{"added":1,"unchanged":0,"different":0,"skipped":0,"failed":0},"problems":[]}`))
	}
}

func TestImportSendsMappedIDAndTokenButNotOnTheCommandLine(t *testing.T) {
	var c captured
	fakeAdmin(t, c.handler(nil))
	t.Setenv("GROUPWARE_MIGRATE_OCIS_TOKEN", "s3cret")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "work.ics"), event("w1", "Plan"))

	code, stdout, stderr := runMain(t, "admin", "import", "--user", "yan", "--users", usersCSV(t, "yan", "ocis-yan"), dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if len(c.query) != 1 || c.query[0]["ocis_id"] != "ocis-yan" || c.query[0]["user"] != "yan" || c.query[0]["kind"] != "calendar" ||
		c.query[0]["name"] != "work" || c.token[0] != "s3cret" {
		t.Errorf("query %v, token %v", c.query, c.token)
	}
	if strings.Contains(stdout+stderr, "s3cret") {
		t.Error("the token is in the output")
	}
	// Without a CSV entry no id is sent, and the service decides.
	c.query, c.token = nil, nil
	code, _, _ = runMain(t, "admin", "import", "--user", "other", "--users", usersCSV(t, "yan", "ocis-yan"), dir)
	if _, has := c.query[0]["ocis_id"]; code != 0 || has {
		t.Errorf("exit %d, query %v", code, c.query)
	}
}

func TestImportServerRefusals(t *testing.T) {
	var c captured
	fakeAdmin(t, c.handler(func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Query().Get("name") == "busy" {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":"an import is running"}`))
			return true
		}
		return false
	}))
	dir := t.TempDir()
	write(t, filepath.Join(dir, "busy.ics"), event("b", "B"))
	write(t, filepath.Join(dir, "ok.ics"), event("o", "O"))
	code, stdout, _ := runMain(t, "admin", "import", "--user", "yan", dir)
	if code != 1 || !strings.Contains(stdout, "an import is running") || len(c.query) != 2 {
		t.Errorf("exit %d, %d requests:\n%s", code, len(c.query), stdout)
	}
}

func TestImportUserNotFoundStops(t *testing.T) {
	var c captured
	fakeAdmin(t, c.handler(func(w http.ResponseWriter, _ *http.Request) bool {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"user not found: there is no principal","scope":"user"}`))
		return true
	}))
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.ics"), event("a", "A"))
	write(t, filepath.Join(dir, "b.ics"), event("b", "B"))
	code, _, stderr := runMain(t, "admin", "import", "--user", "ghost", dir)
	if code != 1 || !strings.Contains(stderr, "user not found") || len(c.query) != 1 {
		t.Errorf("exit %d, %d requests, stderr %q", code, len(c.query), stderr)
	}
}

func TestBulkUsage(t *testing.T) {
	cases := map[string][]string{
		"export without user":     {"admin", "export", "dir"},
		"export without dir":      {"admin", "export", "--user", "a"},
		"export with two dirs":    {"admin", "export", "--user", "a", "d1", "d2"},
		"export with import flag": {"admin", "export", "--user", "a", "--dry-run", "d"},
		"import without user":     {"admin", "import", "dir"},
		"import without dir":      {"admin", "import", "--user", "a"},
		"import two users":        {"admin", "import", "--user", "a", "--user", "b", "d"},
		"import missing dir":      {"admin", "import", "--user", "a", filepath.Join(os.TempDir(), "gw-does-not-exist")},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			startService(t)
			code, _, stderr := runMain(t, args...)
			if code == 0 || stderr == "" {
				t.Errorf("exit %d, stderr %q", code, stderr)
			}
		})
	}
	startService(t)
	if code, _, stderr := runMain(t, "admin", "import", "--user", "a", t.TempDir()); code != 1 || !strings.Contains(stderr, "no .ics or .vcf") {
		t.Errorf("empty dir: exit %d, stderr %q", code, stderr)
	}
}

func TestImportRejectsBadManifest(t *testing.T) {
	startService(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "calendars", "a.ics"), event("a", "A"))
	write(t, filepath.Join(dir, "manifest.json"), `{"version":2}`)
	code, _, stderr := runMain(t, "admin", "import", "--user", "a", dir)
	if code != 1 || !strings.Contains(stderr, "manifest") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

func TestImportManifestEntryWithoutFileAndEscapingPath(t *testing.T) {
	svc := startService(t)
	seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "calendars", "a.ics"), event("a", "A"))
	write(t, filepath.Join(dir, "manifest.json"), `{"version":1,"calendars":[
	  {"file":"calendars/a.ics","name":"a"},
	  {"file":"calendars/gone.ics","name":"gone"},
	  {"file":"../outside.ics","name":"out"}],"address_books":[]}`)
	code, stdout, _ := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 1 || !strings.Contains(stdout, "gone") || !strings.Contains(stdout, "outside.ics") || !strings.Contains(stdout, "calendar a: created") {
		t.Errorf("exit %d:\n%s", code, stdout)
	}
}

func TestExportNamesFilesPortablyAndRoundTrips(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-10", "zoe")
	long := strings.Repeat("x", 250)
	for i, name := range []string{".hidden", "Work", "work", long} {
		svc.collection(t, owner, store.KindCalendar, name, store.Props{DisplayName: "Cal " + name[:1], Order: i, Components: []string{"VEVENT"}},
			map[string]string{fmt.Sprintf("e%d.ics", i): event(fmt.Sprintf("e%d", i), "S")})
	}
	dir := filepath.Join(t.TempDir(), "out")
	if code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir); code != 0 {
		t.Fatalf("export: exit %d, %q", code, stderr)
	}
	files, _ := os.ReadDir(filepath.Join(dir, "calendars"))
	seen := map[string]bool{}
	for _, f := range files {
		if strings.HasPrefix(f.Name(), ".") || len(f.Name()) > 200+4 {
			t.Errorf("unportable file name %q", f.Name())
		}
		if seen[strings.ToLower(f.Name())] {
			t.Errorf("names differ only in case: %q", f.Name())
		}
		seen[strings.ToLower(f.Name())] = true
	}
	if len(files) != 4 {
		t.Fatalf("%d files, want 4", len(files))
	}
	m := read(t, filepath.Join(dir, "manifest.json"))
	for _, name := range []string{`"name": ".hidden"`, `"name": "Work"`, `"name": "work"`, `"name": "` + long + `"`} {
		if !strings.Contains(m, name) {
			t.Errorf("manifest lacks %.40s", name)
		}
	}
	code, stdout, stderr := runMain(t, "admin", "import", "--user", "yan", "--users", usersCSV(t, "yan", "ocis-yan"), dir)
	if code != 0 {
		t.Fatalf("import: exit %d, %q, %q", code, stdout, stderr)
	}
	want, got := svc.snapshot(t, owner), svc.snapshot(t, "migrated-ocis-yan")
	if len(want) != 8 || fmt.Sprint(want) != fmt.Sprint(got) {
		t.Errorf("collections differ:\nwant %v\n got %v", want, got)
	}
}

func TestImportManifestFileThatWasNotScannedFails(t *testing.T) {
	svc := startService(t)
	seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "calendars", "a.ics"), event("a", "A"))
	write(t, filepath.Join(dir, "calendars", ".hid.ics"), event("h", "H"))
	if err := os.MkdirAll(filepath.Join(dir, "calendars", "d.ics"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "manifest.json"), `{"version":1,"calendars":[
	  {"file":"calendars/a.ics","name":"a"},
	  {"file":"calendars/.hid.ics","name":"hid"},
	  {"file":"calendars/d.ics","name":"dir"}],"address_books":[]}`)
	code, stdout, _ := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 1 || strings.Count(stdout, "failed") < 2 || !strings.Contains(stdout, "calendar a: created") {
		t.Errorf("exit %d:\n%s", code, stdout)
	}
}

func TestImportDoesNotFollowSymlinkedFolders(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-11", "amy")
	elsewhere := t.TempDir()
	write(t, filepath.Join(elsewhere, "x.ics"), event("x", "X"))
	dir := t.TempDir()
	write(t, filepath.Join(dir, "addressbooks", "p.vcf"), card("p", "P"))
	if err := os.Symlink(elsewhere, filepath.Join(dir, "calendars")); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 0 || !strings.Contains(stdout, "symbolic link") || len(svc.snapshot(t, owner)) != 2 {
		t.Errorf("exit %d, %v:\n%s", code, svc.snapshot(t, owner), stdout)
	}
}

func TestExportStalledDownloadTimesOut(t *testing.T) {
	old := bulkIdleTimeout
	bulkIdleTimeout = 200 * time.Millisecond
	t.Cleanup(func() { bulkIdleTimeout = old })
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	fakeAdmin(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/collections") {
			_, _ = w.Write([]byte(oneCollection))
			return
		}
		w.Header().Set("Content-Length", "5000")
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\n"))
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	dir := filepath.Join(t.TempDir(), "out")
	start := time.Now()
	code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir)
	if code != 1 || time.Since(start) > 10*time.Second || !strings.Contains(stderr, "no data") {
		t.Errorf("exit %d after %v, stderr %q", code, time.Since(start), stderr)
	}
	if matches, _ := filepath.Glob(filepath.Join(dir, "calendars", "*")); len(matches) > 0 {
		t.Errorf("files left behind: %v", matches)
	}
}

// asciiFiles checks that every file of a folder is plain ASCII and that no two
// names are the same to a case-insensitive filesystem.
func asciiFiles(t *testing.T, dir string, want int) {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range files {
		for _, r := range f.Name() {
			if r > 126 || r < 32 {
				t.Errorf("file name %q is not ASCII", f.Name())
			}
		}
		if seen[strings.ToLower(f.Name())] {
			t.Errorf("duplicate file name %q", f.Name())
		}
		seen[strings.ToLower(f.Name())] = true
	}
	if len(files) != want {
		t.Errorf("%d files in %s, want %d", len(files), dir, want)
	}
}

func TestExportKeepsNamesApartThatFilesystemsFold(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-10", "zoe")
	names := []string{"\u03c3", "\u03c2", "\ud55c", "\u1112\u1161\u11ab", "caf\u00e9", "cafe\u0301", "work", "Work"}
	for i, name := range names {
		svc.collection(t, owner, store.KindCalendar, name, store.Props{DisplayName: fmt.Sprint("C", i), Components: []string{"VEVENT"}},
			map[string]string{fmt.Sprintf("e%d.ics", i): event(fmt.Sprintf("e%d", i), "S")})
	}
	dir := filepath.Join(t.TempDir(), "out")
	if code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir); code != 0 {
		t.Fatalf("export: exit %d, %q", code, stderr)
	}
	asciiFiles(t, filepath.Join(dir, "calendars"), len(names))
	code, stdout, stderr := runMain(t, "admin", "import", "--user", "yan", "--users", usersCSV(t, "yan", "ocis-yan"), dir)
	if code != 0 {
		t.Fatalf("import: exit %d, %q, %q", code, stdout, stderr)
	}
	want, got := svc.snapshot(t, owner), svc.snapshot(t, "migrated-ocis-yan")
	if len(want) != 2*len(names) || fmt.Sprint(want) != fmt.Sprint(got) {
		t.Errorf("collections differ:\nwant %v\n got %v", want, got)
	}
}

func TestExportAvoidsWindowsReservedNames(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-10", "zoe")
	names := []string{"con", "NUL", "com1", "lpt9", "aux.work", "prn"}
	for i, name := range names {
		svc.collection(t, owner, store.KindCalendar, name, store.Props{Components: []string{"VEVENT"}},
			map[string]string{fmt.Sprintf("e%d.ics", i): event(fmt.Sprintf("e%d", i), "S")})
	}
	dir := filepath.Join(t.TempDir(), "out")
	if code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir); code != 0 {
		t.Fatalf("export: exit %d, %q", code, stderr)
	}
	files, _ := os.ReadDir(filepath.Join(dir, "calendars"))
	if len(files) != len(names) {
		t.Fatalf("%d files, want %d", len(files), len(names))
	}
	for _, f := range files {
		stem, _, _ := strings.Cut(strings.ToUpper(f.Name()), ".")
		switch stem {
		case "CON", "PRN", "AUX", "NUL", "COM1", "LPT9":
			t.Errorf("reserved file name %q", f.Name())
		}
	}
}

func TestExportRefusesToOverwriteAFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	target := filepath.Join(dir, "calendars", "work.ics")
	fakeAdmin(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/collections") {
			_, _ = w.Write([]byte(oneCollection))
			return
		}
		// Someone else puts a file there while the download runs.
		write(t, target, "precious")
		w.Header().Set("Trailer", "X-Export-Skipped")
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
		w.Header().Set("X-Export-Skipped", "0")
	})
	code, _, stderr := runMain(t, "admin", "export", "--user", "zoe", dir)
	if code != 1 || !strings.Contains(stderr, "exists") || read(t, target) != "precious" {
		t.Errorf("exit %d, stderr %q, file %q", code, stderr, read(t, target))
	}
}

func TestImportRefusesAnIncompleteExport(t *testing.T) {
	svc := startService(t)
	owner := seedUser(t, svc, "sub-11", "amy")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "calendars", "a.ics"), event("a", "A"))
	write(t, filepath.Join(dir, "manifest.json"), `{"version":1,"incomplete":true,"calendars":[{"file":"calendars/a.ics","name":"a"}],"address_books":[]}`)
	code, _, stderr := runMain(t, "admin", "import", "--user", "amy", dir)
	if code != 1 || !strings.Contains(stderr, "incomplete") || len(svc.snapshot(t, owner)) != 0 {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if code, _, stderr := runMain(t, "admin", "import", "--user", "amy", "--allow-incomplete", dir); code != 0 {
		t.Errorf("--allow-incomplete: exit %d, %q", code, stderr)
	}
}

func TestMoveNewRemovesItsPlaceholderWhenTheMoveFails(t *testing.T) {
	dir := t.TempDir()
	to := filepath.Join(dir, "target.ics")
	// The source does not exist, so the link fails for a reason other than
	// the name being taken, and then the rename fails after the placeholder.
	if err := moveNew(filepath.Join(dir, "missing"), to); err == nil {
		t.Fatal("moveNew succeeded")
	}
	if _, err := os.Lstat(to); err == nil {
		t.Error("a placeholder was left behind")
	}
}

// A refusal the service marks as the user's, not the collection's, would
// meet every other file too, so the run stops at the first. Other refusals
// fail only their file.
func TestImportUserRefusalStops(t *testing.T) {
	for _, tc := range []struct {
		msg, scope string
		requests   int
	}{
		{"the user is disabled in the service", "user", 1},
		{`the user has the oCIS id "ocis-a" in the service, not "ocis-b"`, "user", 1},
		{`the name "yan" belongs to another user of the service (owner sub-9)`, "user", 1},
		{`principals: username is taken by another principal: "yan" belongs to owner "sub-9"`, "user", 1},
		{"the collection is shared with the user, not owned", "", 2},
	} {
		t.Run(tc.msg, func(t *testing.T) {
			var c captured
			fakeAdmin(t, c.handler(func(w http.ResponseWriter, _ *http.Request) bool {
				w.WriteHeader(http.StatusConflict)
				answer := map[string]string{"error": tc.msg}
				if tc.scope != "" {
					answer["scope"] = tc.scope
				}
				body, _ := json.Marshal(answer)
				_, _ = w.Write(body)
				return true
			}))
			dir := t.TempDir()
			write(t, filepath.Join(dir, "a.ics"), event("a", "A"))
			write(t, filepath.Join(dir, "b.ics"), event("b", "B"))
			code, stdout, stderr := runMain(t, "admin", "import", "--user", "yan", dir)
			if code != 1 || !strings.Contains(stdout+stderr, tc.msg) || len(c.query) != tc.requests {
				t.Errorf("exit %d, %d requests, want %d; stderr %q", code, len(c.query), tc.requests, stderr)
			}
		})
	}
}

// Objects deleted while the export ran are missing from the file, so the
// export says how many and exits 1, like for objects left out.
func TestExportReportsVanishedObjectsAndExitsOne(t *testing.T) {
	fakeAdmin(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/collections") {
			_, _ = w.Write([]byte(oneCollection))
			return
		}
		w.Header().Set("Trailer", "X-Export-Skipped, X-Export-Skipped-Names, X-Export-Vanished")
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
		w.Header().Set("X-Export-Skipped", "0")
		w.Header().Set("X-Export-Vanished", "2")
	})
	dir := filepath.Join(t.TempDir(), "out")
	code, stdout, stderr := runMain(t, "admin", "export", "--user", "zoe", dir)
	if code != 1 || !strings.Contains(stdout, "2 objects were deleted while the export ran") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if read(t, filepath.Join(dir, "calendars", "work.ics")) == "" {
		t.Error("the file was not kept")
	}
}
