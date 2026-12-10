package radicale

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

func user(n string) source.Principal  { return source.Principal{Kind: source.PrincipalUser, Name: n} }
func group(n string) source.Principal { return source.Principal{Kind: source.PrincipalGroup, Name: n} }

// withFilesDB puts the files-type sharing database next to the storage.
func withFilesDB(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	copyTree(t, "testdata/storage", dir)
	if err := os.Remove(filepath.Join(dir, "collection-db/sharing.csv")); err != nil {
		t.Fatal(err)
	}
	copyTree(t, "testdata/storage-files/collection-db", filepath.Join(dir, "collection-db"))
	return dir
}

func wantShares() []source.Share {
	return []source.Share{
		{Kind: source.ResourceCalendar, ResourceID: "alice/cal-work", Target: user("bob"), Access: source.ReadWrite},
		{Kind: source.ResourceCalendar, ResourceID: "alice/cal-work", Target: user("carol"), Access: source.ReadOnly},
		{Kind: source.ResourceAddressBook, ResourceID: "alice/contacts", Target: group("staff"), Access: source.ReadOnly},
		{Kind: source.ResourceAddressBook, ResourceID: "alice/contacts", Target: group("ops"), Access: source.ReadOnly},
		{Kind: source.ResourceCalendar, ResourceID: "alice/cal-work", Target: user("alice"), Access: source.ReadOnly, Public: true},
		{Kind: source.ResourceAddressBook, ResourceID: "alice/contacts", Target: user("alice"), Access: source.ReadWrite, Public: true},
	}
}

func sortShares(s []source.Share) {
	slices.SortFunc(s, func(a, b source.Share) int {
		return strings.Compare(a.ResourceID+a.Target.String()+boolStr(a.Public), b.ResourceID+b.Target.String()+boolStr(b.Public))
	})
}

func boolStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func checkShares(t *testing.T, got []source.Share) {
	t.Helper()
	want := wantShares()
	sortShares(got)
	sortShares(want)
	if len(got) != len(want) {
		t.Fatalf("shares = %+v\nwant     %+v", got, want)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Kind != w.Kind || g.ResourceID != w.ResourceID || g.Target != w.Target || g.Access != w.Access || g.Public != w.Public || len(g.ExcludedMembers) != 0 {
			t.Errorf("share %d = %+v, want %+v", i, g, w)
		}
	}
}

func TestSharingAutoDetectsCSV(t *testing.T) {
	checkShares(t, shares(t, open(t, storage(t))))
}

func TestSharingAutoDetectsFiles(t *testing.T) {
	checkShares(t, shares(t, open(t, withFilesDB(t))))
}

func TestSharingExplicitPaths(t *testing.T) {
	dir := storage(t)
	moved := filepath.Join(t.TempDir(), "shares.csv")
	if err := os.Rename(filepath.Join(dir, "collection-db/sharing.csv"), moved); err != nil {
		t.Fatal(err)
	}
	checkShares(t, shares(t, open(t, dir, WithSharing(SharingCSV, moved))))

	fdir := withFilesDB(t)
	checkShares(t, shares(t, open(t, fdir, WithSharing(SharingFiles, filepath.Join(fdir, "collection-db/files")))))
}

func TestSharingNoneWhenAbsent(t *testing.T) {
	dir := storage(t)
	if err := os.RemoveAll(filepath.Join(dir, "collection-db")); err != nil {
		t.Fatal(err)
	}
	r := open(t, dir)
	if got := shares(t, r); len(got) != 0 {
		t.Errorf("shares = %+v", got)
	}
	// Explicit none ignores a database that exists.
	if got := shares(t, open(t, storage(t), WithSharing(SharingNone, ""))); len(got) != 0 {
		t.Errorf("shares = %+v", got)
	}
	for _, s := range skips(t, open(t, storage(t), WithSharing(SharingNone, ""))) {
		if strings.Contains(s.What, "share") {
			t.Errorf("unexpected skip %+v", s)
		}
	}
}

func TestExplicitSharingTypeWithoutDataFails(t *testing.T) {
	dir := storage(t)
	if err := os.RemoveAll(filepath.Join(dir, "collection-db")); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []SharingKind{SharingCSV, SharingFiles} {
		if _, err := Open(dir, WithSharing(kind, "")); err == nil || !strings.Contains(err.Error(), string(kind)) {
			t.Errorf("%s: err = %v", kind, err)
		}
		if _, err := Open(dir, WithSharing(kind, filepath.Join(dir, "elsewhere"))); err == nil {
			t.Errorf("%s with a missing path opened", kind)
		}
	}
	// A file where the files database should be is no database either.
	write(t, dir, "collection-db/files", "x")
	if _, err := Open(dir, WithSharing(SharingFiles, "")); err == nil {
		t.Error("a plain file was accepted as the files database")
	}
}

func TestUnknownSharingKindFails(t *testing.T) {
	if _, err := Open(storage(t), WithSharing("sqlite", "")); err == nil {
		t.Error("unknown sharing type accepted")
	}
}

func TestSharingAutoWithAPathFails(t *testing.T) {
	if _, err := Open(storage(t), WithSharing(SharingAuto, "somewhere")); err == nil {
		t.Error("a path without a type was accepted")
	}
}

func TestSharingAutoWithBothFails(t *testing.T) {
	dir := storage(t)
	copyTree(t, "testdata/storage-files/collection-db", filepath.Join(dir, "collection-db"))
	if _, err := Open(dir); err == nil || !strings.Contains(err.Error(), "both") {
		t.Errorf("err = %v", err)
	}
	// Naming one resolves it.
	checkShares(t, shares(t, open(t, dir, WithSharing(SharingCSV, ""))))
}

func TestMapSharesToUsersAndGroups(t *testing.T) {
	got := shares(t, open(t, storage(t)))
	var maps []source.Share
	for _, s := range got {
		if !s.Public {
			maps = append(maps, s)
		}
	}
	if len(maps) != 4 {
		t.Fatalf("map shares = %+v", maps)
	}
	by := map[source.Principal]source.Share{}
	for _, s := range maps {
		by[s.Target] = s
	}
	if s := by[user("bob")]; s.Access != source.ReadWrite || s.Kind != source.ResourceCalendar {
		t.Errorf("bob = %+v (rw must be read-write)", s)
	}
	if s := by[user("carol")]; s.Access != source.ReadOnly {
		t.Errorf("carol = %+v", s)
	}
	// ":staff,ops" is a share to two groups; "repu" has no w.
	for _, g := range []string{"staff", "ops"} {
		s, ok := by[group(g)]
		if !ok || s.Access != source.ReadOnly || s.Kind != source.ResourceAddressBook || s.ResourceID != "alice/contacts" {
			t.Errorf("group %s = %+v", g, s)
		}
	}
}

func TestTokenSharesArePublic(t *testing.T) {
	var public []source.Share
	for _, s := range shares(t, open(t, storage(t))) {
		if s.Public {
			public = append(public, s)
		}
	}
	if len(public) != 2 {
		t.Fatalf("public = %+v", public)
	}
	for _, s := range public {
		if s.Target != user("alice") {
			t.Errorf("a public share's target is its owner: %+v", s)
		}
	}
}

func TestDisabledSharesSkipped(t *testing.T) {
	for name, r := range map[string]*Reader{"csv": open(t, storage(t)), "files": open(t, withFilesDB(t))} {
		got := skipsOf(t, r, "disabled share")
		var names []string
		for _, s := range got {
			names = append(names, s.Owner+" "+s.Name)
			if s.Detail == "" || strings.Contains(s.Detail, "CCCC") || strings.Contains(s.Name, "CCCC") {
				t.Errorf("%s: skipped = %+v (never print a token)", name, s)
			}
		}
		slices.Sort(names)
		// owner disabled, user did not accept, public link disabled
		want := []string{"alice cal-work", "alice cal-work", "alice contacts"}
		if !slices.Equal(names, want) {
			t.Errorf("%s: skipped = %v, want %v", name, names, want)
		}
	}
}

func TestSharesNotCopied(t *testing.T) {
	r := open(t, storage(t))
	for _, c := range []struct{ what, owner, name string }{
		{"share to a whole domain", "alice", "cal-work"},
		{"share of a collection that is not migrated", "staff", "team-cal"},
		{"share of a converted collection", "alice", "contacts"},
	} {
		got := skipsOf(t, r, c.what)
		if len(got) != 1 || got[0].Owner != c.owner || got[0].Name != c.name || got[0].Detail == "" {
			t.Errorf("%s: skipped = %+v", c.what, got)
		}
	}
}

func TestShareToItsOwnerSkipped(t *testing.T) {
	dir := storage(t)
	row := "map;/alice/self/;/alice/cal-work/;none;alice;alice;rw;True;True;False;False;1;1;{};{}\r\n"
	f, err := os.OpenFile(filepath.Join(dir, "collection-db/sharing.csv"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(row)
	_ = f.Close()
	r := open(t, dir)
	got := skipsOf(t, r, skipSelf)
	if len(got) != 1 || got[0].Owner != "alice" || got[0].Name != "cal-work" || !strings.Contains(got[0].Detail, "owner") {
		t.Errorf("skipped = %+v", got)
	}
	checkShares(t, shares(t, r))
}

func TestSharingDatabaseErrors(t *testing.T) {
	const header = "ShareType;PathOrToken;PathMapped;Conversion;Owner;User;Permissions;EnabledByOwner;EnabledByUser;HiddenByOwner;HiddenByUser;TimestampCreated;TimestampUpdated;Properties;Actions\r\n"
	for name, content := range map[string]string{
		"missing column": "ShareType;PathOrToken\r\nmap;/x/\r\n",
		"bad bool":       header + "map;/bob/x/;/alice/cal-work/;none;alice;bob;r;maybe;True;False;False;1;1;{};{}\r\n",
		"short row":      header + "map;/bob/x/\r\n",
		"empty":          "",
		"other columns":  strings.Repeat("x;", 14) + "x\r\n",
	} {
		dir := storage(t)
		write(t, dir, "collection-db/sharing.csv", content)
		if _, err := Open(dir); err == nil {
			t.Errorf("%s: opened", name)
		}
	}

	// files: wrong version, wrong shape, not a pickle
	for name, data := range map[string][]byte{
		"not a pickle":    []byte("hello"),
		"wrong version":   pickleOf("2", true),
		"not a dict":      pickleOf("1", false),
		"not a pair":      {'}', '.'},
		"truncated":       pickleOf("1", true)[:6],
		"no flags":        pickleShare(map[string]any{"ShareType": "map", "PathOrToken": "/bad/", "PathMapped": "/alice/cal-work/"}),
		"no path":         pickleShare(map[string]any{"ShareType": "map", "PathOrToken": "/bad/", "EnabledByOwner": true, "EnabledByUser": true}),
		"unknown type":    pickleShare(map[string]any{"ShareType": "link", "PathOrToken": "/bad/", "PathMapped": "/alice/cal-work/", "EnabledByOwner": true, "EnabledByUser": true}),
		"file name moved": pickleShare(map[string]any{"ShareType": "map", "PathOrToken": "/other/", "PathMapped": "/alice/cal-work/", "EnabledByOwner": true, "EnabledByUser": true}),
	} {
		dir := withFilesDB(t)
		p := filepath.Join(dir, "collection-db/files/map/%2Fbad%2F")
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(dir); err == nil {
			t.Errorf("%s: opened", name)
		}
	}
}

func TestFilesDatabaseLayout(t *testing.T) {
	dir := withFilesDB(t)
	// A subfolder is no share, and a database without a token folder is fine.
	write(t, dir, "collection-db/files/map/subfolder/ignored", "x")
	if err := os.RemoveAll(filepath.Join(dir, "collection-db/files/token")); err != nil {
		t.Fatal(err)
	}
	// A share written by hand is read like one Radicale wrote.
	share := pickleShare(map[string]any{"ShareType": "map", "PathOrToken": "/dave/x/", "PathMapped": "/bob/personal/", "User": "dave", "Permissions": "rw", "Conversion": "none", "EnabledByOwner": true, "EnabledByUser": true})
	if err := os.WriteFile(filepath.Join(dir, "collection-db/files/map/%2Fdave%2Fx%2F"), share, 0o644); err != nil {
		t.Fatal(err)
	}
	got := shares(t, open(t, dir))
	if !slices.ContainsFunc(got, func(s source.Share) bool {
		return s.ResourceID == "bob/personal" && s.Target == user("dave") && s.Access == source.ReadWrite
	}) {
		t.Errorf("shares = %+v", got)
	}
	for _, s := range got {
		if s.Public {
			t.Errorf("public share without a token folder: %+v", s)
		}
	}
}

// pickleShare writes (version "1", dict) with string and bool values, in the framing of Python's protocol 4.
func pickleShare(fields map[string]any) []byte {
	str := func(b []byte, s string) []byte { return append(append(b, 0x8c, byte(len(s))), s...) }
	b := []byte{0x80, 4}
	b = str(b, "1")
	b = append(b, '}', '(')
	for k, v := range fields {
		b = str(b, k)
		switch v := v.(type) {
		case string:
			b = str(b, v)
		case bool:
			if v {
				b = append(b, 0x88)
			} else {
				b = append(b, 0x89)
			}
		}
	}
	return append(b, 'u', 0x86, '.')
}

// pickleOf returns the pickle (version, {}) or (version, "x"), written the way Python's protocol 4 does.
func pickleOf(version string, dict bool) []byte {
	b := []byte{0x80, 4, 0x8c, byte(len(version))}
	b = append(b, version...)
	if dict {
		b = append(b, '}')
	} else {
		b = append(b, 0x8c, 1, 'x')
	}
	return append(b, 0x86, '.') // TUPLE2, STOP
}

func TestBadTokenRowErrorDoesNotQuoteTheToken(t *testing.T) {
	const header = "ShareType;PathOrToken;PathMapped;Conversion;Owner;User;Permissions;EnabledByOwner;EnabledByUser;HiddenByOwner;HiddenByUser;TimestampCreated;TimestampUpdated;Properties;Actions\r\n"
	dir := storage(t)
	write(t, dir, "collection-db/sharing.csv", header+"token;/.token/v1/SECRETSECRET/;/alice/cal-work/;none;alice;alice;r;maybe;False;True;True;1;1;{};{}\r\n")
	_, err := Open(dir)
	if err == nil {
		t.Fatal("opened")
	}
	if strings.Contains(err.Error(), "SECRET") || !strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), "token") {
		t.Errorf("err = %v, want the line and the share type but not the token", err)
	}
}

// Radicale's map-share Permissions filter the owner's rights: r reads, i is
// the GET-only part of r, w writes, and f (since 3.8.2) shows free/busy only.
// Only r or i lets the recipient read the data.
func TestSharePermissions(t *testing.T) {
	for _, c := range []struct {
		perms  string
		access source.Access // "" when the share is skipped
		skip   string
	}{
		{"rw", source.ReadWrite, ""},
		{"iw", source.ReadWrite, ""},
		{"i", source.ReadOnly, ""},
		{"r", source.ReadOnly, ""},
		{"f", "", "free/busy-only share"},
		{"fw", "", "free/busy-only share"},
		{"", "", "share without read permission"},
		{"w", "", "share without read permission"},
	} {
		dir := storage(t)
		appendCSV(t, dir, "map;/dave/x/;/alice/cal-work/;none;alice;dave;"+c.perms+";True;True;False;False;1;1;{};{}\r\n")
		r := open(t, dir)
		var got []source.Share
		for _, s := range shares(t, r) {
			if s.Target == user("dave") {
				got = append(got, s)
			}
		}
		if c.access != "" {
			if len(got) != 1 || got[0].Access != c.access {
				t.Errorf("%q: shares to dave = %+v, want %s", c.perms, got, c.access)
			}
			continue
		}
		if len(got) != 0 {
			t.Errorf("%q: shares to dave = %+v, want none", c.perms, got)
		}
		skipped := skipsOf(t, r, c.skip)
		if len(skipped) != 1 || skipped[0].Owner != "alice" || skipped[0].Name != "cal-work" || !strings.Contains(skipped[0].Detail, "dave") {
			t.Errorf("%q: skipped = %+v", c.perms, skipped)
		}
	}

	// A public link without read permission is no link either.
	dir := storage(t)
	appendCSV(t, dir, "token;/.token/v1/DDDDDDDDDDDDDDDDDDDDDDDD/;/alice/cal-work/;none;alice;alice;f;True;False;False;False;1;1;{};{}\r\n")
	r := open(t, dir)
	checkShares(t, shares(t, r))
	skipped := skipsOf(t, r, "free/busy-only share")
	if len(skipped) != 1 || !strings.Contains(skipped[0].Detail, "public link") || strings.Contains(skipped[0].Detail, "DDDD") {
		t.Errorf("token: skipped = %+v", skipped)
	}
}

func appendCSV(t *testing.T, dir, line string) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(dir, "collection-db/sharing.csv"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(line); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// In the files database a token share's file is named after the public link's
// secret, so an error names the folder and the share type, not the file.
func TestBadTokenFileErrorDoesNotQuoteTheToken(t *testing.T) {
	const secret = "%2F.token%2Fv1%2FSECRETSECRET%2F"
	for name, data := range map[string][]byte{
		"not a pickle":    []byte("hello"),
		"file name moved": pickleShare(map[string]any{"ShareType": "token", "PathOrToken": "/.token/v1/OTHER/", "PathMapped": "/alice/cal-work/", "EnabledByOwner": true, "EnabledByUser": true}),
	} {
		dir := withFilesDB(t)
		if err := os.WriteFile(filepath.Join(dir, "collection-db/files/token", secret), data, 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := Open(dir)
		if err == nil {
			t.Fatalf("%s: opened", name)
		}
		if strings.Contains(err.Error(), "SECRET") || !strings.Contains(err.Error(), "token") {
			t.Errorf("%s: err = %v, want the folder and the share type but not the token", name, err)
		}
	}
}
