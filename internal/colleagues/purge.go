package colleagues

import (
	"context"
	"errors"

	"github.com/LukasHirt/groupkit/store"
)

// Purger deletes the stored colleague book, which an administrator does after
// switching the feature off.
type Purger struct {
	st      store.Store
	enabled bool
}

// NewPurger returns a Purger for the book kept in st. enabled says whether
// the service is running the book now.
func NewPurger(st store.Store, enabled bool) *Purger { return &Purger{st: st, enabled: enabled} }

// Enabled reports whether the book is switched on.
func (p *Purger) Enabled() bool { return p.enabled }

// Purge deletes the book and returns the number of cards it held. With dryRun
// it only counts them. A book that does not exist has no cards.
func (p *Purger) Purge(ctx context.Context, dryRun bool) (int, error) {
	objs, err := p.st.ListObjects(ctx, storedRef, store.ListOptions{})
	if errors.Is(err, store.ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if dryRun {
		return len(objs), nil
	}
	if err := p.st.DeleteCollection(ctx, storedRef); err != nil && !errors.Is(err, store.ErrNotFound) {
		return 0, err
	}
	return len(objs), nil
}
