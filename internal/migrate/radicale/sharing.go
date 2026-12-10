package radicale

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

// row is one share of Radicale's sharing database. The database has more
// columns (hidden flags, timestamps, property overlays, actions); these are
// the ones a migration needs.
type row struct {
	ShareType      string // "map" or "token"
	PathOrToken    string
	PathMapped     string
	Conversion     string
	Owner          string
	User           string
	Permissions    string
	EnabledByOwner bool
	EnabledByUser  bool
}

// dbFields are the columns of the csv database, DB_FIELDS_V1 in
// radicale/sharing/__init__.py.
var dbFields = []string{"ShareType", "PathOrToken", "PathMapped", "Conversion", "Owner", "User", "Permissions", "EnabledByOwner", "EnabledByUser", "HiddenByOwner", "HiddenByUser", "TimestampCreated", "TimestampUpdated", "Properties", "Actions"}

// resolveSharing settles which database to read and where.
func (r *Reader) resolveSharing() (SharingKind, string, error) {
	db := filepath.Join(r.root, "collection-db")
	csvPath, filesPath := filepath.Join(db, "sharing.csv"), filepath.Join(db, "files")
	pick := func(kind SharingKind, def string) (SharingKind, string, error) {
		path := r.sharingPath
		if path == "" {
			path = def
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", "", fmt.Errorf("radicale: sharing type %s: cannot read %s: %w (use --sharing-path if the [sharing] database_path option moved it)", kind, path, err)
		}
		if info.IsDir() != (kind == SharingFiles) {
			return "", "", fmt.Errorf("radicale: sharing type %s: %s is not the %s", kind, path, map[bool]string{true: "folder of shares", false: "csv file"}[kind == SharingFiles])
		}
		return kind, path, nil
	}
	switch r.sharingKind {
	case SharingNone:
		return SharingNone, "", nil
	case SharingCSV:
		return pick(SharingCSV, csvPath)
	case SharingFiles:
		return pick(SharingFiles, filesPath)
	case SharingAuto, "":
		if r.sharingPath != "" {
			return "", "", errors.New("radicale: a sharing path needs a sharing type, csv or files")
		}
		csvInfo, csvErr := os.Stat(csvPath)
		filesInfo, filesErr := os.Stat(filesPath)
		hasCSV, hasFiles := csvErr == nil && csvInfo.Mode().IsRegular(), filesErr == nil && filesInfo.IsDir()
		switch {
		case hasCSV && hasFiles:
			return "", "", fmt.Errorf("radicale: %s holds both sharing.csv and files; name the one Radicale uses with --sharing-type", db)
		case hasCSV:
			return SharingCSV, csvPath, nil
		case hasFiles:
			return SharingFiles, filesPath, nil
		}
		return SharingNone, "", nil
	}
	return "", "", fmt.Errorf("radicale: unknown sharing type %q (use csv, files or none)", r.sharingKind)
}

// loadShares reads the sharing database and turns its rows into shares.
func (r *Reader) loadShares() error {
	kind, path, err := r.resolveSharing()
	if err != nil {
		return err
	}
	var rows []row
	switch kind {
	case SharingCSV:
		rows, err = readCSV(path)
	case SharingFiles:
		rows, err = readFiles(path)
	}
	if err != nil {
		return err
	}
	for _, rw := range rows {
		r.addShare(rw)
	}
	return nil
}

// addShare maps a row to shares, or records why it cannot.
func (r *Reader) addShare(rw row) {
	ref := strings.Trim(rw.PathMapped, "/")
	owner, name, _ := strings.Cut(ref, "/")
	var kind source.ResourceKind
	switch {
	case r.calendars[ref] != nil:
		kind = source.ResourceCalendar
	case r.addressBooks[ref] != nil:
		kind = source.ResourceAddressBook
	default:
		if owner == r.groups {
			// A group's folder name is its base64 name.
			folder, rest, _ := strings.Cut(name, "/")
			owner, name = groupName(folder), rest
		}
		r.skip(skipUnknown, owner, name, "the shared collection is not a calendar or address book of a user folder (a group collection, a nested one or a missing one)")
		return
	}
	if rw.Conversion != "" && rw.Conversion != "none" {
		r.skip(skipConversion, owner, name, fmt.Sprintf("the share converts the collection (%s); the converted view is not stored", rw.Conversion))
		return
	}
	// Permissions filter what the owner may do: r reads, i is the GET-only
	// part of r, w writes and f (Radicale 3.8.2 and later) shows free/busy
	// time without the events. Without r or i the recipient cannot read the
	// data, so the share grants nothing ocis-groupware has.
	if !strings.ContainsAny(rw.Permissions, "ri") {
		to := "the public link"
		if rw.ShareType != "token" {
			to = "the share to " + rw.User
		}
		if strings.Contains(rw.Permissions, "f") {
			r.skip(skipFreeBusy, owner, name, to+" shows free/busy time only; the service has no free/busy-only grant, so share the calendar again if needed")
		} else {
			r.skip(skipNoRead, owner, name, fmt.Sprintf("%s has no read permission (permissions %q)", to, rw.Permissions))
		}
		return
	}
	access := source.ReadOnly
	if strings.Contains(rw.Permissions, "w") {
		access = source.ReadWrite
	}
	share := source.Share{Kind: kind, ResourceID: ref, Access: access}

	if rw.ShareType == "token" {
		// Whoever has the link may use it; only the owner's switch counts.
		if !rw.EnabledByOwner {
			r.skip(skipDisabled, owner, name, "the public link is disabled")
			return
		}
		share.Public = true
		share.Target = source.Principal{Kind: source.PrincipalUser, Name: owner}
		r.shares = append(r.shares, share)
		return
	}
	if !rw.EnabledByOwner || !rw.EnabledByUser {
		who := "the owner has not enabled it"
		if rw.EnabledByOwner {
			who = "the recipient has not accepted it"
		}
		r.skip(skipDisabled, owner, name, fmt.Sprintf("the share to %s is disabled: %s", rw.User, who))
		return
	}
	switch {
	case strings.HasPrefix(rw.User, "@"):
		r.skip(skipDomain, owner, name, fmt.Sprintf("the share goes to every user of %s", rw.User))
	case strings.HasPrefix(rw.User, ":"):
		// ":group1,group2" shares to the members of each group.
		for _, g := range strings.Split(strings.TrimPrefix(rw.User, ":"), ",") {
			if g = strings.TrimSpace(g); g != "" {
				s := share
				s.Target = source.Principal{Kind: source.PrincipalGroup, Name: g}
				r.shares = append(r.shares, s)
			}
		}
	case rw.User == owner:
		r.skip(skipSelf, owner, name, "the share goes to the owner")
	default:
		share.Target = source.Principal{Kind: source.PrincipalUser, Name: rw.User}
		r.shares = append(r.shares, share)
	}
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "yes", "true", "on":
		return true, nil
	case "0", "no", "false", "off":
		return false, nil
	}
	return false, fmt.Errorf("%q is not a boolean", s)
}

// readCSV reads the csv database (radicale/sharing/csv.py): ';' separated,
// the header line first, Python's repr for the dict columns and True or False
// for booleans.
func readCSV(path string) ([]row, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("radicale: %w", err)
	}
	defer func() { _ = f.Close() }()
	cr := csv.NewReader(f)
	cr.Comma = ';'
	cr.FieldsPerRecord = len(dbFields)
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("radicale: sharing database %s: %w", path, noHeader(err))
	}
	if !slices.Equal(header, dbFields) {
		return nil, fmt.Errorf("radicale: sharing database %s has the columns %v, expected %v", path, header, dbFields)
	}
	var rows []row
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, fmt.Errorf("radicale: sharing database %s: %w", path, err)
		}
		m := map[string]string{}
		for i, name := range dbFields {
			m[name] = rec[i]
		}
		rw := row{ShareType: m["ShareType"], PathOrToken: m["PathOrToken"], PathMapped: m["PathMapped"], Conversion: m["Conversion"], Owner: m["Owner"], User: m["User"], Permissions: m["Permissions"]}
		if rw.EnabledByOwner, err = parseBool(m["EnabledByOwner"]); err == nil {
			rw.EnabledByUser, err = parseBool(m["EnabledByUser"])
		}
		if err != nil {
			// Not the PathOrToken: for a token share it is the public link's secret.
			line, _ := cr.FieldPos(0)
			return nil, fmt.Errorf("radicale: sharing database %s, line %d (%s share): %w", path, line, rw.ShareType, err)
		}
		rows = append(rows, rw)
	}
}

func noHeader(err error) error {
	if errors.Is(err, io.EOF) {
		return errors.New("the file is empty, it has no header line")
	}
	return err
}

// readFiles reads the files database (radicale/sharing/files.py): the folders
// map/ and token/ hold one pickled (version, row) per share, named as the
// percent-encoded PathOrToken. A folder that does not exist holds no shares.
func readFiles(path string) ([]row, error) {
	var rows []row
	for _, typ := range []string{"map", "token"} {
		entries, err := os.ReadDir(filepath.Join(path, typ))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("radicale: %w", err)
		}
		// An error names the folder and the share type, never the file: a
		// token share's file is named after the public link's secret.
		folder := filepath.Join(path, typ)
		for _, e := range entries {
			if !e.Type().IsRegular() {
				continue
			}
			rw, err := readShareFile(filepath.Join(folder, e.Name()))
			if err != nil {
				return nil, fmt.Errorf("radicale: sharing database %s, a file of a %s share: %w", folder, typ, err)
			}
			if want, err := url.PathUnescape(e.Name()); err == nil && want != rw.PathOrToken {
				return nil, fmt.Errorf("radicale: sharing database %s, a file of a %s share: the file name does not match its PathOrToken", folder, typ)
			}
			rows = append(rows, rw)
		}
	}
	return rows, nil
}

func readShareFile(file string) (row, error) {
	data, err := os.ReadFile(file)
	if pe := (*fs.PathError)(nil); errors.As(err, &pe) {
		// Without the path, which the caller leaves out on purpose.
		return row{}, fmt.Errorf("%s: %w", pe.Op, pe.Err)
	}
	if err != nil {
		return row{}, err
	}
	v, err := unpickle(data)
	if err != nil {
		return row{}, err
	}
	tuple, ok := v.([]any)
	if !ok || len(tuple) != 2 {
		return row{}, errors.New("expected a (version, share) pair")
	}
	// Radicale itself skips a row of another version (files.py, database_list_sharing).
	// This reader fails on purpose: a share it cannot read must not vanish from
	// a migration without anyone noticing.
	if version, _ := tuple[0].(string); version != "1" {
		return row{}, fmt.Errorf("unsupported database version %v (this reader knows version 1)", tuple[0])
	}
	m, ok := tuple[1].(map[string]any)
	if !ok {
		return row{}, errors.New("the share is not a dict")
	}
	str := func(k string) string { s, _ := m[k].(string); return s }
	flag := func(k string) (bool, error) {
		b, ok := m[k].(bool)
		if !ok {
			return false, fmt.Errorf("%s is missing or not a boolean", k)
		}
		return b, nil
	}
	rw := row{ShareType: str("ShareType"), PathOrToken: str("PathOrToken"), PathMapped: str("PathMapped"), Conversion: str("Conversion"), Owner: str("Owner"), User: str("User"), Permissions: str("Permissions")}
	if rw.PathMapped == "" || rw.PathOrToken == "" || (rw.ShareType != "map" && rw.ShareType != "token") {
		return row{}, errors.New("the share lacks ShareType, PathOrToken or PathMapped")
	}
	if rw.EnabledByOwner, err = flag("EnabledByOwner"); err == nil {
		rw.EnabledByUser, err = flag("EnabledByUser")
	}
	return rw, err
}
