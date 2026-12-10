package migrate

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
	"github.com/owncloud/ocis-groupware/internal/sharing"
)

// listNotMigrated records what is left behind on purpose. Data that belongs
// to a user is listed when the user is in scope; what belongs to the system
// or to a group is listed only on a run for everyone. The source's own
// entries name their owner without saying what kind of principal it is, so
// on a run for some users they are listed only when the owner is one of
// those users.
func (r *runner) listNotMigrated(cals []source.Calendar, books []source.AddressBook, subs []source.Subscription,
	shares []source.Share, skipped []source.Skipped, inScope map[string]bool, filtered bool) {
	add := func(n NotMigrated) { r.report.NotMigrated = append(r.report.NotMigrated, n) }
	relevant := func(p source.Principal) bool {
		if p.Kind == source.PrincipalUser {
			return inScope[p.Name]
		}
		return !filtered
	}
	for _, c := range cals {
		switch {
		case !relevant(c.Owner):
		case c.URI == birthdayCalendar:
			add(NotMigrated{What: "birthday calendar", Owner: c.Owner.Name, Name: c.URI, Detail: r.name() + " generates it from the birthdays on contacts"})
		case c.Owner.Kind != source.PrincipalUser:
			add(NotMigrated{What: "calendar of a " + string(c.Owner.Kind), Owner: c.Owner.Name, Name: c.URI, Detail: "only users own data here"})
		case !r.knownUser(c.Owner.Name):
			add(NotMigrated{What: "calendar", Owner: c.Owner.Name, Name: c.URI, Detail: "the owner is not an account of the " + r.name() + " installation"})
		}
	}
	for _, b := range books {
		switch {
		case !relevant(b.Owner):
		case b.Owner.Kind == source.PrincipalSystem:
			add(NotMigrated{What: "system address book", Name: b.URI, Detail: r.name() + " generates it from the list of users"})
		case b.Owner.Kind != source.PrincipalUser:
			add(NotMigrated{What: "address book of a " + string(b.Owner.Kind), Owner: b.Owner.Name, Name: b.URI, Detail: "only users own data here"})
		case !r.knownUser(b.Owner.Name):
			add(NotMigrated{What: "address book", Owner: b.Owner.Name, Name: b.URI, Detail: "the owner is not an account of the " + r.name() + " installation"})
		}
	}
	for _, s := range subs {
		if relevant(s.Owner) {
			name := s.DisplayName
			if name == "" {
				name = s.URI
			}
			add(NotMigrated{What: "subscription", Owner: s.Owner.Name, Name: name, Detail: s.Source})
		}
	}
	for _, s := range shares {
		if !s.Public {
			continue
		}
		name, owner, ok := resourceName(s, cals, books)
		if !ok || !relevant(owner) {
			continue
		}
		if s.Federated {
			add(NotMigrated{What: "federated share", Owner: owner.Name, Name: name, Detail: "the recipient is a user of another server, which the service cannot share with"})
			continue
		}
		add(NotMigrated{What: "public link", Owner: owner.Name, Name: name, Detail: "recreate it in the new service if it is still needed"})
	}
	for _, s := range skipped {
		// An entry without an owner concerns the whole installation and
		// so every selected user.
		if filtered && s.Owner != "" && !inScope[s.Owner] {
			continue
		}
		add(NotMigrated{What: s.What, Owner: s.Owner, Name: s.Name, Detail: s.Detail})
	}
}

func (r *runner) knownUser(id string) bool { _, ok := r.users[id]; return ok }

func resourceName(s source.Share, cals []source.Calendar, books []source.AddressBook) (string, source.Principal, bool) {
	switch s.Kind {
	case source.ResourceCalendar:
		for _, c := range cals {
			if c.ID == s.ResourceID {
				return c.URI, c.Owner, true
			}
		}
	case source.ResourceAddressBook:
		for _, b := range books {
			if b.ID == s.ResourceID {
				return b.URI, b.Owner, true
			}
		}
	}
	return "", source.Principal{}, false
}

// migrateShares writes the shares of the collections that were copied. A
// share is added to what the collection has: members that someone gave
// access since an earlier run stay.
func (r *runner) migrateShares(ctx context.Context, shares []source.Share, cals []source.Calendar, books []source.AddressBook, inScope map[string]bool) error {
	for _, s := range shares {
		if s.Public {
			continue
		}
		name, owner, ok := resourceName(s, cals, books)
		if !ok || owner.Kind != source.PrincipalUser || !inScope[owner.Name] {
			continue
		}
		rep := ShareReport{Owner: owner.Name, Kind: string(s.Kind), Collection: name, Access: string(s.Access)}
		var tg target
		var have bool
		if s.Kind == source.ResourceCalendar {
			tg, have = r.cals[s.ResourceID]
		} else {
			tg, have = r.books[s.ResourceID]
		}

		var member sharing.Member
		switch s.Target.Kind {
		case source.PrincipalUser:
			rep.Grantee = "user " + s.Target.Name
			member.Type = sharing.User
			member.ID, member.Name = r.ids.Users[s.Target.Name], s.Target.Name
			if u, ok := r.users[s.Target.Name]; ok && u.DisplayName != "" {
				member.Name = u.DisplayName
			}
		case source.PrincipalGroup:
			rep.Grantee = "group " + s.Target.Name
			member.Type = sharing.Group
			member.ID, member.Name = r.ids.Groups[s.Target.Name], s.Target.Name
		default:
			rep.Grantee = string(s.Target.Kind) + " " + s.Target.Name
			rep.Status, rep.Reason = StatusSkipped, "only users and groups can receive a share"
			r.report.Shares = append(r.report.Shares, rep)
			continue
		}
		member.Access = sharing.Read
		if s.Access == source.ReadWrite {
			member.Access = sharing.ReadWrite
		}

		switch {
		case !have:
			rep.Status, rep.Reason = StatusSkipped, "the collection was not migrated"
		case member.ID == "":
			rep.Status, rep.Reason = StatusSkipped, "the recipient has no oCIS counterpart"
		default:
			if err := r.grant(ctx, tg, member, &rep); err != nil {
				return err
			}
		}
		r.report.Shares = append(r.report.Shares, rep)
		if member.Type == sharing.Group && rep.Status != StatusSkipped && rep.Status != StatusFailed {
			r.reportExcluded(owner.Name, name, s)
		}
	}
	return nil
}

// reportExcluded names the members who had removed a group share for
// themselves. The service shares with a group as a whole, so they get the
// collection again.
func (r *runner) reportExcluded(owner, collection string, s source.Share) {
	for _, m := range s.ExcludedMembers {
		r.report.NotMigrated = append(r.report.NotMigrated, NotMigrated{
			What: "group share removed by a member", Owner: owner, Name: collection,
			Detail: m + " had removed the share to group " + s.Target.Name + " for themselves; the service shares it with the whole group",
		})
	}
}

func (r *runner) grant(ctx context.Context, tg target, m sharing.Member, rep *ShareReport) error {
	status := StatusCreated
	if i := slices.IndexFunc(r.cfg.Shares.Members(tg.ref), func(x sharing.Member) bool { return x.Type == m.Type && x.ID == m.ID }); i >= 0 {
		if r.cfg.Shares.Members(tg.ref)[i].Access == m.Access {
			rep.Status = StatusExisting
			return nil
		}
		status = StatusUpdated
	}
	if r.cfg.DryRun {
		rep.Status = status
		return nil
	}
	err := r.cfg.Shares.Grant(ctx, tg.ref, tg.id, m)
	switch {
	case err == nil:
		rep.Status = status
	case errors.Is(err, sharing.ErrSelfShare):
		rep.Status, rep.Reason = StatusSkipped, "the recipient is the owner"
	case errors.Is(err, sharing.ErrInvalidMember), errors.Is(err, sharing.ErrTooManyMembers):
		rep.Status, rep.Reason = StatusFailed, err.Error()
	default:
		return fmt.Errorf("migrate: share %s/%s: %w", tg.ref.Owner, tg.ref.Name, err)
	}
	return nil
}
