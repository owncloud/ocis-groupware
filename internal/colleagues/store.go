package colleagues

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/LukasHirt/groupkit/store"
)

// wrapped is a store.Store that adds the colleague book to what every
// caller sees. Like sharing.View, it treats ref.Owner as the caller.
type wrapped struct {
	store.Store
	book *Book
}

// Wrap returns inner with the book among every caller's address books,
// read-only, under the name PresentedName. Nobody can reach the book's own
// storage through it.
func Wrap(inner store.Store, book *Book) store.Store {
	return &wrapped{Store: inner, book: book}
}

func isBook(ref store.CollectionRef) bool {
	return ref.Kind == store.KindAddressBook && ref.Name == PresentedName
}

func denied(op, what string) error {
	return fmt.Errorf("%w: %s on %s", store.ErrPermission, op, what)
}

// reserved refuses the book's real owner as a caller.
func reserved(op, owner string) error {
	if owner == Owner {
		return denied(op, "the reserved colleague owner")
	}
	return nil
}

func (w *wrapped) ListCollections(ctx context.Context, owner string, kind store.Kind) ([]store.Collection, error) {
	if err := reserved("ListCollections", owner); err != nil {
		return nil, err
	}
	cols, err := w.Store.ListCollections(ctx, owner, kind)
	if err != nil || kind != store.KindAddressBook {
		return cols, err
	}
	c, ok, err := w.book.Collection(ctx, owner)
	if err != nil {
		// The user's own books still work when the colleague book cannot be read.
		slog.ErrorContext(ctx, "could not read the colleague book", "error", err)
		return cols, nil
	}
	if !ok {
		return cols, nil
	}
	cols = slices.DeleteFunc(cols, func(o store.Collection) bool { return o.Ref.Name == PresentedName })
	cols = append(cols, c)
	slices.SortFunc(cols, func(a, b store.Collection) int { return strings.Compare(a.Ref.Name, b.Ref.Name) })
	return cols, nil
}

func (w *wrapped) GetCollection(ctx context.Context, ref store.CollectionRef) (store.Collection, error) {
	if err := reserved("GetCollection", ref.Owner); err != nil {
		return store.Collection{}, err
	}
	if !isBook(ref) {
		return w.Store.GetCollection(ctx, ref)
	}
	c, ok, err := w.book.Collection(ctx, ref.Owner)
	if err != nil {
		return store.Collection{}, err
	}
	if !ok {
		return store.Collection{}, fmt.Errorf("%w: %s", store.ErrNotFound, ref.Name)
	}
	return c, nil
}

func (w *wrapped) CreateCollection(ctx context.Context, ref store.CollectionRef, props store.Props) (store.Collection, error) {
	if err := reserved("CreateCollection", ref.Owner); err != nil {
		return store.Collection{}, err
	}
	if isBook(ref) {
		return store.Collection{}, store.ErrExists
	}
	return w.Store.CreateCollection(ctx, ref, props)
}

func (w *wrapped) UpdateCollection(ctx context.Context, ref store.CollectionRef, update store.PropsUpdate) (store.Collection, error) {
	if err := reserved("UpdateCollection", ref.Owner); err != nil {
		return store.Collection{}, err
	}
	if isBook(ref) {
		return store.Collection{}, denied("UpdateCollection", "the colleague book")
	}
	return w.Store.UpdateCollection(ctx, ref, update)
}

func (w *wrapped) DeleteCollection(ctx context.Context, ref store.CollectionRef) error {
	if err := reserved("DeleteCollection", ref.Owner); err != nil {
		return err
	}
	if isBook(ref) {
		return denied("DeleteCollection", "the colleague book")
	}
	return w.Store.DeleteCollection(ctx, ref)
}

func (w *wrapped) GetObject(ctx context.Context, ref store.CollectionRef, name string) (store.Object, error) {
	if err := reserved("GetObject", ref.Owner); err != nil {
		return store.Object{}, err
	}
	if isBook(ref) {
		return w.book.GetObject(ctx, ref.Owner, name)
	}
	return w.Store.GetObject(ctx, ref, name)
}

func (w *wrapped) ListObjects(ctx context.Context, ref store.CollectionRef, opts store.ListOptions) ([]store.Object, error) {
	if err := reserved("ListObjects", ref.Owner); err != nil {
		return nil, err
	}
	if isBook(ref) {
		return w.book.ListObjects(ctx, ref.Owner, opts)
	}
	return w.Store.ListObjects(ctx, ref, opts)
}

func (w *wrapped) PutObject(ctx context.Context, ref store.CollectionRef, name string, data []byte, opts store.PutOptions) (store.Object, error) {
	if err := reserved("PutObject", ref.Owner); err != nil {
		return store.Object{}, err
	}
	if isBook(ref) {
		return store.Object{}, denied("PutObject", "the colleague book")
	}
	return w.Store.PutObject(ctx, ref, name, data, opts)
}

func (w *wrapped) DeleteObject(ctx context.Context, ref store.CollectionRef, name string, opts store.DeleteOptions) error {
	if err := reserved("DeleteObject", ref.Owner); err != nil {
		return err
	}
	if isBook(ref) {
		return denied("DeleteObject", "the colleague book")
	}
	return w.Store.DeleteObject(ctx, ref, name, opts)
}

func (w *wrapped) Changes(ctx context.Context, ref store.CollectionRef, since uint64) (store.Changes, error) {
	if err := reserved("Changes", ref.Owner); err != nil {
		return store.Changes{}, err
	}
	if isBook(ref) {
		return w.book.Changes(ctx, ref.Owner, since)
	}
	return w.Store.Changes(ctx, ref, since)
}
