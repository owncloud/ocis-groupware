// Package colleagues builds the shared colleague address book from the user
// directory and keeps a store collection in step with it.
package colleagues

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/LukasHirt/groupkit/store"
)

const (
	// Owner is the reserved store owner of the colleague book.
	Owner = "groupware:colleagues"
	// CollectionName is the name the book has in the store.
	CollectionName = "colleagues"
	// PresentedName is the collection name every caller sees.
	PresentedName = "shared-colleagues"
	// DisplayName is the name clients show for the book.
	DisplayName = "Colleagues"
)

// Book is the colleague address book as callers see it. All reads of the
// stored book go through it, and through its visible function: nothing else
// reads the book's storage on a caller's behalf.
type Book struct {
	inner   store.Store
	enabled bool
	// visible says whether the caller may see the person's card. personID is
	// the card's name without ".vcf".
	visible func(caller, personID string) bool
}

// bookOption configures a Book. It is unexported so that only tests can
// change what is visible.
type bookOption func(*Book)

func withVisible(f func(caller, personID string) bool) bookOption {
	return func(b *Book) { b.visible = f }
}

// NewBook returns the book kept in inner, the store the Syncer writes to. A
// disabled book is absent for every caller. Every card is visible to every
// caller.
func NewBook(inner store.Store, enabled bool, opts ...bookOption) *Book {
	b := &Book{inner: inner, enabled: enabled, visible: func(string, string) bool { return true }}
	for _, o := range opts {
		o(b)
	}
	return b
}

var storedRef = store.CollectionRef{Owner: Owner, Kind: store.KindAddressBook, Name: CollectionName}

func (b *Book) shown(caller, objectName string) bool {
	return b.visible(caller, strings.TrimSuffix(objectName, ".vcf"))
}

func (b *Book) check() error {
	if !b.enabled {
		return fmt.Errorf("%w: the colleague book is switched off", store.ErrNotFound)
	}
	return nil
}

// Collection returns the book as the caller sees it. It returns false when
// the book is switched off or has not been synced yet.
func (b *Book) Collection(ctx context.Context, caller string) (store.Collection, bool, error) {
	if !b.enabled {
		return store.Collection{}, false, nil
	}
	c, err := b.inner.GetCollection(ctx, storedRef)
	if errors.Is(err, store.ErrNotFound) {
		return store.Collection{}, false, nil
	}
	if err != nil {
		return store.Collection{}, false, err
	}
	return store.Collection{
		Ref:      store.CollectionRef{Owner: caller, Kind: store.KindAddressBook, Name: PresentedName},
		ID:       c.ID,
		Props:    store.Props{DisplayName: DisplayName},
		Revision: c.Revision,
		Created:  c.Created,
		Access:   store.AccessRead,
	}, true, nil
}

// ListObjects lists the cards the caller may see.
func (b *Book) ListObjects(ctx context.Context, caller string, opts store.ListOptions) ([]store.Object, error) {
	if err := b.check(); err != nil {
		return nil, err
	}
	objs, err := b.inner.ListObjects(ctx, storedRef, opts)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(objs, func(o store.Object) bool { return !b.shown(caller, o.Name) }), nil
}

// GetObject returns a card, or store.ErrNotFound when the caller may not see it.
func (b *Book) GetObject(ctx context.Context, caller, name string) (store.Object, error) {
	if err := b.check(); err != nil {
		return store.Object{}, err
	}
	if !b.shown(caller, name) {
		return store.Object{}, fmt.Errorf("%w: %s", store.ErrNotFound, name)
	}
	return b.inner.GetObject(ctx, storedRef, name)
}

// Changes lists what changed in the cards the caller may see. A token from
// beyond the book's revision gets the store's own answer,
// store.ErrChangesUnavailable, which clients take as a request to resync.
func (b *Book) Changes(ctx context.Context, caller string, since uint64) (store.Changes, error) {
	if err := b.check(); err != nil {
		return store.Changes{}, err
	}
	ch, err := b.inner.Changes(ctx, storedRef, since)
	if err != nil {
		return store.Changes{}, err
	}
	ch.Changes = slices.DeleteFunc(ch.Changes, func(c store.Change) bool { return !b.shown(caller, c.Name) })
	return ch, nil
}
