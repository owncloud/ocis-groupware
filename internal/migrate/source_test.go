package migrate

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/owncloud/ocis-groupware/internal/migrate/classic"
	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

// The classic reader is a source.
var _ Source = (*classic.Reader)(nil)

func TestClassicReaderNamesItselfAndSkipsNothing(t *testing.T) {
	r, err := classic.NewReader(nil, classic.MySQL)
	if err != nil {
		t.Fatal(err)
	}
	skipped, err := r.Skipped(context.Background())
	if r.Name() != "classic" || skipped != nil || err != nil {
		t.Errorf("Name() = %q, Skipped() = %v, %v", r.Name(), skipped, err)
	}
}

// namedSource is a fakeSource that calls itself something other than
// classic and reports what it cannot carry over.
type namedSource struct {
	*fakeSource
	name    string
	skipped []source.Skipped
}

func (n namedSource) Name() string { return n.name }
func (n namedSource) Skipped(context.Context) ([]source.Skipped, error) {
	return n.skipped, nil
}

func TestRunnerReportsSourceSkips(t *testing.T) {
	e := newEnv(t, "s")
	src := namedSource{fakeSource: small(), name: "classic", skipped: []source.Skipped{
		{What: "calendar delegation", Owner: "alice", Name: "bob", Detail: "x"},
		{What: "second thing", Owner: "bob", Name: "n", Detail: "y"},
	}}
	src.subs = []source.Subscription{{Owner: userP("alice"), URI: "holidays", DisplayName: "Holidays", Source: "https://example.org/h.ics"}}
	rep, err := Run(context.Background(), e.config(src, csvMapper(t, []string{"alice", "bob"}, []string{"team"})))
	if err != nil {
		t.Fatal(err)
	}
	// The report sorts what is not migrated, so look for the entries.
	n := rep.NotMigrated
	if len(n) != 3 {
		t.Fatalf("not migrated = %+v", n)
	}
	for _, want := range []NotMigrated{
		{What: "calendar delegation", Owner: "alice", Name: "bob", Detail: "x"},
		{What: "second thing", Owner: "bob", Name: "n", Detail: "y"},
	} {
		if !slices.Contains(n, want) {
			t.Errorf("%+v is not in %+v", want, n)
		}
	}
	if rep.Totals.NotMigrated != 3 {
		t.Errorf("totals = %+v", rep.Totals)
	}
	var out strings.Builder
	if err := rep.WriteText(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "calendar delegation") || !strings.Contains(out.String(), "bob") {
		t.Errorf("the text report does not name the skip:\n%s", out.String())
	}
}

func TestRunnerNamesTheSource(t *testing.T) {
	e := newEnv(t, "s")
	src := namedSource{fakeSource: &fakeSource{
		users: []source.User{user("alice")},
		cals:  []source.Calendar{{ID: "2", Owner: userP("alice"), URI: birthdayCalendar}},
		books: []source.AddressBook{{ID: "3", Owner: source.Principal{Kind: source.PrincipalSystem, Name: "system"}, URI: "users"}},
	}, name: "radicale"}
	rep, err := Run(context.Background(), e.config(src, csvMapper(t, []string{"alice"}, nil)))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := rep.WriteText(&out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"radicale generates it from the birthdays", "radicale generates it from the list of users"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "classic") {
		t.Errorf("the report names classic for another source:\n%s", out.String())
	}
	_, err = Run(context.Background(), func() Config {
		c := e.config(src, csvMapper(t, []string{"alice"}, nil))
		c.Users = []string{"nobody"}
		return c
	}())
	if err == nil || !strings.Contains(err.Error(), "not a user of the radicale installation") {
		t.Errorf("err = %v", err)
	}
}

func TestUserRunListsOnlyTheSelectedUsersSkips(t *testing.T) {
	skipped := []source.Skipped{
		{What: "calendar delegation", Owner: "alice", Name: "bob", Detail: "write"},
		{What: "out-of-office", Owner: "bob", Name: "2026-12-24 to 2026-12-31", Detail: "holidays"},
		{What: "calendar", Owner: "team", Name: "shared", Detail: "only users own data here"},
		{What: "share", Owner: "principals/circles/x", Name: "c", Detail: "to a team"},
	}
	whats := func(rep *Report) []string {
		var out []string
		for _, n := range rep.NotMigrated {
			out = append(out, n.What+" "+n.Owner)
		}
		return out
	}
	e := newEnv(t, "s")
	src := namedSource{fakeSource: small(), name: "Nextcloud", skipped: skipped}

	// A run for bob lists bob's entries only: not alice's, and not those
	// of groups or other principals, which belong to no selected user.
	rep := runIt(t, e, src, func(c *Config) { c.Users = []string{"bob"} })
	if got := whats(rep); !slices.Equal(got, []string{"out-of-office bob"}) {
		t.Fatalf("not migrated for bob = %v", got)
	}
	// A run for everyone lists every entry.
	rep = runIt(t, e, src, nil)
	if got := whats(rep); len(got) != len(skipped) {
		t.Fatalf("not migrated for everyone = %v", got)
	}
}

func TestUserRunKeepsInstallationWideSkips(t *testing.T) {
	skipped := []source.Skipped{
		{What: "rights rules", Detail: "not read"},
		{What: "disabled share", Owner: "alice", Name: "work", Detail: "off"},
	}
	e := newEnv(t, "s")
	src := namedSource{fakeSource: small(), name: "Radicale", skipped: skipped}
	// An entry without an owner concerns the whole installation, so a run
	// for bob lists it too.
	rep := runIt(t, e, src, func(c *Config) { c.Users = []string{"bob"} })
	if want := []NotMigrated{{What: "rights rules", Detail: "not read"}}; !slices.Equal(rep.NotMigrated, want) {
		t.Fatalf("not migrated for bob = %+v, want %+v", rep.NotMigrated, want)
	}
}

func TestFederatedSharesHaveTheirOwnWording(t *testing.T) {
	e := newEnv(t, "s")
	src := small()
	src.shares = append(src.shares,
		source.Share{Kind: source.ResourceCalendar, ResourceID: "1", Target: userP("alice"), Access: source.ReadOnly, Public: true},
		source.Share{Kind: source.ResourceCalendar, ResourceID: "1", Target: userP("alice"), Access: source.ReadOnly, Public: true, Federated: true},
	)
	rep := runIt(t, e, namedSource{fakeSource: src, name: "Nextcloud"}, nil)
	for _, want := range []NotMigrated{
		{What: "public link", Owner: "alice", Name: "work", Detail: "recreate it in the new service if it is still needed"},
		{What: "federated share", Owner: "alice", Name: "work", Detail: "the recipient is a user of another server, which the service cannot share with"},
	} {
		if !slices.Contains(rep.NotMigrated, want) {
			t.Errorf("%+v is not in %+v", want, rep.NotMigrated)
		}
	}
	if len(rep.NotMigrated) != 2 || len(rep.Shares) != 2 {
		t.Fatalf("not migrated = %+v, shares = %+v", rep.NotMigrated, rep.Shares)
	}
}
