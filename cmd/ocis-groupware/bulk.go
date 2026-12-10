package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/LukasHirt/groupkit/store"

	"github.com/owncloud/ocis-groupware/internal/migrate"
	"github.com/owncloud/ocis-groupware/internal/migrate/idmap"
	"github.com/owncloud/ocis-groupware/internal/termsafe"
)

const bulkUsage = `       ocis-groupware admin [--config <file>] [--socket <path>] export --user <user> <dir>
       ocis-groupware admin [--config <file>] [--socket <path>] import --user <user>
                    [--users <file>] [--dry-run] [--report-json <file>]
                    [--allow-incomplete] <dir>

export writes every calendar and address book the user owns to <dir>, which
must be empty or missing: calendars/<name>.ics, addressbooks/<name>.vcf and a
manifest.json with each collection's display name, description, color and
order. Shares are not exported. If the service could not read an object, the
export names it and exits with 1. Objects deleted while the export runs are
counted, and the export exits with 1 too.

import reads that layout, or a flat folder of .ics and .vcf files, each
becoming one collection named after the file. Next to calendars/ or
addressbooks/, loose files are listed in the report and not read. A name the
service does not accept becomes a slug; names that end up equal get -2, -3
in the order of the files, and the report says so.

Both commands talk to the running service over its admin socket; it does not
need to stop. <user> is a username or an oCIS user id. Importing creates a
user who has not signed in yet, as migrate does: --users takes a CSV file
with the username and the oCIS id, or GROUPWARE_MIGRATE_OCIS_TOKEN lets the
service look the user up in oCIS.

A collection that exists is not changed except by new objects. An object that
is already there with the same content is left alone, and one that differs is
kept as it is and counted as different. The service stores events re-encoded,
so importing an export into the user it came from reports most events as
different. The stored copies are left unchanged.

File names in an export are plain ASCII and do not tell the collection's name;
manifest.json does. An export that failed marks its manifest incomplete, and
import refuses that folder.

  --dry-run         write nothing, print what would happen
  --report-json     also write the report as JSON to this file
  --allow-incomplete
                    import a folder whose export did not finish

import exits with 1 when the report lists failed collections or objects.
`

// errBulkProblems is an import that finished with failed collections or
// objects. The report already names them.
var errBulkProblems = errors.New("the import finished with problems, see the report")

// errBulkSkipped is an export that left objects out.
var errBulkSkipped = errors.New("the export left out objects that do not parse, see above")

// errBulkVanished is an export that missed objects deleted while it ran.
var errBulkVanished = errors.New("objects were deleted while the export ran and are not in it, see above")

// bulkOptions is a parsed "export" or "import" command line.
type bulkOptions struct {
	export     bool
	user       string
	dir        string
	usersCSV   string
	dryRun     bool
	reportJSON string
	// allowIncomplete imports a folder whose manifest says the export failed.
	allowIncomplete bool
}

func parseBulk(verb string, args []string) (*bulkOptions, error) {
	o := bulkOptions{export: verb == "export"}
	var users stringList
	fs := flag.NewFlagSet(verb, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Var(&users, "user", "")
	if !o.export {
		fs.StringVar(&o.usersCSV, "users", "", "")
		fs.BoolVar(&o.dryRun, "dry-run", false, "")
		fs.StringVar(&o.reportJSON, "report-json", "", "")
		fs.BoolVar(&o.allowIncomplete, "allow-incomplete", false, "")
	}
	positional, err := parseInterleaved(fs, args)
	if err != nil {
		return nil, err
	}
	switch {
	case len(users) == 0 || strings.TrimSpace(users[0]) == "":
		return nil, fmt.Errorf("%s needs --user", verb)
	case len(users) > 1:
		return nil, fmt.Errorf("%s takes one --user", verb)
	case len(positional) == 0:
		return nil, fmt.Errorf("%s needs a directory", verb)
	case len(positional) > 1:
		return nil, fmt.Errorf("%s takes one directory", verb)
	}
	o.user, o.dir = users[0], positional[0]
	return &o, nil
}

// run runs the command. Ctrl-C and SIGTERM cancel the requests, so that an
// export removes its temporary file before it stops.
func (o *bulkOptions) run(c *adminClient, stdout io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if o.export {
		return o.runExport(ctx, c, stdout)
	}
	return o.runImport(ctx, c, stdout)
}

// stream sends a request whose body may take longer than the timeout of
// the short admin requests. It has no limit on the whole transfer, but a
// response body that delivers nothing for bulkIdleTimeout is cut. The
// request ends with ctx.
func (c *adminClient) stream(ctx context.Context, req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	client := *c.http
	client.Timeout = 0
	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		cancel(nil)
		return nil, c.transportError(err)
	}
	if resp.StatusCode != http.StatusOK {
		defer cancel(nil)
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		var answer struct {
			Scope string `json:"scope"`
		}
		_ = json.Unmarshal(raw, &answer)
		return nil, &statusError{status: resp.StatusCode, message: errorMessage(raw, resp.Status), userScope: answer.Scope == "user"}
	}
	timer := time.AfterFunc(bulkIdleTimeout, func() {
		cancel(fmt.Errorf("the service sent no data for %v", bulkIdleTimeout))
	})
	resp.Body = &idleBody{ReadCloser: resp.Body, timer: timer, cancel: cancel, ctx: ctx}
	return resp, nil
}

// idleBody cuts the request when a read waits longer than the idle timeout.
type idleBody struct {
	io.ReadCloser
	timer  *time.Timer
	cancel context.CancelCauseFunc
	ctx    context.Context
}

func (b *idleBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.timer.Reset(bulkIdleTimeout)
	if err != nil && err != io.EOF {
		if cause := context.Cause(b.ctx); cause != nil && !errors.Is(cause, context.Canceled) {
			err = cause
		}
	}
	return n, err
}

func (b *idleBody) Close() error {
	b.timer.Stop()
	err := b.ReadCloser.Close()
	b.cancel(nil)
	return err
}

// collectionInfo is a collection as the service lists it, and as the
// manifest keeps it.
type collectionInfo struct {
	Kind        store.Kind `json:"kind,omitempty"`
	File        string     `json:"file,omitempty"`
	Name        string     `json:"name"`
	DisplayName string     `json:"display_name"`
	Description string     `json:"description"`
	Color       string     `json:"color"`
	Order       int        `json:"order"`
}

// manifest is manifest.json of an export.
type manifest struct {
	Version int `json:"version"`
	// Incomplete is set when the export failed part-way.
	Incomplete   bool             `json:"incomplete,omitempty"`
	Calendars    []collectionInfo `json:"calendars"`
	AddressBooks []collectionInfo `json:"address_books"`
}

const manifestVersion = 1

func (o *bulkOptions) runExport(ctx context.Context, c *adminClient, stdout io.Writer) error {
	if entries, err := os.ReadDir(o.dir); err == nil {
		if len(entries) > 0 {
			return fmt.Errorf("%s is not empty: export into an empty or a new directory", o.dir)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	raw, err := c.doContext(ctx, http.MethodGet, "/v1/bulk/collections?user="+url.QueryEscape(o.user), nil)
	if err != nil {
		return err
	}
	var list []collectionInfo
	if err := json.Unmarshal(raw, &list); err != nil {
		return fmt.Errorf("reading the service's answer: %w", err)
	}
	if err := os.MkdirAll(o.dir, 0o755); err != nil {
		return err
	}
	m := manifest{Version: manifestVersion, Calendars: []collectionInfo{}, AddressBooks: []collectionInfo{}}
	left, gone := 0, 0
	// File names do not depend on what a collection is called: a name may
	// start with a dot, differ from another only in case, or be longer than a
	// file name may be. The manifest keeps the exact name.
	taken := map[string]bool{}
	for _, col := range list {
		sub, ext, label := "calendars", ".ics", "calendar"
		if col.Kind == store.KindAddressBook {
			sub, ext, label = "addressbooks", ".vcf", "address book"
		}
		stem := fileStem(col.Name, strings.ReplaceAll(label, " ", ""))
		file := sub + "/" + stem + ext
		for n := 2; taken[strings.ToLower(file)]; n++ {
			file = sub + "/" + stem + "-" + strconv.Itoa(n) + ext
		}
		taken[strings.ToLower(file)] = true
		col.File = file
		skipped, vanished, names, err := o.exportOne(ctx, c, col)
		if err != nil {
			// What completed is listed, so that it can be imported.
			m.Incomplete = true
			if data, merr := json.MarshalIndent(m, "", "  "); merr == nil {
				_ = writeFileAtomic(filepath.Join(o.dir, "manifest.json"), append(data, '\n'))
			}
			return fmt.Errorf("exporting %s %s: %w; the export in %s is incomplete", label, termsafe.Clean(col.Name), err, o.dir)
		}
		_, _ = fmt.Fprintf(stdout, "%s %s: written to %s\n", label, termsafe.Clean(col.Name), col.File)
		if skipped > 0 {
			left += skipped
			_, _ = fmt.Fprintf(stdout, "  %s left out because %s not parse", plural(skipped, "object was", "objects were"), map[bool]string{true: "it does", false: "they do"}[skipped == 1])
			if len(names) > 0 {
				_, _ = fmt.Fprintf(stdout, ": %s", termsafe.Clean(strings.Join(names, ", ")))
			}
			if skipped > len(names) {
				_, _ = fmt.Fprintf(stdout, " and %d more", skipped-len(names))
			}
			_, _ = fmt.Fprintln(stdout)
		}
		if vanished > 0 {
			gone += vanished
			_, _ = fmt.Fprintf(stdout, "  %s deleted while the export ran, by a purge or a client, and %s not in the file\n",
				plural(vanished, "object was", "objects were"), map[bool]string{true: "is", false: "are"}[vanished == 1])
		}
		col.Kind = ""
		if label == "calendar" {
			m.Calendars = append(m.Calendars, col)
		} else {
			m.AddressBooks = append(m.AddressBooks, col)
		}
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(filepath.Join(o.dir, "manifest.json"), append(data, '\n')); err != nil {
		return err
	}
	var errs []error
	if left > 0 {
		errs = append(errs, errBulkSkipped)
	}
	if gone > 0 {
		errs = append(errs, errBulkVanished)
	}
	return errors.Join(errs...)
}

// exportOne downloads one collection into its file. The file appears only
// when the body arrived to its end and the service said it left nothing
// unaccounted for, so a cut connection never leaves something that looks
// like a whole export. It returns how many objects the service left out
// and the first names, and how many were deleted while it read them.
func (o *bulkOptions) exportOne(ctx context.Context, c *adminClient, col collectionInfo) (skipped, vanished int, names []string, err error) {
	q := url.Values{"user": {o.user}, "kind": {string(col.Kind)}, "name": {col.Name}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://admin/v1/bulk/export?"+q.Encode(), nil)
	if err != nil {
		return 0, 0, nil, err
	}
	resp, err := c.stream(ctx, req)
	if err != nil {
		return 0, 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	target := filepath.Join(o.dir, filepath.FromSlash(col.File))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return 0, 0, nil, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".export-*")
	if err != nil {
		return 0, 0, nil, err
	}
	done := false
	defer func() {
		if !done {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err := io.Copy(tmp, resp.Body); err != nil {
		return 0, 0, nil, fmt.Errorf("the download stopped before its end: %w", err)
	}
	// Trailers are there once the body is read to its end.
	count := resp.Trailer.Get("X-Export-Skipped")
	if count == "" {
		return 0, 0, nil, errors.New("the service did not confirm that the export is complete")
	}
	if skipped, err = strconv.Atoi(count); err != nil || skipped < 0 {
		return 0, 0, nil, fmt.Errorf("the service sent a bad skipped count %q", count)
	}
	// A service without the trailer does not count them.
	if v := resp.Trailer.Get("X-Export-Vanished"); v != "" {
		if vanished, err = strconv.Atoi(v); err != nil || vanished < 0 {
			return 0, 0, nil, fmt.Errorf("the service sent a bad vanished count %q", v)
		}
	}
	if list := resp.Trailer.Get("X-Export-Skipped-Names"); list != "" {
		for _, n := range strings.Split(list, ", ") {
			if u, err := url.PathUnescape(n); err == nil {
				n = u
			}
			names = append(names, n)
		}
	}
	if err := tmp.Chmod(0o644); err != nil {
		return 0, 0, nil, err
	}
	if err := tmp.Close(); err != nil {
		return 0, 0, nil, err
	}
	if err := moveNew(tmp.Name(), target); err != nil {
		return 0, 0, nil, err
	}
	done = true
	return skipped, vanished, names, nil
}

// fileStem makes the file name of a collection in an export: lower case
// ASCII letters, digits, dots, underscores and dashes. A name that the stem
// does not spell exactly gets the start of its hash, so two names never share
// a file, whatever the filesystem folds. The manifest has the real name.
func fileStem(name, fallback string) string {
	var b strings.Builder
	dash := false
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '.', r == '-':
			b.WriteRune(r)
			dash = false
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + 'a' - 'A')
			dash = false
		default:
			if !dash {
				b.WriteByte('-')
			}
			dash = true
		}
	}
	stem := strings.Trim(b.String(), "-.")
	if len(stem) > 100 {
		stem = strings.Trim(stem[:100], "-.")
	}
	if stem != name {
		sum := sha256.Sum256([]byte(name))
		if stem == "" {
			stem = fallback
		}
		stem += "-" + hex.EncodeToString(sum[:4])
	}
	if reservedStem(stem) {
		// The underscore goes before the first dot, where Windows looks.
		base, rest, dot := strings.Cut(stem, ".")
		stem = base + "_"
		if dot {
			stem += "." + rest
		}
	}
	return stem
}

// reservedStem says whether Windows reserves the file name: the part before
// the first dot is a device name.
func reservedStem(stem string) bool {
	base, _, _ := strings.Cut(stem, ".")
	switch base = strings.ToUpper(base); base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '0' && base[3] <= '9'
}

// moveNew moves the file to target, which must not exist. It fails when
// something else is there already, rather than replacing it.
func moveNew(from, to string) error {
	err := os.Link(from, to)
	switch {
	case err == nil:
		return os.Remove(from)
	case errors.Is(err, fs.ErrExist):
		return fmt.Errorf("%s exists already and was not replaced", to)
	}
	// No hard links here: claim the name, then move over it.
	f, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%s exists already and was not replaced", to)
		}
		return err
	}
	_ = f.Close()
	if err := os.Rename(from, to); err != nil {
		_ = os.Remove(to)
		return err
	}
	return nil
}

// differing says "the 1 object that differs is" or "the 3 objects that
// differ are".
func differing(n int) string {
	if n == 1 {
		return "1 object that differs is"
	}
	return fmt.Sprintf("%d objects that differ are", n)
}

// writeFileAtomic writes the file under a temporary name and renames it.
func writeFileAtomic(name string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".export-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Chmod(0o644)
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), name)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

// importItem is one file to import and the collection it becomes.
type importItem struct {
	kind store.Kind
	// file is the path inside the directory, with slashes.
	file string
	// name is the collection name after slugs and collisions.
	name string
	info collectionInfo
	// fail is why the item cannot be imported.
	fail string
}

// importPlan is what the folder holds.
type importPlan struct {
	items []importItem
	// notRead lists files left alone, with the reason.
	notRead [][2]string
	// notes are renames, for the report.
	notes []string
}

// maxSlug keeps a slug well inside the name limit of the store.
const maxSlug = 200

// slugName makes a valid collection name from s: lower case letters,
// digits, dots and underscores, joined by single dashes.
func slugName(s, fallback string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	slug := b.String()
	if len(slug) > maxSlug {
		slug = slug[:maxSlug]
		for !utf8.ValidString(slug) {
			slug = slug[:len(slug)-1]
		}
	}
	if slug = strings.Trim(slug, "-."); slug == "" {
		return fallback
	}
	return slug
}

func kindWords(kind store.Kind) (sub, ext, fallback string) {
	if kind == store.KindAddressBook {
		return "addressbooks", ".vcf", "addressbook"
	}
	return "calendars", ".ics", "calendar"
}

// dirExists says whether p is a folder. A symbolic link is not one: it is
// not followed.
func dirExists(p string) bool {
	info, err := os.Lstat(p)
	return err == nil && info.IsDir()
}

func isLink(p string) bool {
	info, err := os.Lstat(p)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

// planImport reads the folder: the layout of an export, or a flat folder.
func planImport(dir string, allowIncomplete bool) (*importPlan, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}
	plan := &importPlan{}
	layout := false
	for _, sub := range []string{"calendars", "addressbooks"} {
		p := filepath.Join(dir, sub)
		layout = layout || dirExists(p) || isLink(p)
		if isLink(p) {
			plan.notRead = append(plan.notRead, [2]string{sub, "a symbolic link; it is not followed"})
		}
	}

	var found []importItem
	scan := func(sub string, kind store.Kind, ext string) error {
		entries, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			return err
		}
		for _, e := range entries {
			rel := path.Join(sub, e.Name())
			if sub == "." {
				rel = e.Name()
			}
			if strings.HasPrefix(e.Name(), ".") || !e.Type().IsRegular() {
				continue
			}
			isExt := strings.EqualFold(filepath.Ext(e.Name()), ext)
			switch {
			case layout && sub == ".":
				if isExt {
					plan.notRead = append(plan.notRead, [2]string{rel, "a loose file next to the calendars and addressbooks folders"})
				}
			case !isExt:
				if sub != "." {
					plan.notRead = append(plan.notRead, [2]string{rel, "not a " + ext + " file"})
				}
			default:
				found = append(found, importItem{kind: kind, file: rel})
			}
		}
		return nil
	}
	if layout {
		for _, k := range []store.Kind{store.KindCalendar, store.KindAddressBook} {
			sub, ext, _ := kindWords(k)
			if dirExists(filepath.Join(dir, sub)) {
				if err := scan(sub, k, ext); err != nil {
					return nil, err
				}
			}
		}
		// Loose files next to the folders.
		for _, ext := range []string{".ics", ".vcf"} {
			if err := scan(".", store.KindCalendar, ext); err != nil {
				return nil, err
			}
		}
	} else {
		if err := scan(".", store.KindCalendar, ".ics"); err != nil {
			return nil, err
		}
		if err := scan(".", store.KindAddressBook, ".vcf"); err != nil {
			return nil, err
		}
	}

	byFile := map[string]collectionInfo{}
	var listed []importItem
	if layout {
		var m manifest
		data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			return nil, err
		default:
			if err := json.Unmarshal(data, &m); err != nil {
				return nil, fmt.Errorf("manifest.json: %w", err)
			}
			if m.Incomplete && !allowIncomplete {
				return nil, errors.New("manifest.json says the export did not finish, so the folder is incomplete: export again, or give --allow-incomplete to import what it holds")
			}
			if m.Version != manifestVersion {
				return nil, fmt.Errorf("manifest.json has version %d; this command reads version %d", m.Version, manifestVersion)
			}
		}
		for _, list := range []struct {
			kind    store.Kind
			entries []collectionInfo
		}{{store.KindCalendar, m.Calendars}, {store.KindAddressBook, m.AddressBooks}} {
			sub, ext, _ := kindWords(list.kind)
			for _, e := range list.entries {
				clean := path.Clean(e.File)
				if !strings.HasPrefix(clean, sub+"/") || !filepath.IsLocal(filepath.FromSlash(clean)) || !strings.EqualFold(path.Ext(clean), ext) {
					listed = append(listed, importItem{kind: list.kind, file: e.File, info: e,
						fail: "the manifest names a file outside " + sub + "/ or of the wrong type"})
					continue
				}
				byFile[clean] = e
				if !slices.ContainsFunc(found, func(f importItem) bool { return f.file == clean }) {
					listed = append(listed, importItem{kind: list.kind, file: clean, info: e,
						fail: "the file listed in the manifest is missing, hidden, a link or not a regular file"})
				}
			}
		}
	}
	if len(found) == 0 && len(listed) == 0 {
		return nil, fmt.Errorf("no .ics or .vcf files in %s", dir)
	}

	// Names are given out in the order of the files, so a rerun gives the
	// same ones.
	slices.SortFunc(found, func(a, b importItem) int { return cmp.Compare(a.file, b.file) })
	used := map[store.Kind]map[string]bool{store.KindCalendar: {}, store.KindAddressBook: {}}
	for _, it := range found {
		_, _, fallback := kindWords(it.kind)
		it.info = byFile[it.file]
		base := it.info.Name
		if base == "" {
			base = strings.TrimSuffix(path.Base(it.file), path.Ext(it.file))
		}
		name := base
		if store.ValidateName(name) != nil {
			name = slugName(base, fallback)
			plan.notes = append(plan.notes, fmt.Sprintf("%s: the name %q is not valid here; used %q", it.file, base, name))
			if it.info.DisplayName == "" {
				it.info.DisplayName = base
			}
		}
		if used[it.kind][name] {
			taken := name
			for n := 2; used[it.kind][name]; n++ {
				name = taken + "-" + strconv.Itoa(n)
			}
			plan.notes = append(plan.notes, fmt.Sprintf("%s: the name %q is used by another file; used %q", it.file, taken, name))
			if it.info.DisplayName == "" {
				it.info.DisplayName = base
			}
		}
		used[it.kind][name] = true
		it.name = name
		plan.items = append(plan.items, it)
	}
	plan.items = append(plan.items, listed...)
	slices.SortStableFunc(plan.items, func(a, b importItem) int { return cmp.Compare(a.file, b.file) })
	slices.SortFunc(plan.notRead, func(a, b [2]string) int { return cmp.Compare(a[0], b[0]) })
	return plan, nil
}

// ocisID maps the user with the CSV file, or returns "" when it names no
// mapping, which leaves the service to find or look the user up.
func (o *bulkOptions) ocisID(ctx context.Context) (string, error) {
	if o.usersCSV == "" {
		return "", nil
	}
	m := idmap.New()
	f, err := os.Open(o.usersCSV)
	if err != nil {
		return "", err
	}
	err = m.LoadUsersCSV(f)
	_ = f.Close()
	if err != nil {
		return "", fmt.Errorf("%s: %w", o.usersCSV, err)
	}
	res, err := m.Map(ctx, []string{o.user}, nil)
	if err != nil {
		return "", err
	}
	return res.Users[o.user], nil
}

// importAnswer is the service's answer to one import.
type importAnswer struct {
	Owner      string               `json:"owner"`
	Principal  string               `json:"principal"`
	Collection string               `json:"collection"`
	Objects    migrate.ObjectCounts `json:"objects"`
	Problems   []string             `json:"problems"`
}

func (o *bulkOptions) runImport(ctx context.Context, c *adminClient, stdout io.Writer) error {
	plan, err := planImport(o.dir, o.allowIncomplete)
	if err != nil {
		return err
	}
	ocisID, err := o.ocisID(ctx)
	if err != nil {
		return err
	}
	token := os.Getenv("GROUPWARE_MIGRATE_OCIS_TOKEN")

	rep := &migrate.Report{DryRun: o.dryRun}
	u := rep.User(o.user)
	u.OCISID = ocisID
	u.Status = ""
	for _, nr := range plan.notRead {
		rep.NotMigrated = append(rep.NotMigrated, migrate.NotMigrated{What: "file not read", Name: nr[0], Detail: nr[1]})
	}
	rep.Warnings = append(rep.Warnings, plan.notes...)

	for _, it := range plan.items {
		label := "calendar"
		if it.kind == store.KindAddressBook {
			label = "address book"
		}
		cr := migrate.CollectionReport{Name: it.name, DisplayName: it.info.DisplayName}
		if it.name == "" {
			cr.Name = it.file
		}
		if it.fail != "" {
			cr.Status, cr.Reason = migrate.StatusFailed, it.fail
		} else {
			ans, err := o.importOne(ctx, c, it, ocisID, token)
			var status *statusError
			switch {
			case errors.As(err, &status) && !stopsImport(status):
				cr.Status, cr.Reason = migrate.StatusFailed, status.message
			case err != nil:
				return fmt.Errorf("importing %s %s: %w", label, termsafe.Clean(it.name), err)
			default:
				cr.Status, cr.Objects = ans.Collection, ans.Objects
				if ans.Collection == migrate.StatusFailed && len(ans.Problems) > 0 {
					cr.Reason, ans.Problems = ans.Problems[0], ans.Problems[1:]
				}
				cr.Problems = ans.Problems
				if u.Status == "" && ans.Principal != "" {
					u.Status, u.Owner = ans.Principal, ans.Owner
				}
			}
		}
		if it.kind == store.KindAddressBook {
			u.AddressBooks = append(u.AddressBooks, cr)
		} else {
			u.Calendars = append(u.Calendars, cr)
		}
	}
	if u.Status == "" {
		u.Status, u.Reason = migrate.StatusFailed, "nothing could be imported"
	}
	rep.Finish()

	if err := rep.WriteText(stdout); err != nil {
		return err
	}
	different := 0
	for _, cs := range [][]migrate.CollectionReport{u.Calendars, u.AddressBooks} {
		for _, c := range cs {
			different += c.Objects.Different
		}
	}
	if different > 0 {
		_, _ = fmt.Fprintf(stdout, "\nNote: if these files came from this same user, the %s most likely %s the service stores re-encoded. The stored copies were left unchanged.\n",
			differing(different), map[bool]string{true: "an event", false: "events"}[different == 1])
	}
	if o.reportJSON != "" {
		if err := writeReportJSON(o.reportJSON, rep); err != nil {
			return err
		}
	}
	if rep.Totals.Problems > 0 {
		return errBulkProblems
	}
	return nil
}

// stopsImport says whether an answer means the other collections would meet
// the same. The service marks such a refusal as the user's: the user cannot
// be found or mapped, is disabled, has another oCIS id in the service than
// the one given, or the name is another user's, or oCIS is not answering.
func stopsImport(e *statusError) bool {
	return e.userScope
}

func writeReportJSON(name string, rep *migrate.Report) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := rep.WriteJSON(f); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// importOne sends one file to the service.
func (o *bulkOptions) importOne(ctx context.Context, c *adminClient, it importItem, ocisID, token string) (importAnswer, error) {
	var ans importAnswer
	f, err := os.Open(filepath.Join(o.dir, filepath.FromSlash(it.file)))
	if err != nil {
		return ans, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return ans, err
	}
	q := url.Values{"user": {o.user}, "kind": {string(it.kind)}, "name": {it.name}}
	if o.dryRun {
		q.Set("dry_run", "1")
	}
	for k, v := range map[string]string{"display_name": it.info.DisplayName, "description": it.info.Description,
		"color": it.info.Color, "ocis_id": ocisID} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if it.info.Order != 0 {
		q.Set("order", strconv.Itoa(it.info.Order))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://admin/v1/bulk/import?"+q.Encode(), f)
	if err != nil {
		return ans, err
	}
	req.ContentLength = info.Size()
	if info.Size() == 0 {
		req.Body = http.NoBody
	}
	if token != "" {
		req.Header.Set("X-OCIS-Token", token)
	}
	resp, err := c.stream(ctx, req)
	if err != nil {
		return ans, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return ans, fmt.Errorf("reading the service's answer: %w", err)
	}
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&ans); err != nil {
		return ans, fmt.Errorf("reading the service's answer: %w", err)
	}
	return ans, nil
}

// bulkIdleTimeout is how long a download may deliver nothing before it is
// given up. There is no limit on the whole download.
var bulkIdleTimeout = 2 * time.Minute
