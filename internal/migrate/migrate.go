// Package migrate copies the calendars, address books, shares and app tokens
// of another installation into the data directory of the service. The
// installation is read through a Source, such as the database of a classic
// ownCloud 10 or a Nextcloud installation.
//
// A run reads a Source and writes through the file store, the
// principals registry and the shares of the data directory, so the service
// must not run at the same time. It can be repeated: what a run already
// copied is recognised by owner, collection name, object name and content
// and is left alone, so a second run adds only what is new. Nothing in the
// target is overwritten or deleted.
package migrate

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/LukasHirt/groupkit/store"

	"github.com/owncloud/ocis-groupware/internal/migrate/idmap"
	"github.com/owncloud/ocis-groupware/internal/migrate/source"
	"github.com/owncloud/ocis-groupware/internal/principals"
	"github.com/owncloud/ocis-groupware/internal/sharing"
)

// OwnerPrefix starts the owner of every principal the migration creates. The
// rest is the user's oCIS id, which stays the same however often the
// migration runs.
const OwnerPrefix = "migrated-"

// Source is what a run reads. *classic.Reader and *nextcloud.Reader
// implement it.
//
// Collection ids are opaque strings the source chooses; the runner only
// hands them back to CalendarObjects and Cards and matches them against
// Share.ResourceID.
type Source interface {
	// Name says what the source is, spelled the way the report writes it:
	// "classic", "Nextcloud", "Radicale". The report words its texts with
	// it, for example "not an account of the classic installation".
	Name() string
	Users(ctx context.Context) ([]source.User, error)
	Calendars(ctx context.Context) ([]source.Calendar, error)
	CalendarObjects(ctx context.Context, calendarID string, fn func(source.Object) error) error
	AddressBooks(ctx context.Context) ([]source.AddressBook, error)
	Cards(ctx context.Context, addressBookID string, fn func(source.Card) error) error
	Subscriptions(ctx context.Context) ([]source.Subscription, error)
	Shares(ctx context.Context) ([]source.Share, error)
	// AppTokens returns nil, nil for a source without app tokens.
	AppTokens(ctx context.Context) ([]source.AppToken, error)
	// Skipped lists what the source holds and cannot express in the types
	// above, in any order. The report lists it as not migrated, and the
	// runner sorts those entries together with its own.
	Skipped(ctx context.Context) ([]source.Skipped, error)
}

// Mapper maps classic ids to oCIS ids. *idmap.Mapper implements it.
type Mapper interface {
	Map(ctx context.Context, userIDs, groupIDs []string) (idmap.Result, error)
}

// Config holds what Run needs.
type Config struct {
	Source   Source
	Mapper   Mapper
	Store    store.Store
	Registry *principals.Registry
	Shares   *sharing.Shares
	// Users limits the run to these classic user ids. Empty means everyone.
	Users []string
	// DryRun computes the report and writes nothing.
	DryRun bool
	// LegacyTokensEnabled says whether the service is configured to check
	// imported tokens. Without it they are stored but never work, and the
	// report says so.
	LegacyTokensEnabled bool
	Logger              *slog.Logger
	// Now gives the time recorded as the last confirmation of an imported
	// user. It defaults to time.Now.
	Now func() time.Time
}

type runner struct {
	cfg    Config
	log    *slog.Logger
	report *Report

	users map[string]source.User
	ids   idmap.Result
	// dropped gives, per user left out of r.ids because their oCIS id is
	// another user's as well, the reason for the report.
	dropped map[string]string
	// byMail holds the users mapped by e-mail address. Their app tokens
	// are not imported.
	byMail map[string]bool
	// owners maps a classic user id to the owner the data goes to.
	owners map[string]string
	// colls remembers, per classic calendar or address book, where it went.
	cals  map[string]target
	books map[string]target
}

// target is the collection a classic calendar or address book was copied
// to. ID is empty in a dry run for a collection that does not exist yet.
type target struct {
	ref store.CollectionRef
	id  string
}

// Run performs the migration and returns the report. It stops at the first
// error that makes continuing pointless, such as a source that cannot be read
// or a directory that refuses the token. Problems with single items are in
// the report and do not stop the run.
func Run(ctx context.Context, cfg Config) (*Report, error) {
	switch {
	case cfg.Source == nil, cfg.Mapper == nil, cfg.Store == nil, cfg.Registry == nil, cfg.Shares == nil:
		return nil, errors.New("migrate: source, mapper, store, registry and shares are required")
	}
	r := &runner{
		cfg: cfg, log: cfg.Logger, report: &Report{DryRun: cfg.DryRun},
		users:  map[string]source.User{},
		owners: map[string]string{}, cals: map[string]target{}, books: map[string]target{},
	}
	if r.cfg.Now == nil {
		r.cfg.Now = time.Now
	}
	if r.log == nil {
		r.log = slog.New(slog.DiscardHandler)
	}
	if err := r.run(ctx); err != nil {
		return nil, err
	}
	r.report.finish()
	return r.report, nil
}

func (r *runner) run(ctx context.Context) error {
	src := r.cfg.Source
	users, err := src.Users(ctx)
	if err != nil {
		return fmt.Errorf("migrate: read users: %w", err)
	}
	cals, err := src.Calendars(ctx)
	if err != nil {
		return fmt.Errorf("migrate: read calendars: %w", err)
	}
	books, err := src.AddressBooks(ctx)
	if err != nil {
		return fmt.Errorf("migrate: read address books: %w", err)
	}
	subs, err := src.Subscriptions(ctx)
	if err != nil {
		return fmt.Errorf("migrate: read subscriptions: %w", err)
	}
	shares, err := src.Shares(ctx)
	if err != nil {
		return fmt.Errorf("migrate: read shares: %w", err)
	}
	tokens, err := src.AppTokens(ctx)
	if err != nil {
		return fmt.Errorf("migrate: read app tokens: %w", err)
	}
	skipped, err := src.Skipped(ctx)
	if err != nil {
		return fmt.Errorf("migrate: read what the source cannot carry over: %w", err)
	}

	for _, u := range users {
		r.users[u.ID] = u
	}
	selected, err := r.selectUsers()
	if err != nil {
		return err
	}
	inScope := map[string]bool{}
	for _, id := range selected {
		inScope[id] = true
	}
	filtered := len(r.cfg.Users) > 0

	if err := r.mapIDs(ctx, selected, shares, cals, books, inScope); err != nil {
		return err
	}

	r.listNotMigrated(cals, books, subs, shares, skipped, inScope, filtered)

	for _, login := range selected {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := r.migrateUser(ctx, login, cals, books, tokens); err != nil {
			return err
		}
	}
	return r.migrateShares(ctx, shares, cals, books, inScope)
}

// selectUsers returns the classic ids the run covers, sorted. Disabled
// accounts are listed in the report and left out.
func (r *runner) selectUsers() ([]string, error) {
	var want []string
	if len(r.cfg.Users) == 0 {
		for id := range r.users {
			want = append(want, id)
		}
	} else {
		var unknown []string
		for _, id := range r.cfg.Users {
			if _, ok := r.users[id]; !ok {
				unknown = append(unknown, id)
				continue
			}
			want = append(want, id)
		}
		if len(unknown) > 0 {
			return nil, fmt.Errorf("migrate: not a user of the %s installation: %s", r.name(), strings.Join(unknown, ", "))
		}
	}
	slices.Sort(want)
	want = slices.Compact(want)
	var out []string
	for _, id := range want {
		if !r.users[id].Enabled {
			r.report.User(id).Skip("the account is disabled")
			continue
		}
		out = append(out, id)
	}
	return out, nil
}

// mapIDs maps the users in scope and the recipients of their shares. The
// groups a user was in are not mapped: their membership is not imported.
func (r *runner) mapIDs(ctx context.Context, selected []string, shares []source.Share, cals []source.Calendar, books []source.AddressBook, inScope map[string]bool) error {
	userIDs := map[string]bool{}
	groupIDs := map[string]bool{}
	for _, id := range selected {
		userIDs[id] = true
	}
	for _, s := range shares {
		if s.Public || !inScope[ownerOf(s, cals, books)] {
			continue
		}
		switch s.Target.Kind {
		case source.PrincipalUser:
			userIDs[s.Target.Name] = true
		case source.PrincipalGroup:
			groupIDs[s.Target.Name] = true
		}
	}
	res, err := r.cfg.Mapper.Map(ctx, sortedKeys(userIDs), sortedKeys(groupIDs))
	if err != nil {
		return fmt.Errorf("migrate: map users and groups: %w", err)
	}
	r.ids = res
	r.report.GroupsByName = res.GroupsByName
	for _, u := range res.Unmapped {
		r.report.Unmapped = append(r.report.Unmapped, UnmappedID{Kind: string(u.Kind), ID: u.ID, Reason: string(u.Reason)})
	}
	r.byMail = map[string]bool{}
	for _, id := range res.UsersByMail {
		r.byMail[id] = true
	}
	r.dropCollisions()
	if err := r.dropMigratedElsewhere(ctx); err != nil {
		return err
	}
	for _, id := range res.UsersByMail {
		if _, ok := r.ids.Users[id]; ok {
			r.report.UsersByMail = append(r.report.UsersByMail, id)
		} else {
			delete(r.byMail, id)
		}
	}
	return nil
}

// dropCollisions unmaps the users that map to the same oCIS id as another
// user, whether through the CSV file, the login or the e-mail address. They
// would share one principal, and with it each other's data and shares. If
// exactly one of them was found by the CSV file or the login, that one keeps
// the oCIS user and those found by e-mail address are left out, since anyone
// can set an address. Otherwise none of them is migrated. The report says
// why.
func (r *runner) dropCollisions() {
	byOCIS := map[string][]string{}
	for id, to := range r.ids.Users {
		byOCIS[to] = append(byOCIS[to], id)
	}
	r.dropped = map[string]string{}
	drop := func(id, reason string) {
		r.dropped[id] = reason
		delete(r.ids.Users, id)
		r.report.Unmapped = append(r.report.Unmapped, UnmappedID{Kind: string(idmap.User), ID: id, Reason: reason})
	}
	for _, ids := range byOCIS {
		if len(ids) < 2 {
			continue
		}
		slices.Sort(ids)
		var keepers []string
		for _, id := range ids {
			if !r.byMail[id] {
				keepers = append(keepers, id)
			}
		}
		for _, id := range ids {
			switch {
			case len(keepers) == 1 && id == keepers[0]:
			case len(keepers) == 1:
				drop(id, "the e-mail address leads to the oCIS user of "+keepers[0]+"; "+remedy)
			default:
				others := slices.DeleteFunc(slices.Clone(ids), func(o string) bool { return o == id })
				drop(id, "maps to the same oCIS user as "+strings.Join(others, ", ")+"; give each the right oCIS id in a --users file")
			}
		}
	}
	r.sortUnmapped()
}

// dropMigratedElsewhere unmaps the users, owners and share recipients alike,
// whose oCIS user has a principal that an earlier run gave the data of
// another user of this source. Their data and the shares to them would reach
// that other user. A recipient without a principal yet stays mapped.
func (r *runner) dropMigratedElsewhere(ctx context.Context) error {
	owners := map[string]string{}
	for _, p := range r.cfg.Registry.ListPrincipals(ctx) {
		// The first one wins, as in principalOf.
		if id, err := r.cfg.Registry.Identity(p.Owner); err == nil && id.OCISID != "" && owners[id.OCISID] == "" {
			owners[id.OCISID] = p.Owner
		}
	}
	for _, id := range slices.Sorted(maps.Keys(r.ids.Users)) {
		ocisID := r.ids.Users[id]
		owner := OwnerPrefix + ocisID
		if _, err := r.cfg.Registry.Get(owner); err != nil {
			owner = owners[ocisID]
		}
		if owner == "" {
			continue
		}
		reason, err := r.migratedElsewhere(owner, id)
		if err != nil {
			return fmt.Errorf("migrate: user %s: %w", id, err)
		}
		if reason != "" {
			r.dropped[id] = reason
			delete(r.ids.Users, id)
			r.report.Unmapped = append(r.report.Unmapped, UnmappedID{Kind: string(idmap.User), ID: id, Reason: reason})
		}
	}
	r.sortUnmapped()
	return nil
}

// sortUnmapped puts the unmapped ids in the mapper's order: users first,
// each kind by id.
func (r *runner) sortUnmapped() {
	slices.SortStableFunc(r.report.Unmapped, func(a, b UnmappedID) int {
		return cmp.Or(cmp.Compare(kindOrder(a.Kind), kindOrder(b.Kind)), cmp.Compare(a.ID, b.ID))
	})
}

// remedy ends the reason of a user left out for want of a reliable mapping.
const remedy = "give the right oCIS id in a --users file"

func kindOrder(kind string) int {
	if kind == string(idmap.User) {
		return 0
	}
	return 1
}

// name is the source's name for the report.
func (r *runner) name() string { return r.cfg.Source.Name() }

// sourceKey names the source in the principal's record of migrations, see
// principals.Registry.RecordMigration: "classic", "nextcloud", "radicale".
func (r *runner) sourceKey() string { return strings.ToLower(r.name()) }

// upperFirst starts s with a capital letter.
func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// ownerOf returns the classic user id that owns the resource a share points
// at, or "" if it is not a user's.
func ownerOf(s source.Share, cals []source.Calendar, books []source.AddressBook) string {
	var p source.Principal
	found := false
	switch s.Kind {
	case source.ResourceCalendar:
		for _, c := range cals {
			if c.ID == s.ResourceID {
				p, found = c.Owner, true
			}
		}
	case source.ResourceAddressBook:
		for _, b := range books {
			if b.ID == s.ResourceID {
				p, found = b.Owner, true
			}
		}
	}
	if !found || p.Kind != source.PrincipalUser {
		return ""
	}
	return p.Name
}
