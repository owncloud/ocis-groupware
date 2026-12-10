package migrate

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/LukasHirt/groupkit/store"

	"github.com/owncloud/ocis-groupware/internal/migrate/idmap"
	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

// mapperOf maps users and groups by the CSV text.
func mapperOf(t *testing.T, users, groups string) *idmap.Mapper {
	t.Helper()
	m := idmap.New()
	if err := m.LoadUsersCSV(strings.NewReader(users)); err != nil {
		t.Fatal(err)
	}
	if err := m.LoadGroupsCSV(strings.NewReader(groups)); err != nil {
		t.Fatal(err)
	}
	return m
}

// Two source users on one oCIS user would share a principal, and one would
// get the other's data. Neither is migrated.
func TestUsersOnOneOCISUserAreSkipped(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.users = append(src.users, user("mallory"), user("trent"))
	src.cals = append(src.cals, source.Calendar{ID: "2", Owner: userP("bob"), URI: "projects", DisplayName: "Projects"})
	src.objects["2"] = []source.Object{{URI: "p.ics", Data: ics("p", "P")}}
	src.shares = append(src.shares,
		source.Share{Kind: source.ResourceCalendar, ResourceID: "2", Target: userP("mallory"), Access: source.ReadWrite},
		source.Share{Kind: source.ResourceCalendar, ResourceID: "2", Target: userP("trent"), Access: source.ReadOnly})
	src.tokens = []source.AppToken{{User: "mallory", Name: "Phone", Digest: strings.Repeat("ab", 64)}}
	m := mapperOf(t, "alice,o-x\nbob,ocis-bob\nmallory,o-x\ntrent,o-x\n", "team,ocis-team\n")
	rep, err := Run(context.Background(), e.config(src, m))
	if err != nil {
		t.Fatal(err)
	}
	reasons := map[string]string{}
	for _, u := range rep.Users {
		if u.Status == StatusSkipped {
			reasons[u.Login] = u.Reason
		}
	}
	want := map[string]string{
		"alice":   "maps to the same oCIS user as mallory, trent; give each the right oCIS id in a --users file",
		"mallory": "maps to the same oCIS user as alice, trent; give each the right oCIS id in a --users file",
		"trent":   "maps to the same oCIS user as alice, mallory; give each the right oCIS id in a --users file",
	}
	for login, reason := range want {
		if reasons[login] != reason {
			t.Errorf("%s: reason %q, want %q", login, reasons[login], reason)
		}
	}
	if _, err := e.reg.Get("migrated-o-x"); err == nil {
		t.Fatal("a principal was created for the shared oCIS user")
	}
	var unmapped []string
	for _, u := range rep.Unmapped {
		unmapped = append(unmapped, u.ID+": "+u.Reason)
	}
	if got := strings.Join(unmapped, "\n"); got != "alice: "+want["alice"]+"\nmallory: "+want["mallory"]+"\ntrent: "+want["trent"] {
		t.Errorf("unmapped:\n%s", got)
	}
	for _, s := range rep.Shares {
		if s.Owner == "bob" && s.Status != StatusSkipped {
			t.Errorf("share %+v was written", s)
		}
	}
	if members := e.shares.Members(store.CollectionRef{Owner: "migrated-ocis-bob", Kind: store.KindCalendar, Name: "projects"}); len(members) != 0 {
		t.Errorf("projects members = %+v", members)
	}
	if rep.Totals.Tokens != 0 {
		t.Errorf("totals = %+v", rep.Totals)
	}
}

// Users on different oCIS users are not touched by the check.
func TestUsersOnDifferentOCISUsersAreMigrated(t *testing.T) {
	e := newEnv(t, "s")
	rep := runIt(t, e, small(), nil)
	for _, u := range rep.Users {
		if u.Status == StatusSkipped {
			t.Fatalf("%s skipped: %s", u.Login, u.Reason)
		}
	}
	if len(rep.Unmapped) != 0 {
		t.Fatalf("unmapped = %+v", rep.Unmapped)
	}
}

// byMailMapper reports the given users as found by e-mail address.
type byMailMapper struct {
	Mapper
	users []string
}

func (m byMailMapper) Map(ctx context.Context, users, groups []string) (idmap.Result, error) {
	res, err := m.Mapper.Map(ctx, users, groups)
	res.UsersByMail = m.users
	return res, err
}

// An e-mail address can be set by its user, so a match by address is no
// reason to let the source user's app passwords sign in to the oCIS user.
func TestUsersMappedByEmailGetNoAppPasswords(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.tokens = []source.AppToken{
		{User: "alice", Name: "Phone", Digest: strings.Repeat("ab", 64)},
		{User: "bob", Name: "Laptop", Digest: strings.Repeat("cd", 64)},
	}
	m := byMailMapper{Mapper: csvMapper(t, []string{"alice", "bob"}, []string{"team"}), users: []string{"alice"}}
	for _, dry := range []bool{true, false} {
		cfg := e.config(src, m)
		cfg.DryRun = dry
		rep, err := Run(context.Background(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		if tk := rep.Users[0].Tokens; tk.Imported+tk.Existing+tk.Failed != 0 {
			t.Fatalf("dry run %v: alice's tokens = %+v", dry, tk)
		}
		if tk := rep.Users[1].Tokens; tk.Imported != 1 {
			t.Fatalf("dry run %v: bob's tokens = %+v", dry, tk)
		}
		if len(rep.Users[0].Calendars) != 1 || len(rep.Shares) != 2 {
			t.Fatalf("dry run %v: alice's data was not migrated: %+v, shares %+v", dry, rep.Users[0], rep.Shares)
		}
		var text strings.Builder
		if err := rep.WriteText(&text); err != nil {
			t.Fatal(err)
		}
		want := "\nUsers matched to oCIS by e-mail address\n" +
			"  alice: app passwords not imported; devices need a new app password\n"
		if !strings.Contains(text.String(), want) {
			t.Fatalf("dry run %v: report lacks %q:\n%s", dry, want, text.String())
		}
		var js strings.Builder
		if err := rep.WriteJSON(&js); err != nil {
			t.Fatal(err)
		}
		var parsed struct {
			ByMail []string `json:"users_matched_by_email"`
		}
		if err := json.Unmarshal([]byte(js.String()), &parsed); err != nil || len(parsed.ByMail) != 1 || parsed.ByMail[0] != "alice" {
			t.Fatalf("dry run %v: JSON users_matched_by_email = %v (%v)", dry, parsed.ByMail, err)
		}
	}
	if list, _ := e.reg.ListAppPasswords("migrated-ocis-alice"); len(list) != 0 {
		t.Fatalf("alice has app passwords %+v", list)
	}
}

// Nextcloud names a login-flow token after the browser's User-Agent, which
// can be longer than an app password name may be.
func TestLongAppPasswordNamesAreShortened(t *testing.T) {
	ua := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Safari/605.1.1 Zürich"
	if n := utf8.RuneCountInString(ua); n != 123 {
		t.Fatalf("the name has %d characters", n)
	}
	e := newEnv(t, "s")
	src := small()
	sum := sha512.Sum512([]byte("nc-token" + "s"))
	src.tokens = []source.AppToken{
		{User: "alice", Name: ua, Digest: hex.EncodeToString(sum[:])},
		{User: "alice", Name: "Phone\t\u200bwork\x00", Digest: strings.Repeat("ab", 64)},
	}
	rep := runIt(t, e, src, nil)
	if tk := rep.Users[0].Tokens; tk.Imported != 2 || tk.Failed != 0 {
		t.Fatalf("tokens = %+v", tk)
	}
	list, err := e.reg.ListAppPasswords("migrated-ocis-alice")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, ap := range list {
		names[ap.Name] = true
		if len(ap.Name) > 100 || !utf8.ValidString(ap.Name) {
			t.Errorf("name %q is %d bytes", ap.Name, len(ap.Name))
		}
	}
	short := ua[:97] + "…"
	if !names[short] || !names["Phone  work"] {
		t.Fatalf("names = %v, want %q and %q", names, short, "Phone  work")
	}
	// Once the token signed in, its digest is gone; a rerun finds it by the
	// shortened name.
	if _, err := e.reg.VerifyBasic(context.Background(), "alice", "nc-token"); err != nil {
		t.Fatal(err)
	}
	if tk := runIt(t, e, src, nil).Users[0].Tokens; tk.Imported != 0 || tk.Existing != 2 {
		t.Fatalf("rerun tokens = %+v", tk)
	}
}

func TestShortenName(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Phone", "Phone"},
		{strings.Repeat("a", 100), strings.Repeat("a", 100)},
		{strings.Repeat("a", 101), strings.Repeat("a", 97) + "…"},
		// The cut does not split the two bytes of ü.
		{strings.Repeat("a", 96) + "üüü", strings.Repeat("a", 96) + "…"},
		{"a\u202eb\x7fc", "a b c"},
	} {
		if got := appPasswordName(tc.in); got != tc.want {
			t.Errorf("appPasswordName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// A user found by login or the CSV file keeps the oCIS user; others who got
// there only by e-mail address are left out.
func TestEmailMatchGivesWayToTheUserFoundByLogin(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.users = append(src.users, user("mallory"))
	src.cals = append(src.cals, source.Calendar{ID: "3", Owner: userP("mallory"), URI: "evil", DisplayName: "Evil"})
	src.objects["3"] = []source.Object{{URI: "e.ics", Data: ics("e", "E")}}
	m := byMailMapper{Mapper: mapperOf(t, "alice,o-x\nbob,ocis-bob\nmallory,o-x\n", "team,ocis-team\n"), users: []string{"mallory"}}
	rep, err := Run(context.Background(), e.config(src, m))
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range rep.Users {
		switch u.Login {
		case "alice":
			if u.Status != StatusCreated || u.Owner != "migrated-o-x" {
				t.Errorf("alice: %+v", u)
			}
		case "mallory":
			if want := "the e-mail address leads to the oCIS user of alice; give the right oCIS id in a --users file"; u.Status != StatusSkipped || u.Reason != want {
				t.Errorf("mallory: %+v", u)
			}
		}
	}
	if len(rep.Unmapped) != 1 || rep.Unmapped[0].ID != "mallory" {
		t.Errorf("unmapped = %+v", rep.Unmapped)
	}
	if len(rep.UsersByMail) != 0 {
		t.Errorf("users by e-mail = %v", rep.UsersByMail)
	}
	if _, err := e.st.GetCollection(context.Background(), store.CollectionRef{Owner: "migrated-o-x", Kind: store.KindCalendar, Name: "evil"}); err == nil {
		t.Error("mallory's calendar went to alice's principal")
	}

	// Without a single user found otherwise, everyone is left out.
	e = newEnv(t, "s")
	m = byMailMapper{Mapper: mapperOf(t, "alice,o-x\nbob,o-x\nmallory,o-x\n", "team,ocis-team\n"), users: []string{"mallory"}}
	if rep, err = Run(context.Background(), e.config(src, m)); err != nil {
		t.Fatal(err)
	}
	if rep.Totals.UsersSkipped != 3 || len(rep.Unmapped) != 3 {
		t.Errorf("totals %+v, unmapped %+v", rep.Totals, rep.Unmapped)
	}
}

// Two runs for one user each still do not put two users of one installation
// on one principal.
func TestSecondUserOnAMigratedPrincipalIsSkipped(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.users = append(src.users, user("mallory"))
	src.cals = append(src.cals, source.Calendar{ID: "3", Owner: userP("mallory"), URI: "evil", DisplayName: "Evil"})
	src.objects["3"] = []source.Object{{URI: "e.ics", Data: ics("e", "E")}}
	m := mapperOf(t, "alice,o-x\nbob,ocis-bob\nmallory,o-x\n", "team,ocis-team\n")
	run := func(login string, dry bool) *UserReport {
		t.Helper()
		cfg := e.config(src, m)
		cfg.Users, cfg.DryRun = []string{login}, dry
		rep, err := Run(context.Background(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		return rep.Users[0]
	}
	if u := run("alice", false); u.Status != StatusCreated {
		t.Fatalf("alice: %+v", u)
	}
	if login, err := e.reg.MigratedFrom("migrated-o-x", "classic"); err != nil || login != "alice" {
		t.Fatalf("recorded %q, %v", login, err)
	}
	for _, dry := range []bool{true, false} {
		u := run("mallory", dry)
		if want := "the oCIS user was migrated from classic user alice already"; u.Status != StatusSkipped || u.Reason != want {
			t.Fatalf("dry run %v: mallory: %+v", dry, u)
		}
	}
	if _, err := e.st.GetCollection(context.Background(), store.CollectionRef{Owner: "migrated-o-x", Kind: store.KindCalendar, Name: "evil"}); err == nil {
		t.Error("mallory's calendar went to alice's principal")
	}
	// alice's own rerun is fine.
	if u := run("alice", false); u.Status != StatusExisting {
		t.Fatalf("alice rerun: %+v", u)
	}
	// Another source has its own entry.
	ncM := mapperOf(t, "mallory,o-x\n", "")
	cfg := e.config(namedSource{fakeSource: src, name: "Nextcloud"}, ncM)
	cfg.Users = []string{"mallory"}
	rep, err := Run(context.Background(), cfg)
	if err != nil || rep.Users[0].Status != StatusExisting {
		t.Fatalf("Nextcloud run: %+v, %v", rep, err)
	}
	if login, _ := e.reg.MigratedFrom("migrated-o-x", "nextcloud"); login != "mallory" {
		t.Fatalf("nextcloud entry %q", login)
	}
}

// A share recipient whose oCIS user holds another source user's data does
// not get the grant either: the principal is that other user's.
func TestShareToAUserOnAMigratedPrincipalIsSkipped(t *testing.T) {
	newSrc := func() *fakeSource {
		src := small()
		src.users = append(src.users, user("mallory"))
		src.cals = append(src.cals, source.Calendar{ID: "2", Owner: userP("bob"), URI: "projects", DisplayName: "Projects"})
		src.objects["2"] = []source.Object{{URI: "p.ics", Data: ics("p", "P")}}
		src.shares = []source.Share{{Kind: source.ResourceCalendar, ResourceID: "2", Target: userP("mallory"), Access: source.ReadWrite}}
		return src
	}
	m := func(t *testing.T) Mapper {
		return mapperOf(t, "alice,o-x\nbob,ocis-bob\nmallory,o-x\n", "team,ocis-team\n")
	}
	want := "the oCIS user was migrated from classic user alice already"
	check := func(t *testing.T, e *env, rep *Report, dry bool) {
		t.Helper()
		if len(rep.Shares) != 1 || rep.Shares[0].Status != StatusSkipped {
			t.Fatalf("dry run %v: shares = %+v", dry, rep.Shares)
		}
		found := false
		for _, u := range rep.Unmapped {
			found = found || u.ID == "mallory" && u.Reason == want
		}
		if !found {
			t.Fatalf("dry run %v: unmapped = %+v", dry, rep.Unmapped)
		}
		if members := e.shares.Members(store.CollectionRef{Owner: "migrated-ocis-bob", Kind: store.KindCalendar, Name: "projects"}); len(members) != 0 {
			t.Fatalf("dry run %v: projects members = %+v", dry, members)
		}
	}

	t.Run("two runs", func(t *testing.T) {
		e := newEnv(t, "s")
		src := newSrc()
		cfg := e.config(src, m(t))
		cfg.Users = []string{"alice"}
		if _, err := Run(context.Background(), cfg); err != nil {
			t.Fatal(err)
		}
		for _, dry := range []bool{true, false} {
			cfg := e.config(src, m(t))
			cfg.Users, cfg.DryRun = []string{"bob"}, dry
			rep, err := Run(context.Background(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			check(t, e, rep, dry)
		}
	})

	t.Run("one run", func(t *testing.T) {
		e := newEnv(t, "s")
		src := newSrc()
		cfg := e.config(src, m(t))
		cfg.Users = []string{"alice"}
		if _, err := Run(context.Background(), cfg); err != nil {
			t.Fatal(err)
		}
		for _, dry := range []bool{true, false} {
			cfg := e.config(src, m(t))
			cfg.Users, cfg.DryRun = []string{"bob", "mallory"}, dry
			rep, err := Run(context.Background(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			check(t, e, rep, dry)
			for _, u := range rep.Users {
				if u.Login == "mallory" && (u.Status != StatusSkipped || u.Reason != want) {
					t.Fatalf("dry run %v: mallory = %+v", dry, u)
				}
			}
		}
	})

	// A recipient without a principal yet keeps the grant, as before.
	t.Run("no principal yet", func(t *testing.T) {
		e := newEnv(t, "s")
		cfg := e.config(newSrc(), m(t))
		cfg.Users = []string{"bob"}
		rep, err := Run(context.Background(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Shares) != 1 || rep.Shares[0].Status != StatusCreated {
			t.Fatalf("shares = %+v", rep.Shares)
		}
	})
}
