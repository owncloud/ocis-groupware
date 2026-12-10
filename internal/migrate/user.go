package migrate

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/LukasHirt/groupkit/ical"
	"github.com/LukasHirt/groupkit/store"
	"github.com/LukasHirt/groupkit/vcard"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
	"github.com/owncloud/ocis-groupware/internal/principals"
)

// maxProblems caps the problems listed for one collection. The counts stay
// exact.
const maxProblems = 20

// birthdayCalendar is the URI of the calendar the source generates from the
// birthdays on contacts.
const birthdayCalendar = "contact_birthdays"

func (r *runner) migrateUser(ctx context.Context, login string, cals []source.Calendar, books []source.AddressBook, tokens []source.AppToken) error {
	rep := r.report.User(login)
	if reason, ok := r.dropped[login]; ok {
		rep.Skip(reason)
		return nil
	}
	ocisID, ok := r.ids.Users[login]
	if !ok {
		rep.Skip("no oCIS user for this login, its data is not migrated")
		return nil
	}
	rep.OCISID = ocisID
	owner, created, reason, err := r.principalFor(ctx, r.users[login], ocisID)
	if err != nil {
		return fmt.Errorf("migrate: user %s: %w", login, err)
	}
	if reason != "" {
		rep.Skip(reason)
		return nil
	}
	if !r.cfg.DryRun {
		if err := r.cfg.Registry.RecordMigration(ctx, owner, r.sourceKey(), login); err != nil {
			return fmt.Errorf("migrate: user %s: %w", login, err)
		}
	}
	rep.Owner = owner
	r.owners[login] = owner
	rep.Status = StatusExisting
	if created {
		rep.Status = StatusCreated
	}

	for _, c := range cals {
		if c.Owner.Kind != source.PrincipalUser || c.Owner.Name != login || c.URI == birthdayCalendar {
			continue
		}
		if taskList(c) {
			if err := r.reportTaskList(ctx, c); err != nil {
				return err
			}
			continue
		}
		props := store.Props{
			DisplayName: c.DisplayName, Description: c.Description, Color: c.Color,
			Order: int(c.Order), Timezone: c.Timezone,
			// The service holds events only.
			Components: []string{"VEVENT"},
		}
		ref := store.CollectionRef{Owner: owner, Kind: store.KindCalendar, Name: c.URI}
		cr, tg, err := r.copyCollection(ctx, ref, props, func(yield func(string, []byte) error) error {
			return r.cfg.Source.CalendarObjects(ctx, c.ID, func(o source.Object) error { return yield(o.URI, o.Data) })
		}, func(data []byte) (string, string, error) {
			info, err := ical.Validate(data, []string{"VEVENT"})
			if errors.Is(err, ical.ErrUnsupportedComponent) {
				return "", "not an event", nil
			}
			return info.UID, "", err
		})
		if err != nil {
			return err
		}
		rep.Calendars = append(rep.Calendars, cr)
		if cr.Status != StatusFailed {
			r.cals[c.ID] = tg
		}
	}
	for _, b := range books {
		if b.Owner.Kind != source.PrincipalUser || b.Owner.Name != login {
			continue
		}
		props := store.Props{DisplayName: b.DisplayName, Description: b.Description}
		ref := store.CollectionRef{Owner: owner, Kind: store.KindAddressBook, Name: b.URI}
		cr, tg, err := r.copyCollection(ctx, ref, props, func(yield func(string, []byte) error) error {
			return r.cfg.Source.Cards(ctx, b.ID, func(c source.Card) error { return yield(c.URI, c.Data) })
		}, func(data []byte) (string, string, error) {
			uid, err := vcard.Validate(data)
			return uid, "", err
		})
		if err != nil {
			return err
		}
		rep.AddressBooks = append(rep.AddressBooks, cr)
		if cr.Status != StatusFailed {
			r.books[b.ID] = tg
		}
	}
	if r.byMail[login] {
		// Anyone can give their Nextcloud account the address of someone
		// else, so the tokens could sign in as another person. The report
		// lists the user, and their devices need a new app password.
		return nil
	}
	return r.importTokens(ctx, login, owner, tokens)
}

// taskList says whether the calendar can hold no events, such as a list of
// tasks. A calendar that names no components takes events.
func taskList(c source.Calendar) bool {
	return len(c.Components) > 0 && !slices.Contains(c.Components, "VEVENT")
}

// reportTaskList lists a calendar without events as not migrated, with the
// number of its objects. It is not created: a later run keeps the metadata
// of a calendar that exists, so an events calendar made from it now would
// never take its tasks once the service supports them.
func (r *runner) reportTaskList(ctx context.Context, c source.Calendar) error {
	n := 0
	if err := r.cfg.Source.CalendarObjects(ctx, c.ID, func(source.Object) error { n++; return nil }); err != nil {
		return fmt.Errorf("migrate: %s/%s: %w", c.Owner.Name, c.URI, err)
	}
	count := fmt.Sprintf("%d tasks", n)
	if n == 1 {
		count = "1 task"
	}
	r.report.NotMigrated = append(r.report.NotMigrated, NotMigrated{What: "task list", Owner: c.Owner.Name, Name: c.URI,
		Detail: count + "; the service does not support tasks yet"})
	return nil
}

// principalFor finds or creates the principal the user's data goes to. A
// user who signed in to the service already is found by oCIS id, so the data
// lands next to what they have. reason is set, and nothing is done, when the
// user cannot be migrated, such as when an earlier run brought another user
// of the same source to the principal.
func (r *runner) principalFor(ctx context.Context, u source.User, ocisID string) (owner string, created bool, reason string, err error) {
	reg := r.cfg.Registry
	candidate := OwnerPrefix + ocisID
	// The principal gets no groups. A membership in the source, mapped by name, is
	// not evidence that the user is in the oCIS group; the first sign-in
	// brings the real ones.
	found := r.principalOf(ctx, ocisID)
	if found != "" {
		p, err := reg.Get(found)
		if err != nil {
			return "", false, "", err
		}
		if p.Disabled {
			return "", false, "the user is disabled in the service", nil
		}
		// mapIDs left out users whose principal holds another user's data;
		// this is the same check, kept next to the write it protects.
		if reason, err := r.migratedElsewhere(found, u.ID); err != nil || reason != "" {
			return "", false, reason, err
		}
		return found, false, "", nil
	}
	if holder, ok := reg.LookupUsername(u.ID); ok {
		return "", false, fmt.Sprintf("the name %q belongs to another user of the service (owner %s)", u.ID, holder), nil
	}
	if r.cfg.DryRun {
		return candidate, true, "", nil
	}
	name := u.DisplayName
	if name == "" {
		name = u.ID
	}
	_, created, err = reg.Import(ctx, candidate, u.ID, name, principals.Identity{OCISID: ocisID, At: r.cfg.Now()})
	switch {
	case errors.Is(err, principals.ErrUsernameTaken):
		return "", false, err.Error(), nil
	case err != nil:
		return "", false, "", err
	}
	return candidate, created, "", nil
}

// principalOf returns the owner of the principal of the oCIS user, or "" if
// the service has none yet. A user who signed in has their own owner, found
// by the oCIS id of the identity snapshot.
func (r *runner) principalOf(ctx context.Context, ocisID string) string {
	reg := r.cfg.Registry
	if _, err := reg.Get(OwnerPrefix + ocisID); err == nil {
		return OwnerPrefix + ocisID
	}
	for _, p := range reg.ListPrincipals(ctx) {
		if id, err := reg.Identity(p.Owner); err == nil && id.OCISID == ocisID {
			return p.Owner
		}
	}
	return ""
}

// migratedElsewhere returns the reason to leave login out when the principal
// holds the data of another user of this source. A run for some users does
// not see the users of earlier runs, so the principal records whose data it
// got, see principals.Registry.RecordMigration.
func (r *runner) migratedElsewhere(owner, login string) (string, error) {
	from, err := r.cfg.Registry.MigratedFrom(owner, r.sourceKey())
	if err != nil || from == "" || from == login {
		return "", err
	}
	return fmt.Sprintf("the oCIS user was migrated from %s user %s already", r.name(), from), nil
}

// copyCollection creates the collection if it is missing and copies the
// objects that are not there yet. read yields the source objects and check
// validates one the way the DAV engine does: it returns the UID, a reason to
// skip the object, or an error for an object that is not valid.
func (r *runner) copyCollection(ctx context.Context, ref store.CollectionRef, props store.Props,
	read func(yield func(name string, data []byte) error) error,
	check func(data []byte) (uid, skip string, err error)) (CollectionReport, target, error) {

	rep := CollectionReport{Name: ref.Name, DisplayName: props.DisplayName}
	have := map[string]string{}
	coll, err := r.cfg.Store.GetCollection(ctx, ref)
	switch {
	case err == nil:
		rep.Status = StatusExisting
		objs, err := r.cfg.Store.ListObjects(ctx, ref, store.ListOptions{})
		if err != nil {
			return rep, target{}, fmt.Errorf("migrate: list %s/%s: %w", ref.Owner, ref.Name, err)
		}
		for _, o := range objs {
			have[o.Name] = o.ETag
		}
	case errors.Is(err, store.ErrNotFound):
		rep.Status = StatusCreated
		if !r.cfg.DryRun {
			coll, err = r.cfg.Store.CreateCollection(ctx, ref, props)
			if err != nil {
				if errors.Is(err, store.ErrInvalidName) {
					rep.Status, rep.Reason = StatusFailed, err.Error()
					return rep, target{}, nil
				}
				return rep, target{}, fmt.Errorf("migrate: create %s/%s: %w", ref.Owner, ref.Name, err)
			}
		}
	default:
		return rep, target{}, fmt.Errorf("migrate: look up %s/%s: %w", ref.Owner, ref.Name, err)
	}

	problem := func(name, why string) {
		if len(rep.Problems) < maxProblems {
			rep.Problems = append(rep.Problems, fmt.Sprintf("%s: %s", name, why))
		} else if len(rep.Problems) == maxProblems {
			rep.Problems = append(rep.Problems, "more problems are not listed")
		}
	}
	err = read(func(name string, data []byte) error {
		etag := store.ETag(data)
		if old, ok := have[name]; ok {
			if old == etag {
				rep.Objects.Unchanged++
			} else {
				rep.Objects.Different++
			}
			return nil
		}
		uid, skip, err := check(data)
		switch {
		case err != nil:
			rep.Objects.Failed++
			problem(name, err.Error())
			return nil
		case skip != "":
			rep.Objects.Skipped++
			problem(name, skip)
			return nil
		}
		if r.cfg.DryRun {
			rep.Objects.Added++
			return nil
		}
		_, err = r.cfg.Store.PutObject(ctx, ref, name, data, store.PutOptions{IfNoneMatch: true, UID: uid})
		var conflict *store.ConflictError
		if errors.As(err, &conflict) {
			// Two objects with one UID: keep both, the second without an
			// entry in the UID index.
			problem(name, fmt.Sprintf("uid %q is also used by %q; copied anyway", uid, conflict.Name))
			_, err = r.cfg.Store.PutObject(ctx, ref, name, data, store.PutOptions{IfNoneMatch: true})
		}
		switch {
		case err == nil:
			rep.Objects.Added++
		case errors.Is(err, store.ErrInvalidName), errors.Is(err, store.ErrExists):
			rep.Objects.Failed++
			problem(name, err.Error())
		default:
			return fmt.Errorf("write %s/%s/%s: %w", ref.Owner, ref.Name, name, err)
		}
		return nil
	})
	if err != nil {
		return rep, target{}, fmt.Errorf("migrate: %s/%s: %w", ref.Owner, ref.Name, err)
	}
	return rep, target{ref: ref, id: coll.ID}, nil
}

// importTokens hands the user's app tokens to the registry. An earlier
// run's token is found by its digest while it was never used, and by name
// once it was, because a token that signed in no longer has the digest it
// was imported with. Names can repeat, so they are counted. An unused token
// with another digest is another installation's and is not matched by name.
func (r *runner) importTokens(ctx context.Context, login, owner string, tokens []source.AppToken) error {
	rep := &r.report.User(login).Tokens
	existing, err := r.cfg.Registry.ListAppPasswords(owner)
	if err != nil && !errors.Is(err, principals.ErrNotFound) {
		return fmt.Errorf("migrate: list app passwords of %s: %w", login, err)
	}
	unused, err := r.cfg.Registry.UnusedLegacyTokens(owner)
	if err != nil && !errors.Is(err, principals.ErrNotFound) {
		return fmt.Errorf("migrate: list app tokens of %s: %w", login, err)
	}
	byDigest := map[string]int{}
	legacy := map[string]bool{}
	for _, lt := range unused {
		byDigest[lt.Digest]++
		legacy[lt.ID] = true
	}
	byName := map[string]int{}
	for _, ap := range existing {
		if !legacy[ap.ID] {
			byName[ap.Name]++
		}
	}
	r.warnOtherSourceTokens(login, owner, tokens, unused)

	for _, t := range tokens {
		if t.User != login {
			continue
		}
		name := appPasswordName(t.Name)
		if name == "" {
			name = upperFirst(r.name()) + " app token"
		}
		if d := strings.ToLower(t.Digest); byDigest[d] > 0 {
			byDigest[d]--
			rep.Existing++
			continue
		}
		// The registry holds the name as this run makes it, so an earlier
		// run's token is found under the same name.
		if byName[name] > 0 {
			byName[name]--
			rep.Existing++
			continue
		}
		if r.cfg.DryRun {
			rep.Imported++
			continue
		}
		_, err := r.cfg.Registry.ImportLegacyToken(ctx, owner, name, t.Digest, t.LastActivity)
		switch {
		case err == nil:
			rep.Imported++
		case errors.Is(err, principals.ErrInvalidLegacyToken), errors.Is(err, principals.ErrInvalidAppPasswordName),
			errors.Is(err, principals.ErrTooManyAppPasswords):
			rep.Failed++
			rep.Problems = append(rep.Problems, fmt.Sprintf("%s: %v", name, err))
		default:
			return fmt.Errorf("migrate: import app token of %s: %w", login, err)
		}
	}
	if rep.Imported > 0 && !r.cfg.LegacyTokensEnabled {
		r.report.warn("app tokens were imported but GROUPWARE_LEGACY_TOKEN_SECRET is not set; they will not sign in until the service is started with the instance secret of the %s installation", r.name())
	}
	return nil
}

// warnOtherSourceTokens warns when the user has tokens in this source and the
// principal holds imported tokens that never signed in and are not this
// source's, such as those of a classic run before a Nextcloud run. Those
// still need the secret of their own installation, and the service checks
// with one secret only. A token that signed in once needs no secret, so it
// does not count; a rerun finds its own tokens by digest.
func (r *runner) warnOtherSourceTokens(login, owner string, tokens []source.AppToken, unused []principals.LegacyToken) {
	ours := map[string]bool{}
	for _, t := range tokens {
		if t.User == login {
			ours[strings.ToLower(t.Digest)] = true
		}
	}
	if len(ours) == 0 {
		return
	}
	for _, lt := range unused {
		if !ours[lt.Digest] {
			r.report.warn("user %s (owner %s) already has app tokens imported from another installation that were never used; "+
				"only one GROUPWARE_LEGACY_TOKEN_SECRET can be set, so either those or the %s tokens will not sign in", login, owner, r.name())
			return
		}
	}
}

// appPasswordName makes a source token name fit for an app password: control
// and format characters become spaces, and a name longer than the registry
// takes is cut on a character boundary and ends in "…". Nextcloud names a
// login-flow token after the browser's User-Agent, which is often longer.
func appPasswordName(name string) string {
	name = strings.ToValidUTF8(name, "\uFFFD")
	name = strings.Map(func(c rune) rune {
		if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) {
			return ' '
		}
		return c
	}, name)
	name = strings.TrimSpace(name)
	if len(name) <= principals.MaxAppPasswordName {
		return name
	}
	const ellipsis = "…"
	cut := principals.MaxAppPasswordName - len(ellipsis)
	for cut > 0 && !utf8.RuneStart(name[cut]) {
		cut--
	}
	return strings.TrimRightFunc(name[:cut], unicode.IsSpace) + ellipsis
}
