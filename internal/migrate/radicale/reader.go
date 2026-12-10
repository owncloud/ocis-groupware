// Package radicale reads the calendars, address books and shares of a
// Radicale installation from its storage folder. The folder is only read,
// never written, so Radicale may keep running while it is read, though the
// result is cleanest when it does not.
//
// The formats were checked against Radicale 3.9.4.dev (git commit 644aa3db),
// radicale/storage/multifilesystem/ and radicale/sharing/:
//
//   - <folder>/collection-root/<user>/<collection>/ holds one collection. The
//     file .Radicale.props is a JSON object of strings; "tag" is VCALENDAR,
//     VADDRESSBOOK or VSUBSCRIBED (a calendar subscription whose URL is in
//     "CS:source"). Every other regular file whose name does not start with
//     "." and does not end with "~" is one item, named as its URL. Names
//     starting with ".Radicale" are the cache, locks and temporary files.
//   - Collections owned by a group sit in collection-root/<groups folder>/
//     <base64 group name>/<collection>/; the folder is "GROUPS" unless the
//     [group] group_collections_folder option says otherwise.
//   - The sharing database is <folder>/collection-db/sharing.csv (type csv) or
//     <folder>/collection-db/files/ (type files) unless [sharing]
//     database_path says otherwise. See sharing.go.
package radicale

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/owncloud/ocis-groupware/internal/migrate"
	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

// Skip categories, as the report shows them.
const (
	skipGroup      = "group collection"
	skipNested     = "nested collection"
	skipNoTag      = "folder that is not a calendar or address book"
	skipProps      = "collection with unreadable properties"
	skipLink       = "link that leaves the storage folder"
	skipRights     = "rights rules"
	skipDisabled   = "disabled share"
	skipDomain     = "share to a whole domain"
	skipUnknown    = "share of a collection that is not migrated"
	skipConversion = "share of a converted collection"
	skipSelf       = "share to its owner"
	skipFreeBusy   = "free/busy-only share"
	skipNoRead     = "share without read permission"
)

// SharingKind says which sharing database to read.
type SharingKind string

const (
	// SharingAuto uses the database that exists under collection-db, and
	// none if there is none.
	SharingAuto SharingKind = "auto"
	// SharingCSV reads sharing.csv ([sharing] type = csv).
	SharingCSV SharingKind = "csv"
	// SharingFiles reads the folder of pickled shares ([sharing] type = files).
	SharingFiles SharingKind = "files"
	// SharingNone reads no shares.
	SharingNone SharingKind = "none"
)

// Option configures Open.
type Option func(*Reader)

// WithSharing selects the sharing database. An empty path means the default
// place under the storage folder. The path is the csv file or the files folder,
// as in Radicale's database_path option. Naming a type whose database does not
// exist is an error.
func WithSharing(kind SharingKind, path string) Option {
	return func(r *Reader) { r.sharingKind, r.sharingPath = kind, path }
}

// WithGroupsFolder sets the folder of group-owned collections under
// collection-root, for installations that changed group_collections_folder.
func WithGroupsFolder(name string) Option { return func(r *Reader) { r.groups = name } }

// collection is a calendar or address book folder and the items in it.
type collection struct {
	dir   string
	items []string
}

// Reader holds what a storage folder contains. It reads the folder once, in
// Open; only the items are read later, one at a time. It implements
// migrate.Source.
type Reader struct {
	root     string // the storage folder
	realRoot string // root with symlinks resolved
	groups   string

	sharingKind SharingKind
	sharingPath string

	users   []source.User
	cals    []source.Calendar
	books   []source.AddressBook
	subs    []source.Subscription
	shares  []source.Share
	skipped []source.Skipped

	calendars    map[string]*collection
	addressBooks map[string]*collection
}

var _ migrate.Source = (*Reader)(nil)

// Open reads the layout of a Radicale storage folder (the [storage]
// filesystem_folder option) and its sharing database.
func Open(storageDir string, opts ...Option) (*Reader, error) {
	r := &Reader{
		root: filepath.Clean(storageDir), groups: "GROUPS", sharingKind: SharingAuto,
		calendars: map[string]*collection{}, addressBooks: map[string]*collection{},
	}
	for _, o := range opts {
		o(r)
	}
	realRoot, err := filepath.EvalSymlinks(r.root)
	if err != nil {
		return nil, fmt.Errorf("radicale: %w", err)
	}
	r.realRoot = realRoot
	if info, err := os.Stat(filepath.Join(r.root, "collection-root")); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("radicale: %s has no collection-root folder; point --storage at the filesystem_folder of the [storage] section", r.root)
	}
	if err := r.scan(); err != nil {
		return nil, err
	}
	if err := r.loadShares(); err != nil {
		return nil, err
	}
	// Nothing in the storage folder records the [rights] rules, so say so every time.
	r.skip(skipRights, "", "", "access that [rights] rules gave other users is not stored with the data and was not read; recreate those shares in ocis-groupware")
	return r, nil
}

func (r *Reader) skip(what, owner, name, detail string) {
	r.skipped = append(r.skipped, source.Skipped{What: what, Owner: owner, Name: name, Detail: detail})
}

// Name says what the Reader reads.
func (r *Reader) Name() string { return "Radicale" }

func (r *Reader) Users(context.Context) ([]source.User, error) {
	return slices.Clone(r.users), nil
}

func (r *Reader) Calendars(context.Context) ([]source.Calendar, error) {
	return slices.Clone(r.cals), nil
}

func (r *Reader) AddressBooks(context.Context) ([]source.AddressBook, error) {
	return slices.Clone(r.books), nil
}

func (r *Reader) Subscriptions(context.Context) ([]source.Subscription, error) {
	return slices.Clone(r.subs), nil
}

func (r *Reader) Shares(context.Context) ([]source.Share, error) {
	return slices.Clone(r.shares), nil
}

// AppTokens returns nil: Radicale has no app passwords.
func (r *Reader) AppTokens(context.Context) ([]source.AppToken, error) { return nil, nil }

func (r *Reader) Skipped(context.Context) ([]source.Skipped, error) {
	return slices.Clone(r.skipped), nil
}

// CalendarObjects calls fn with each item of a calendar, reading one file at a
// time. Data is the file as stored.
func (r *Reader) CalendarObjects(ctx context.Context, calendarID string, fn func(source.Object) error) error {
	c, ok := r.calendars[calendarID]
	if !ok {
		return fmt.Errorf("radicale: no calendar %q", calendarID)
	}
	return r.each(ctx, c, func(name string, data []byte) error {
		return fn(source.Object{URI: name, Data: data, Size: int64(len(data))})
	})
}

// Cards calls fn with each card of an address book.
func (r *Reader) Cards(ctx context.Context, addressBookID string, fn func(source.Card) error) error {
	c, ok := r.addressBooks[addressBookID]
	if !ok {
		return fmt.Errorf("radicale: no address book %q", addressBookID)
	}
	return r.each(ctx, c, func(name string, data []byte) error {
		return fn(source.Card{URI: name, Data: data, Size: int64(len(data))})
	})
}

func (r *Reader) each(ctx context.Context, c *collection, fn func(name string, data []byte) error) error {
	for _, name := range c.items {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := r.readItem(filepath.Join(c.dir, name))
		if err != nil {
			return err
		}
		if err := fn(name, data); err != nil {
			return err
		}
	}
	return nil
}

// readItem reads one item. The folder may have changed since Open, so it
// checks again that the path is a regular file inside the storage folder: a
// link swapped in later is refused.
func (r *Reader) readItem(path string) ([]byte, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, fmt.Errorf("radicale: %w", err)
	}
	if info, err := os.Lstat(real); err != nil || !within(r.realRoot, real) || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("radicale: %s changed since it was listed and is no longer a regular file inside the storage folder", path)
	}
	data, err := os.ReadFile(real)
	if err != nil {
		return nil, fmt.Errorf("radicale: %w", err)
	}
	return data, nil
}

// child is an entry of a folder that Radicale itself would look at.
type child struct {
	name, path string
	dir        bool
	// outside is set for a link whose target is outside the storage folder or
	// cannot be resolved; why says which.
	outside bool
	why     string
}

// children lists a folder, leaving out what Radicale ignores (names starting
// with "." or ending with "~") and anything that is neither a folder nor a
// regular file. A link is followed only if it stays inside the storage folder.
func (r *Reader) children(dir string) ([]child, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("radicale: %w", err)
	}
	var out []child
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") {
			continue
		}
		c := child{name: name, path: filepath.Join(dir, name)}
		mode := e.Type()
		if mode&fs.ModeSymlink != 0 {
			// Stat follows the whole chain, so it fails for a dangling link.
			info, err := os.Stat(c.path)
			if err != nil {
				c.outside, c.why = true, "the link target cannot be resolved"
			} else if real, _ := filepath.EvalSymlinks(c.path); !within(r.realRoot, real) {
				// An empty real, when resolving fails, is outside too.
				c.outside, c.why = true, "the link points outside the storage folder, so it was not followed"
			} else {
				mode = info.Mode()
			}
			if c.outside {
				out = append(out, c)
				continue
			}
		}
		switch {
		case mode.IsDir():
			c.dir = true
		case mode.IsRegular():
		default:
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return p != "" && err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (r *Reader) scan() error {
	top, err := r.children(filepath.Join(r.root, "collection-root"))
	if err != nil {
		return err
	}
	for _, c := range top {
		switch {
		case c.outside:
			// A link in place of a user folder: list it under that user.
			r.skip(skipLink, c.name, "", c.why)
		case !c.dir:
		case c.name == r.groups:
			if err := r.scanGroups(c.path); err != nil {
				return err
			}
		default:
			if err := r.scanUser(c); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Reader) scanUser(u child) error {
	r.users = append(r.users, source.User{ID: u.name, DisplayName: u.name, Enabled: true})
	kids, err := r.children(u.path)
	if err != nil {
		return err
	}
	for _, c := range kids {
		switch {
		case c.outside:
			r.skip(skipLink, u.name, c.name, c.why)
		case c.dir:
			if err := r.scanCollection(u.name, c); err != nil {
				return err
			}
		}
	}
	return nil
}

// groupCollectionFolder is a group's folder name decoded: Radicale writes the
// group name in base64.
func groupName(folder string) string {
	if raw, err := base64.StdEncoding.DecodeString(folder); err == nil {
		return string(raw)
	}
	return folder
}

func (r *Reader) scanGroups(dir string) error {
	groups, err := r.children(dir)
	if err != nil {
		return err
	}
	for _, g := range groups {
		if g.outside {
			r.skip(skipLink, "", g.name, g.why)
			continue
		}
		if !g.dir {
			continue
		}
		name := groupName(g.name)
		kids, err := r.children(g.path)
		if err != nil {
			return err
		}
		for _, c := range kids {
			if c.outside {
				r.skip(skipLink, name, c.name, c.why)
				continue
			}
			if !c.dir {
				continue
			}
			props, err := r.readProps(c.path)
			if err != nil {
				r.skip(skipProps, name, c.name, err.Error())
				continue
			}
			if props["tag"] != "" {
				r.skip(skipGroup, name, c.name, "collections owned by a group are not copied; share them with the group again in ocis-groupware")
			}
		}
	}
	return nil
}

// readProps reads .Radicale.props. A missing file is an empty set. A link is
// followed only if its target is inside the storage folder.
func (r *Reader) readProps(dir string) (map[string]string, error) {
	path := filepath.Join(dir, ".Radicale.props")
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		real, err := filepath.EvalSymlinks(path)
		if err != nil {
			return nil, errors.New(".Radicale.props is a link whose target cannot be resolved")
		}
		if !within(r.realRoot, real) {
			return nil, errors.New(".Radicale.props is a link that points outside the storage folder, so it was not followed")
		}
		path = real
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("not a JSON object: %w", err)
	}
	props := make(map[string]string, len(raw))
	for k, v := range raw {
		switch s := v.(type) {
		case string:
			props[k] = s
		case nil: // Radicale drops null values
		default:
			return nil, fmt.Errorf("the value of %q is not a string", k)
		}
	}
	switch props["tag"] {
	case "", "VCALENDAR", "VADDRESSBOOK", "VSUBSCRIBED":
	default:
		return nil, fmt.Errorf("unsupported collection tag %q", props["tag"])
	}
	return props, nil
}

func (r *Reader) scanCollection(user string, c child) error {
	props, err := r.readProps(c.path)
	if err != nil {
		r.skip(skipProps, user, c.name, err.Error())
		return nil
	}
	owner := source.Principal{Kind: source.PrincipalUser, Name: user}
	id := user + "/" + c.name
	switch props["tag"] {
	case "VCALENDAR":
		var components []string
		for _, comp := range strings.Split(props["C:supported-calendar-component-set"], ",") {
			if comp = strings.TrimSpace(comp); comp != "" {
				components = append(components, comp)
			}
		}
		order, _ := strconv.ParseInt(strings.TrimSpace(props["ICAL:calendar-order"]), 10, 64)
		r.cals = append(r.cals, source.Calendar{
			ID: id, Owner: owner, URI: c.name,
			DisplayName: props["D:displayname"], Description: props["C:calendar-description"],
			Color: props["ICAL:calendar-color"], Order: order, Components: components,
		})
		col, err := r.scanItems(user, c)
		if err != nil {
			return err
		}
		r.calendars[id] = col
	case "VADDRESSBOOK":
		r.books = append(r.books, source.AddressBook{
			ID: id, Owner: owner, URI: c.name,
			DisplayName: props["D:displayname"], Description: props["CR:addressbook-description"],
		})
		col, err := r.scanItems(user, c)
		if err != nil {
			return err
		}
		r.addressBooks[id] = col
	case "VSUBSCRIBED":
		r.subs = append(r.subs, source.Subscription{Owner: owner, URI: c.name, Source: props["CS:source"], DisplayName: props["D:displayname"]})
	default:
		r.skip(skipNoTag, user, c.name, "the folder has no calendar or address book tag in .Radicale.props")
	}
	return nil
}

// scanItems lists the items of a collection and reports what else is in it.
func (r *Reader) scanItems(user string, c child) (*collection, error) {
	kids, err := r.children(c.path)
	if err != nil {
		return nil, err
	}
	col := &collection{dir: c.path}
	for _, k := range kids {
		switch {
		case k.outside:
			r.skip(skipLink, user, c.name+"/"+k.name, k.why)
		case k.dir:
			r.skip(skipNested, user, c.name+"/"+k.name, "Radicale does not serve collections below the first level and neither does ocis-groupware")
		default:
			col.items = append(col.items, k.name)
		}
	}
	return col, nil
}
