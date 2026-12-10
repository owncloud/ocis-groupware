package colleagues

import (
	"context"
	"errors"
	"testing"

	"github.com/LukasHirt/groupkit/store"
)

var (
	alice     = "alice"
	presented = store.CollectionRef{Owner: alice, Kind: store.KindAddressBook, Name: PresentedName}
	ownBook   = store.CollectionRef{Owner: alice, Kind: store.KindAddressBook, Name: "contacts"}
)

func wrappedStore(t *testing.T) (store.Store, store.Store) {
	t.Helper()
	inner := syncedStore(t)
	if _, err := inner.CreateCollection(context.Background(), ownBook, store.Props{DisplayName: "Mine"}); err != nil {
		t.Fatal(err)
	}
	return Wrap(inner, NewBook(inner, true)), inner
}

func TestListCollectionsAddsBook(t *testing.T) {
	ctx := context.Background()
	w, _ := wrappedStore(t)
	cols, err := w.ListCollections(ctx, alice, store.KindAddressBook)
	if err != nil {
		t.Fatal(err)
	}
	var book, own bool
	for _, c := range cols {
		switch c.Ref.Name {
		case PresentedName:
			book = c.Access == store.AccessRead && c.Ref.Owner == alice
		case "contacts":
			own = true
		}
	}
	if !book || !own {
		t.Fatalf("collections = %+v, want book (read) and own", cols)
	}
	for i := 1; i < len(cols); i++ {
		if cols[i-1].Ref.Name > cols[i].Ref.Name {
			t.Fatalf("not sorted: %+v", cols)
		}
	}
	cals, err := w.ListCollections(ctx, alice, store.KindCalendar)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cals {
		if c.Ref.Name == PresentedName {
			t.Fatalf("book listed among calendars: %+v", cals)
		}
	}
}

func TestBookReadsThroughWrap(t *testing.T) {
	ctx := context.Background()
	w, _ := wrappedStore(t)
	if c, err := w.GetCollection(ctx, presented); err != nil || c.Access != store.AccessRead {
		t.Fatalf("GetCollection = %+v, %v", c, err)
	}
	objs, err := w.ListObjects(ctx, presented, store.ListOptions{})
	if err != nil || len(objs) != 3 {
		t.Fatalf("ListObjects = %v, %v", names(objs), err)
	}
	if _, err := w.GetObject(ctx, presented, "u1.vcf"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Changes(ctx, presented, 0); err != nil {
		t.Fatal(err)
	}
}

func TestBookWritesRefused(t *testing.T) {
	ctx := context.Background()
	w, inner := wrappedStore(t)
	before, _ := inner.ListObjects(ctx, ref, store.ListOptions{})

	_, err := w.PutObject(ctx, presented, "u1.vcf", []byte("x"), store.PutOptions{})
	assertPerm(t, "PutObject", err)
	assertPerm(t, "DeleteObject", w.DeleteObject(ctx, presented, "u1.vcf", store.DeleteOptions{}))
	n := "x"
	_, err = w.UpdateCollection(ctx, presented, store.PropsUpdate{DisplayName: &n})
	assertPerm(t, "UpdateCollection", err)
	assertPerm(t, "DeleteCollection", w.DeleteCollection(ctx, presented))
	if _, err := w.CreateCollection(ctx, presented, store.Props{}); !errors.Is(err, store.ErrExists) {
		t.Fatalf("CreateCollection = %v, want ErrExists", err)
	}
	after, _ := inner.ListObjects(ctx, ref, store.ListOptions{})
	if len(before) != len(after) {
		t.Fatalf("book changed: %d -> %d", len(before), len(after))
	}
}

func assertPerm(t *testing.T, op string, err error) {
	t.Helper()
	if !errors.Is(err, store.ErrPermission) {
		t.Fatalf("%s = %v, want ErrPermission", op, err)
	}
}

func TestOtherRefsPassThrough(t *testing.T) {
	ctx := context.Background()
	w, inner := wrappedStore(t)
	if _, err := w.PutObject(ctx, ownBook, "a.vcf", []byte("BEGIN:VCARD\r\nEND:VCARD\r\n"), store.PutOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := inner.GetObject(ctx, ownBook, "a.vcf"); err != nil {
		t.Fatalf("write did not reach inner: %v", err)
	}
	if _, err := w.GetObject(ctx, ownBook, "a.vcf"); err != nil {
		t.Fatal(err)
	}
	if objs, err := w.ListObjects(ctx, ownBook, store.ListOptions{}); err != nil || len(objs) != 1 {
		t.Fatalf("ListObjects = %v, %v", objs, err)
	}
	if err := w.DeleteObject(ctx, ownBook, "a.vcf", store.DeleteOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.GetCollection(ctx, ownBook); err != nil {
		t.Fatal(err)
	}
}

func TestReservedOwnerNotReachableAsCaller(t *testing.T) {
	ctx := context.Background()
	w, _ := wrappedStore(t)
	for _, r := range []store.CollectionRef{ref, {Owner: Owner, Kind: store.KindAddressBook, Name: PresentedName}} {
		_, err := w.GetCollection(ctx, r)
		assertPerm(t, "GetCollection", err)
		_, err = w.CreateCollection(ctx, r, store.Props{})
		assertPerm(t, "CreateCollection", err)
		_, err = w.UpdateCollection(ctx, r, store.PropsUpdate{})
		assertPerm(t, "UpdateCollection", err)
		assertPerm(t, "DeleteCollection", w.DeleteCollection(ctx, r))
		_, err = w.GetObject(ctx, r, "u1.vcf")
		assertPerm(t, "GetObject", err)
		_, err = w.ListObjects(ctx, r, store.ListOptions{})
		assertPerm(t, "ListObjects", err)
		_, err = w.PutObject(ctx, r, "u1.vcf", nil, store.PutOptions{})
		assertPerm(t, "PutObject", err)
		assertPerm(t, "DeleteObject", w.DeleteObject(ctx, r, "u1.vcf", store.DeleteOptions{}))
		_, err = w.Changes(ctx, r, 0)
		assertPerm(t, "Changes", err)
	}
	_, err := w.ListCollections(ctx, Owner, store.KindAddressBook)
	assertPerm(t, "ListCollections", err)
}

func TestStaleSyncTokenAfterToggle(t *testing.T) {
	ctx := context.Background()
	w, inner := wrappedStore(t)
	cur, err := inner.GetCollection(ctx, ref)
	if err != nil {
		t.Fatal(err)
	}
	_, err = w.Changes(ctx, presented, cur.Revision+100)
	if !errors.Is(err, store.ErrChangesUnavailable) {
		t.Fatalf("Changes = %v, want ErrChangesUnavailable", err)
	}
	// A full resync works.
	if _, err := w.Changes(ctx, presented, 0); err != nil {
		t.Fatal(err)
	}
}

func TestPurger(t *testing.T) {
	ctx := context.Background()
	inner := syncedStore(t)
	n, err := NewPurger(inner, false).Purge(ctx, true)
	if err != nil || n == 0 {
		t.Fatalf("dry run = %d, %v, want the cards counted", n, err)
	}
	if _, err := inner.GetCollection(ctx, storedRef); err != nil {
		t.Fatalf("dry run removed the book: %v", err)
	}
	m, err := NewPurger(inner, false).Purge(ctx, false)
	if err != nil || m != n {
		t.Fatalf("purge = %d, %v, want %d", m, err, n)
	}
	if _, err := inner.GetCollection(ctx, storedRef); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("book after purge: %v, want ErrNotFound", err)
	}
	if n, err := NewPurger(inner, false).Purge(ctx, false); err != nil || n != 0 {
		t.Fatalf("second purge = %d, %v, want 0, nil", n, err)
	}
	if !NewPurger(inner, true).Enabled() {
		t.Fatal("Enabled() = false")
	}
}

func TestWrapHidesWhatTheBookHides(t *testing.T) {
	ctx := context.Background()
	inner := syncedStore(t)
	w := Wrap(inner, NewBook(inner, true, withVisible(hideU2)))
	objs, err := w.ListObjects(ctx, presented, store.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := names(objs); len(got) != 2 || got[0] != "u1.vcf" || got[1] != "u3.vcf" {
		t.Fatalf("ListObjects = %v, want u1 and u3", got)
	}
	if _, err := w.GetObject(ctx, presented, "u2.vcf"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetObject(u2) = %v, want ErrNotFound", err)
	}
	if _, err := w.GetObject(ctx, presented, "u1.vcf"); err != nil {
		t.Fatalf("GetObject(u1): %v", err)
	}
	ch, err := w.Changes(ctx, presented, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Changes) != 2 {
		t.Fatalf("Changes = %+v, want the two visible cards", ch.Changes)
	}
	for _, c := range ch.Changes {
		if c.Name == "u2.vcf" {
			t.Fatalf("Changes lists u2.vcf: %+v", ch.Changes)
		}
	}
}

// brokenBook fails to read the stored colleague collection.
type brokenBook struct{ store.Store }

func (b brokenBook) GetCollection(ctx context.Context, ref store.CollectionRef) (store.Collection, error) {
	if ref == storedRef {
		return store.Collection{}, errors.New("disk on fire")
	}
	return b.Store.GetCollection(ctx, ref)
}

func TestListCollectionsSurvivesAnUnreadableBook(t *testing.T) {
	ctx := context.Background()
	inner := syncedStore(t)
	if _, err := inner.CreateCollection(ctx, ownBook, store.Props{DisplayName: "Mine"}); err != nil {
		t.Fatal(err)
	}
	w := Wrap(inner, NewBook(brokenBook{inner}, true))
	cols, err := w.ListCollections(ctx, alice, store.KindAddressBook)
	if err != nil {
		t.Fatalf("ListCollections = %v, want the own books without the colleague book", err)
	}
	if len(cols) != 1 || cols[0].Ref.Name != "contacts" {
		t.Fatalf("collections = %+v, want only the own book", cols)
	}
}
