package principals

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/LukasHirt/groupkit/store"
)

// ErrUsernameTaken means another principal holds the username that an
// import asked for.
var ErrUsernameTaken = errors.New("principals: username is taken by another principal")

// Import creates a principal for a user who has not signed in yet: it has an
// owner, a username and the oCIS identity, and no subject. The first bearer
// sign-in of the user binds the subject, see Bind. Until then the user can
// sign in with an app password through the username.
//
// The default collections are not created, because the imported data is
// expected to bring its own. If the owner exists already, Import returns it
// and changes nothing, so a repeated import is harmless. A username held by
// another principal is not taken over: Import returns ErrUsernameTaken.
// The identity must carry an oCIS id, since Bind finds the principal by it.
func (r *Registry) Import(ctx context.Context, owner, username, displayName string, id Identity) (Principal, bool, error) {
	if err := ctx.Err(); err != nil {
		return Principal{}, false, err
	}
	if err := store.ValidateOwner(owner); err != nil {
		return Principal{}, false, fmt.Errorf("principals: invalid owner: %w", err)
	}
	if err := store.ValidateName(username); err != nil {
		return Principal{}, false, fmt.Errorf("principals: invalid username: %w", err)
	}
	if id.OCISID == "" {
		return Principal{}, false, errors.New("principals: an imported principal needs an oCIS id")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if rec, ok := r.principals[owner]; ok {
		return rec.principal(), false, nil
	}
	if holder, ok := r.byUsername[username]; ok && holder != owner {
		return Principal{}, false, fmt.Errorf("%w: %q belongs to owner %q", ErrUsernameTaken, username, holder)
	}
	now := r.now().UTC()
	rec := record{
		Owner: owner, Username: username, DisplayName: displayName,
		CreatedAt: now, UpdatedAt: now, DefaultsCreated: true,
		OCISID: id.OCISID, Groups: slices.Clone(id.Groups), IdentityAt: id.At.UTC(),
	}
	if err := r.writeRecord(rec); err != nil {
		return Principal{}, false, err
	}
	r.principals[owner] = rec
	r.byUsername[username] = owner
	return rec.principal(), true, nil
}

// ErrMigratedFromOther means the principal already holds the data of another
// user of the same source installation.
var ErrMigratedFromOther = errors.New("principals: the principal was migrated from another user of that source")

// MigratedFrom returns the user of the source whose data was migrated to the
// principal, or "" if none was recorded. It returns ErrNotFound for an
// unknown owner.
func (r *Registry) MigratedFrom(owner, source string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.principals[owner]
	if !ok {
		return "", ErrNotFound
	}
	return rec.MigratedFrom[source], nil
}

// RecordMigration notes that the data of the source's user login was migrated
// to the principal. Recording the same login again changes nothing. If
// another login of that source is recorded, it returns ErrMigratedFromOther
// and writes nothing, so that two users of one installation never end up in
// one principal across runs. It returns ErrNotFound for an unknown owner.
func (r *Registry) RecordMigration(ctx context.Context, owner, source, login string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.principals[owner]
	if !ok {
		return ErrNotFound
	}
	switch have := rec.MigratedFrom[source]; have {
	case login:
		return nil
	case "":
	default:
		return fmt.Errorf("%w: %s user %q", ErrMigratedFromOther, source, have)
	}
	rec.MigratedFrom = maps.Clone(rec.MigratedFrom)
	if rec.MigratedFrom == nil {
		rec.MigratedFrom = map[string]string{}
	}
	rec.MigratedFrom[source] = login
	if err := r.writeRecord(rec); err != nil {
		return err
	}
	r.principals[owner] = rec
	return nil
}
