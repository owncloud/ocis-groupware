//go:build stack

package stack

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"maps"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-ical"
	"github.com/emersion/go-vcard"
	"github.com/emersion/go-webdav/caldav"
	"github.com/emersion/go-webdav/carddav"
)

// bulkCollection is a collection as a DAV client sees it: its name in the
// path and the properties a client shows.
type bulkCollection struct {
	displayName string
	color       string
	description string
	// objects are "uid|summary" pairs, sorted, so that two users compare equal
	// whatever the object names are.
	objects []string
}

// bulkCompose runs `docker compose` against the running stack. The project and
// the files come from COMPOSE_PROJECT_NAME and COMPOSE_FILE, as CI sets them.
// The test starts no containers; it only runs the admin command in the
// service's own container, which is where the admin socket is.
func bulkCompose(ctx context.Context, t *testing.T, root string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(ctx, "docker", append([]string{"compose"}, args...)...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func bulkAdmin(ctx context.Context, t *testing.T, root string, args ...string) (string, error) {
	t.Helper()
	full := append([]string{"exec", "-T", "ocis-groupware", "/ocis-groupware", "admin"}, args...)
	return bulkCompose(ctx, t, root, full...)
}

// bulkMake creates a collection with an extended MKCOL or MKCALENDAR and
// returns its path. The name is the last path segment, so it can carry any
// characters a client could send.
func bulkMake(t *testing.T, a account, kind, name, display, color, description string) (escaped, plain string) {
	t.Helper()
	var method, body string
	var path string
	if kind == "calendar" {
		path, plain = bulkPaths("calendars", a.user, name)
		method = "MKCALENDAR"
		body = `<?xml version="1.0"?><C:mkcalendar xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:A="http://apple.com/ns/ical/">` +
			`<D:set><D:prop><D:displayname>` + display + `</D:displayname>` +
			`<A:calendar-color>` + color + `</A:calendar-color>` +
			`<C:calendar-description>` + description + `</C:calendar-description>` +
			`<C:supported-calendar-component-set><C:comp name="VEVENT"/></C:supported-calendar-component-set>` +
			`</D:prop></D:set></C:mkcalendar>`
	} else {
		path, plain = bulkPaths("addressbooks", a.user, name)
		method = "MKCOL"
		body = `<?xml version="1.0"?><D:mkcol xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">` +
			`<D:set><D:prop><D:resourcetype><D:collection/><C:addressbook/></D:resourcetype>` +
			`<D:displayname>` + display + `</D:displayname>` +
			`<C:addressbook-description>` + description + `</C:addressbook-description>` +
			`</D:prop></D:set></D:mkcol>`
	}
	headers := basicHeader(a.user, a.appPassword)
	headers["Content-Type"] = "application/xml"
	status, _, resp := do(t, ctxTimeout(t), method, path, headers, strings.NewReader(body))
	if status != http.StatusCreated {
		t.Fatalf("%s %s = %d: %s", method, path, status, resp)
	}
	return path, plain
}

// bulkCollections reads the user's calendars and address books with one
// PROPFIND and their objects over CalDAV and CardDAV, keyed by the collection
// name (the last segment of its path, decoded).
func bulkCollections(t *testing.T, a account) map[string]bulkCollection {
	t.Helper()
	ctx := ctxTimeout(t)
	out := map[string]bulkCollection{}
	for _, c := range []struct{ kind, home string }{
		{"calendar", "/dav/calendars/" + a.user + "/"},
		{"addressbook", "/dav/addressbooks/" + a.user + "/"},
	} {
		headers := basicHeader(a.user, a.appPassword)
		headers["Depth"] = "1"
		headers["Content-Type"] = "application/xml"
		body := `<?xml version="1.0"?><D:propfind xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" ` +
			`xmlns:A="http://apple.com/ns/ical/" xmlns:B="urn:ietf:params:xml:ns:carddav"><D:prop>` +
			`<D:displayname/><D:resourcetype/><A:calendar-color/><C:calendar-description/><B:addressbook-description/>` +
			`</D:prop></D:propfind>`
		status, _, text := do(t, ctx, "PROPFIND", c.home, headers, strings.NewReader(body))
		if status != http.StatusMultiStatus {
			t.Fatalf("PROPFIND %s = %d: %s", c.home, status, text)
		}
		var ms struct {
			Responses []struct {
				Href      string `xml:"href"`
				Propstats []struct {
					Status string `xml:"status"`
					Prop   struct {
						DisplayName string `xml:"displayname"`
						Color       string `xml:"calendar-color"`
						CalDesc     string `xml:"calendar-description"`
						BookDesc    string `xml:"addressbook-description"`
						Type        struct {
							Inner []xml.Name `xml:",any"`
						} `xml:"resourcetype"`
					} `xml:"prop"`
				} `xml:"propstat"`
			} `xml:"response"`
		}
		if err := xml.Unmarshal([]byte(text), &ms); err != nil {
			t.Fatalf("PROPFIND %s: %v\n%s", c.home, err, text)
		}
		for _, r := range ms.Responses {
			for _, ps := range r.Propstats {
				isColl := slices.ContainsFunc(ps.Prop.Type.Inner, func(n xml.Name) bool {
					return n.Local == c.kind
				})
				if !isColl || !strings.Contains(ps.Status, "200") {
					continue
				}
				u, err := url.Parse(r.Href)
				if err != nil {
					t.Fatalf("href %q: %v", r.Href, err)
				}
				name := filepath.Base(strings.TrimSuffix(u.Path, "/"))
				coll := bulkCollection{displayName: ps.Prop.DisplayName, color: ps.Prop.Color, description: ps.Prop.CalDesc + ps.Prop.BookDesc}
				if c.kind == "calendar" {
					coll.objects = bulkEvents(t, ctx, a, u.Path)
				} else {
					coll.objects = bulkCards(t, ctx, a, u.Path)
				}
				out[c.kind+"/"+name] = coll
			}
		}
	}
	return out
}

func bulkEvents(t *testing.T, ctx context.Context, a account, path string) []string {
	t.Helper()
	objs, err := calClient(t, a.basic()).QueryCalendar(ctx, path, &caldav.CalendarQuery{
		CompRequest: caldav.CalendarCompRequest{Name: "VCALENDAR", AllProps: true, AllComps: true},
		CompFilter:  caldav.CompFilter{Name: "VCALENDAR", Comps: []caldav.CompFilter{{Name: "VEVENT"}}},
	})
	if err != nil {
		t.Fatalf("QueryCalendar %s: %v", path, err)
	}
	out := []string{}
	for _, o := range objs {
		for _, ev := range o.Data.Events() {
			uid, _ := ev.Props.Text(ical.PropUID)
			summary, _ := ev.Props.Text(ical.PropSummary)
			out = append(out, uid+"|"+summary)
		}
	}
	slices.Sort(out)
	return out
}

func bulkCards(t *testing.T, ctx context.Context, a account, path string) []string {
	t.Helper()
	objs, err := cardClient(t, a.basic()).QueryAddressBook(ctx, path, &carddav.AddressBookQuery{
		DataRequest: carddav.AddressDataRequest{AllProp: true},
	})
	if err != nil {
		t.Fatalf("QueryAddressBook %s: %v", path, err)
	}
	out := []string{}
	for _, o := range objs {
		out = append(out, o.Card.Value(vcard.FieldUID)+"|"+o.Card.Value(vcard.FieldFormattedName))
	}
	slices.Sort(out)
	return out
}

// TestBulkRoundTrip exports a fresh user's calendars and address books with
// `admin export` inside the running service's container, imports the folder
// into a second fresh user with `admin import`, and compares what both users'
// DAV clients see: the same collections with the same metadata and the same
// objects. A second import of the same folder changes nothing.
//
// The collections include one named with letters outside ASCII and two whose
// names differ only in case, which must stay apart through the export's file
// names and the import.
//
// It needs STACK_BULK=true and Docker access to the stack's compose project,
// the one COMPOSE_FILE and COMPOSE_PROJECT_NAME name. It starts no containers.
// Both users are purged from the service and deleted from oCIS, and the
// folders it wrote in the data volume are removed, when the test ends.
func TestBulkRoundTrip(t *testing.T) {
	if os.Getenv("STACK_BULK") != "true" {
		t.Skip("STACK_BULK is not true; the test runs docker compose against the stack")
	}
	needsReport(t)
	// The cleanups: each user disabled and purged, the folders removed, and
	// both users deleted from oCIS.
	const userCleanup, dirCleanup = time.Minute, time.Minute
	ctx, cancel := budget(t, 2*userCleanup+dirCleanup+2*removeBudget)
	defer cancel()
	root := repoRoot(t)

	admin := signIn(t, "admin", "admin")
	suffix := strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(randomString(t)))[:8]
	logins := [2]string{"bulka" + suffix, "bulkb" + suffix}
	var users [2]account
	for i, login := range logins {
		createOCISUser(t, admin, login)
		users[i] = signInWithAppPassword(t, login, classicPassword)
		// The user's data stays in the service after the oCIS user is gone, so
		// it is disabled and purged first; this runs before the user's removal.
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), userCleanup)
			defer cancel()
			if out, err := bulkAdmin(ctx, t, root, "principals", "disable", login); err != nil {
				t.Errorf("disabling %s: %v\n%s", login, err, out)
				return
			}
			if out, err := bulkAdmin(ctx, t, root, "principals", "purge", login, "--yes"); err != nil {
				t.Errorf("purging %s: %v\n%s", login, err, out)
			}
		})
	}
	from, to := users[0], users[1]

	// The folders live in the data volume of the distroless container, which
	// has no shell, so a throwaway container with the volume removes them.
	dir := "/data/bulk-" + suffix
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), dirCleanup)
		defer cancel()
		cid, err := bulkCompose(ctx, t, root, "ps", "--quiet", "ocis-groupware")
		if err != nil || strings.TrimSpace(cid) == "" {
			t.Errorf("finding the service container: %v\n%s", err, cid)
			return
		}
		cmd := exec.CommandContext(ctx, "docker", "run", "--rm", "--user", "0", "--entrypoint", "rm",
			"--volumes-from", strings.TrimSpace(cid), "alpine/openssl", "-rf", dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("removing %s: %v\n%s", dir, err, out)
		}
	})

	// The first user's data: two calendars whose names differ only in case, one
	// with non-ASCII letters in its name and metadata, and two address books.
	calendars := []struct{ name, display, color, description string }{
		{"work", "Work", "#ff0000ff", "Things for the office"},
		{"Work", "Work, capitalised", "#00ff00ff", "A second one"},
		{"Café Überstunden ☕", "Überstunden ☕", "#0000ffff", "Ärger mit Ö"},
	}
	for i, c := range calendars {
		path, _ := bulkMake(t, from, "calendar", c.name, c.display, c.color, c.description)
		for _, n := range []int{1, 2} {
			uid := "bulk-" + string(rune('a'+i)) + string(rune('0'+n))
			ev := utcEvent(uid, bulkEventStart(i), c.display+" "+string(rune('0'+n)))
			if status := davStatus(t, from, http.MethodPut, path+"event-"+string(rune('0'+n))+".ics", ev); status != http.StatusCreated {
				t.Fatalf("PUT into %s: %d", path, status)
			}
		}
	}
	// An event with a time zone, which has to keep it.
	zoned := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//stack test//EN\r\nBEGIN:VTIMEZONE\r\nTZID:Europe/Berlin\r\n" +
		"BEGIN:STANDARD\r\nDTSTART:19701025T030000\r\nTZOFFSETFROM:+0200\r\nTZOFFSETTO:+0100\r\nTZNAME:CET\r\nEND:STANDARD\r\n" +
		"END:VTIMEZONE\r\nBEGIN:VEVENT\r\nUID:bulk-zoned\r\nDTSTAMP:20260101T000000Z\r\n" +
		"DTSTART;TZID=Europe/Berlin:20261215T090000\r\nDTEND;TZID=Europe/Berlin:20261215T100000\r\nSUMMARY:Zoned\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	if status := davStatus(t, from, http.MethodPut, "/dav/calendars/"+from.user+"/work/zoned.ics", zoned); status != http.StatusCreated {
		t.Fatalf("PUT the zoned event: %d", status)
	}
	for _, b := range []struct{ name, display, description string }{
		{"friends", "Friends", "People I know"},
		{"Kollegen & Kolleginnen", "Kollegen", "Zürich"},
	} {
		_, plain := bulkMake(t, from, "addressbook", b.name, b.display, "", b.description)
		for i, person := range []string{"Ada Lovelace", "Grace Hopper"} {
			uid := "bulk-card-" + b.display + string(rune('0'+i))
			card := testCard(uid, person)
			if _, err := cardClient(t, from.basic()).PutAddressObject(ctx, plain+"card-"+string(rune('0'+i))+".vcf", card); err != nil {
				t.Fatalf("PutAddressObject into %s: %v", plain, err)
			}
		}
	}

	want := bulkCollections(t, from)
	for _, key := range []string{"calendar/work", "calendar/Work", "calendar/Café Überstunden ☕", "addressbook/friends", "addressbook/Kollegen & Kolleginnen"} {
		if _, ok := want[key]; !ok {
			t.Fatalf("the first user lacks %q; has %v", key, keysOf(want))
		}
	}
	if got := want["calendar/work"]; got.color != "#ff0000ff" || got.description != "Things for the office" || len(got.objects) != 3 {
		t.Fatalf("the first user's work calendar is not what the test set up: %+v", got)
	}

	// Export, over the admin socket, while the service runs.
	out, err := bulkAdmin(ctx, t, root, "export", "--user", from.user, dir+"/export")
	if err != nil {
		t.Fatalf("export: %v\n%s", err, out)
	}
	t.Logf("export:\n%s", out)

	// The folder on the host: a manifest, and file names that are plain
	// lower-case ASCII, so the two Work calendars do not share a file.
	local := t.TempDir()
	if out, err := bulkCompose(ctx, t, root, "cp", "ocis-groupware:"+dir+"/export/.", local); err != nil {
		t.Fatalf("copying the export out: %v\n%s", err, out)
	}
	raw, err := os.ReadFile(filepath.Join(local, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Version     int  `json:"version"`
		Incomplete  bool `json:"incomplete"`
		Calendars   []struct{ File, Name, DisplayName string }
		AddressBook []struct{ File, Name, DisplayName string } `json:"address_books"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("manifest.json: %v\n%s", err, raw)
	}
	if manifest.Version != 1 || manifest.Incomplete || len(manifest.Calendars) < 3 || len(manifest.AddressBook) < 2 {
		t.Errorf("unexpected manifest: %s", raw)
	}
	files := map[string]string{}
	for _, c := range manifest.Calendars {
		if prev, dup := files[strings.ToLower(c.File)]; dup {
			t.Errorf("calendars %q and %q share the file %s once case is ignored", prev, c.Name, c.File)
		}
		files[strings.ToLower(c.File)] = c.Name
		for _, r := range c.File {
			if r > 127 || r >= 'A' && r <= 'Z' {
				t.Errorf("the file name %q is not lower-case ASCII", c.File)
				break
			}
		}
		if _, err := os.Stat(filepath.Join(local, filepath.FromSlash(c.File))); err != nil {
			t.Errorf("the manifest names %s, which is not in the export: %v", c.File, err)
		}
	}

	bookFiles := map[string]string{}
	for _, b := range manifest.AddressBook {
		if prev, dup := bookFiles[strings.ToLower(b.File)]; dup {
			t.Errorf("address books %q and %q share the file %s once case is ignored", prev, b.Name, b.File)
		}
		bookFiles[strings.ToLower(b.File)] = b.Name
		for _, r := range b.File {
			if r > 127 || r >= 'A' && r <= 'Z' {
				t.Errorf("the file name %q is not lower-case ASCII", b.File)
				break
			}
		}
		if _, err := os.Stat(filepath.Join(local, filepath.FromSlash(b.File))); err != nil {
			t.Errorf("the manifest names %s, which is not in the export: %v", b.File, err)
		}
	}

	// Import into the second user, who exists and has signed in.
	importArgs := func(extra ...string) []string {
		return append(append([]string{"import", "--user", to.user}, extra...), dir+"/export")
	}
	before := bulkCollections(t, to)
	out, err = bulkAdmin(ctx, t, root, importArgs("--dry-run")...)
	if err != nil {
		t.Fatalf("import --dry-run: %v\n%s", err, out)
	}
	if after := bulkCollections(t, to); !maps.EqualFunc(before, after, func(a, b bulkCollection) bool {
		return a.displayName == b.displayName && a.color == b.color && a.description == b.description && slices.Equal(a.objects, b.objects)
	}) {
		t.Fatalf("the dry run changed the second user's data: before %v, after %v", before, after)
	}
	out, err = bulkAdmin(ctx, t, root, importArgs()...)
	t.Logf("import:\n%s", out)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if !strings.Contains(out, ", 0 problems") {
		t.Errorf("the import reports problems:\n%s", out)
	}

	got := bulkCollections(t, to)
	for key, w := range want {
		g, ok := got[key]
		if !ok {
			t.Errorf("the second user lacks %q; has %v", key, keysOf(got))
			continue
		}
		if g.displayName != w.displayName || g.color != w.color || g.description != w.description {
			t.Errorf("%s: metadata %+v, want %+v", key, g, w)
		}
		if !slices.Equal(g.objects, w.objects) {
			t.Errorf("%s: objects %v, want %v", key, g.objects, w.objects)
		}
	}
	if len(got) != len(want) {
		t.Errorf("the second user has %v, the first %v", keysOf(got), keysOf(want))
	}

	// The same folder again: everything is there, nothing is added.
	out, err = bulkAdmin(ctx, t, root, importArgs()...)
	if err != nil {
		t.Fatalf("second import: %v\n%s", err, out)
	}
	if !strings.Contains(out, ", 0 objects added") || !unchangedRe.MatchString(out) || !strings.Contains(out, ", 0 problems") || strings.Contains(out, "differ") {
		t.Errorf("the second import changed something or reports problems:\n%s", out)
	}
	if again := bulkCollections(t, to); len(again) != len(got) {
		t.Errorf("the second import changed the collections: %v", keysOf(again))
	}
}

var unchangedRe = regexp.MustCompile(`[1-9][0-9]* unchanged`)

func keysOf[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
