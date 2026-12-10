package nextcloud

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

// TestDumps reads the seeded Nextcloud instances of test/nextcloud. Each
// dump is loaded once and every check runs on it; test/nextcloud/README.md
// lists what was seeded.
func TestDumps(t *testing.T) {
	eachDump(t, func(t *testing.T, r *Reader, fx fixtureInfo) {
		ctx := context.Background()
		cals, err := r.Calendars(ctx)
		if err != nil {
			t.Fatal(err)
		}
		books, err := r.AddressBooks(ctx)
		if err != nil {
			t.Fatal(err)
		}

		t.Run("users", func(t *testing.T) {
			users, err := r.Users(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(users) != fx.Rows["oc_users"] {
				t.Fatalf("%d users, want %d", len(users), fx.Rows["oc_users"])
			}
			by := map[string]source.User{}
			for _, u := range users {
				by[u.ID] = u
			}
			want := map[string]source.User{
				"admin": {ID: "admin", Enabled: true},
				"alice": {ID: "alice", DisplayName: "Alice", Email: "alice@example.org", Enabled: true},
				"bob":   {ID: "bob", DisplayName: "Bob", Email: "bob@example.org", Enabled: true},
				"carol": {ID: "carol", DisplayName: "Carol", Email: "carol@example.org", Enabled: true},
				"dave":  {ID: "dave", DisplayName: "Dave", Email: "dave@example.org", Enabled: false},
			}
			if !reflect.DeepEqual(by, want) {
				t.Errorf("users =\n%+v\nwant\n%+v", by, want)
			}
		})

		t.Run("groups", func(t *testing.T) {
			groups, err := r.Groups(ctx)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, g := range groups {
				got[g.ID] = strings.Join(g.Members, ",")
			}
			want := map[string]string{"admin": "admin", "staff": "alice,bob", "team": "carol,dave"}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("groups = %v, want %v", got, want)
			}
		})

		t.Run("calendars and objects", func(t *testing.T) {
			read := map[string]bool{}
			for _, c := range cals {
				key := principalURI(c.Owner) + "/" + c.URI
				read[key] = true
				want, ok := fx.Calendars[key]
				if !ok || want.InTrash != 0 {
					t.Errorf("read calendar %s, which the description does not list as live", key)
					continue
				}
				n := 0
				err := r.CalendarObjects(ctx, c.ID, func(o source.Object) error {
					n++
					if int64(len(o.Data)) != o.Size {
						return fmt.Errorf("%s: %d bytes, size column says %d", o.URI, len(o.Data), o.Size)
					}
					if !strings.HasPrefix(string(o.Data), "BEGIN:VCALENDAR") || o.ETag == "" || o.URI == "" || o.UID == "" {
						return fmt.Errorf("odd object %+v", o)
					}
					if strings.HasSuffix(o.URI, "-deleted.ics") {
						return fmt.Errorf("%s is in the trash bin", o.URI)
					}
					return nil
				})
				if err != nil {
					t.Fatalf("%s: %v", key, err)
				}
				if n != want.Objects {
					t.Errorf("%s holds %d objects, want %d", key, n, want.Objects)
				}
			}
			for key, c := range fx.Calendars {
				if c.InTrash == 0 && !read[key] {
					t.Errorf("calendar %s was not read", key)
				}
			}
			byKey := map[string]source.Calendar{}
			for _, c := range cals {
				byKey[c.Owner.Name+"/"+c.URI] = c
			}
			if got := byKey["alice/archive"].DisplayName; got != "Archiv 2024 (ä)" {
				t.Errorf("archive name = %q", got)
			}
			if got := byKey["alice/tasks"].Components; fmt.Sprint(got) != "[VTODO]" {
				t.Errorf("tasks components = %v", got)
			}
			if sys := byKey["system/contact_birthdays"]; sys.Owner.Kind != source.PrincipalSystem {
				t.Errorf("system birthday calendar = %+v", sys)
			}
		})

		t.Run("address books and cards", func(t *testing.T) {
			if len(books) != fx.Rows["oc_addressbooks"] {
				t.Fatalf("%d address books, want %d", len(books), fx.Rows["oc_addressbooks"])
			}
			cards := map[string]int{}
			total := 0
			for _, b := range books {
				err := r.Cards(ctx, b.ID, func(c source.Card) error {
					if int64(len(c.Data)) != c.Size || !strings.HasPrefix(string(c.Data), "BEGIN:VCARD") {
						return fmt.Errorf("odd card %s", c.URI)
					}
					cards[b.Owner.Name+"/"+b.URI]++
					total++
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				if b.Owner.Kind == source.PrincipalSystem && b.URI != "system" {
					t.Errorf("system address book %+v", b)
				}
			}
			if total != fx.Rows["oc_cards"] {
				t.Errorf("%d cards, want %d", total, fx.Rows["oc_cards"])
			}
			if cards["alice/contacts"] != 12 || cards["alice/friends"] != 5 || cards["bob/contacts"] != 3 {
				t.Errorf("cards per address book = %v", cards)
			}
		})

		t.Run("subscriptions", func(t *testing.T) {
			subs, err := r.Subscriptions(ctx)
			if err != nil {
				t.Fatal(err)
			}
			want := []source.Subscription{{Owner: user("alice"), URI: "holidays", DisplayName: "Holidays", Source: "https://calendar.invalid/holidays.ics"}}
			if !reflect.DeepEqual(subs, want) {
				t.Errorf("subscriptions = %+v", subs)
			}
		})

		t.Run("shares", func(t *testing.T) {
			shares, err := r.Shares(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, s := range shares {
				got = append(got, fmt.Sprintf("%s %s -> %s %s public=%v excluded=%v", s.Kind, resource(s, cals, books),
					s.Target, s.Access, s.Public, s.ExcludedMembers))
			}
			slices.Sort(got)
			want := []string{
				"addressbook alice/friends -> user:bob read-write public=false excluded=[]",
				"calendar alice/archive -> user:alice read-only public=true excluded=[]",
				"calendar alice/work -> group:team read-only public=false excluded=[carol]",
				"calendar alice/work -> user:bob read-write public=false excluded=[]",
				"calendar bob/projects -> user:alice read-write public=false excluded=[]",
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("shares =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})

		t.Run("app tokens", func(t *testing.T) {
			tokens, err := r.AppTokens(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(tokens) != len(fx.AppTokens) {
				t.Fatalf("%d tokens, want %d", len(tokens), len(fx.AppTokens))
			}
			for i, want := range fx.AppTokens {
				got := tokens[i]
				sum := sha512.Sum512([]byte(want.Token + fx.Secret))
				if got.User != want.User || got.Name != want.Name || got.Digest != want.Digest || got.Digest != hex.EncodeToString(sum[:]) {
					t.Errorf("token %d = %+v, want %s %q with digest %s", i, got, want.User, want.Name, want.Digest)
				}
				if got.LastActivity.IsZero() {
					t.Errorf("token %q has no last activity", got.Name)
				}
			}
		})

		// Older versions lack some tables and the token column; the lookups
		// that guard them work on every database.
		t.Run("table and column lookups", func(t *testing.T) {
			for table, want := range map[string]bool{"dav_absence": true, "calendars_federated": true, "dav_cal_proxy": true, "no_such_table": false} {
				if got, err := r.hasTable(ctx, table); err != nil || got != want {
					t.Errorf("hasTable(%s) = %v, %v", table, got, err)
				}
			}
			for column, want := range map[string]bool{"token": true, "no_such_column": false} {
				if got, err := r.hasColumn(ctx, "dav_shares", column); err != nil || got != want {
					t.Errorf("hasColumn(dav_shares, %s) = %v, %v", column, got, err)
				}
			}
		})

		t.Run("skipped", func(t *testing.T) {
			got := skipped(t, r)
			var want []source.Skipped
			for _, key := range sortedKeys(fx.Calendars) {
				c := fx.Calendars[key]
				owner, uri := splitKey(key)
				switch {
				case c.InTrash > 0:
					want = append(want, source.Skipped{What: "calendar in the trash bin", Owner: owner, Name: uri,
						Detail: plural(c.Objects+c.TrashedObjects) + "; restore the calendar in Nextcloud first to migrate it"})
				case c.TrashedObjects > 0:
					want = append(want, source.Skipped{What: "objects in the trash bin", Owner: owner, Name: uri,
						Detail: plural(c.TrashedObjects) + map[bool]string{true: "; restore it in Nextcloud first to migrate it",
							false: "; restore them in Nextcloud first to migrate them"}[c.TrashedObjects == 1]})
				}
			}
			want = append(want, source.Skipped{What: "calendar delegation", Owner: "alice", Name: "bob", Detail: "read and write; set it up again in the new service"})
			// Added by addRows after loading the dump.
			want = append(want,
				source.Skipped{What: "federated calendar", Owner: "bob", Name: "Partner",
					Detail: "shared by x@other.invalid from https://other.invalid/remote.php/dav/remote-calendars/abc"},
				source.Skipped{What: "out-of-office", Owner: "carol", Name: "2026-12-21 to 2027-01-04", Detail: "Holidays"})
			if !sameSkipped(got, want) {
				t.Errorf("skipped =\n%+v\nwant\n%+v", got, want)
			}
		})
	})
}

func plural(n int) string {
	if n == 1 {
		return "1 object"
	}
	return fmt.Sprintf("%d objects", n)
}

func principalURI(p source.Principal) string {
	return "principals/" + map[source.PrincipalKind]string{
		source.PrincipalUser: "users", source.PrincipalGroup: "groups", source.PrincipalSystem: "system",
	}[p.Kind] + "/" + p.Name
}

func splitKey(key string) (owner, uri string) {
	i := strings.LastIndexByte(key, '/')
	p, err := source.ParsePrincipal(key[:i])
	if err != nil {
		return key[:i], key[i+1:]
	}
	return p.Name, key[i+1:]
}

func resource(s source.Share, cals []source.Calendar, books []source.AddressBook) string {
	for _, c := range cals {
		if s.Kind == source.ResourceCalendar && c.ID == s.ResourceID {
			return c.Owner.Name + "/" + c.URI
		}
	}
	for _, b := range books {
		if s.Kind == source.ResourceAddressBook && b.ID == s.ResourceID {
			return b.Owner.Name + "/" + b.URI
		}
	}
	return "?" + s.ResourceID
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// sameSkipped compares the entries in any order.
func sameSkipped(a, b []source.Skipped) bool {
	key := func(s []source.Skipped) []string {
		out := make([]string, 0, len(s))
		for _, x := range s {
			out = append(out, fmt.Sprintf("%+v", x))
		}
		slices.Sort(out)
		return out
	}
	return reflect.DeepEqual(key(a), key(b))
}
