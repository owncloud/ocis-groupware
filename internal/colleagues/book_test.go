package colleagues

import (
	"context"
	"errors"
	"testing"

	"github.com/LukasHirt/groupkit/store"
	"github.com/LukasHirt/groupkit/store/memory"
)

// syncedStore returns a store holding a synced book of three people.
func syncedStore(t *testing.T) store.Store {
	t.Helper()
	f := newFixture(t, true, people(3))
	if _, err := f.s.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	return f.st
}

func hideU2(_, personID string) bool { return personID != "u2" }

func names(objs []store.Object) []string {
	var out []string
	for _, o := range objs {
		out = append(out, o.Name)
	}
	return out
}

func TestEveryReadGoesThroughVisible(t *testing.T) {
	ctx := context.Background()
	b := NewBook(syncedStore(t), true, withVisible(hideU2))

	objs, err := b.ListObjects(ctx, "alice", store.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := names(objs); len(got) != 2 || got[0] != "u1.vcf" || got[1] != "u3.vcf" {
		t.Fatalf("ListObjects = %v, want u1 and u3", got)
	}
	if _, err := b.GetObject(ctx, "alice", "u2.vcf"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetObject(u2) = %v, want ErrNotFound", err)
	}
	if _, err := b.GetObject(ctx, "alice", "u1.vcf"); err != nil {
		t.Fatalf("GetObject(u1): %v", err)
	}
	ch, err := b.Changes(ctx, "alice", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range ch.Changes {
		if c.Name == "u2.vcf" {
			t.Fatalf("Changes lists u2.vcf: %+v", ch.Changes)
		}
	}
	if len(ch.Changes) != 2 {
		t.Fatalf("Changes = %+v, want 2", ch.Changes)
	}
}

func TestDisabledBookIsAbsent(t *testing.T) {
	ctx := context.Background()
	b := NewBook(syncedStore(t), false)
	if _, ok, err := b.Collection(ctx, "alice"); ok || err != nil {
		t.Fatalf("Collection = %v, %v, want false, nil", ok, err)
	}
	if _, err := b.ListObjects(ctx, "alice", store.ListOptions{}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("ListObjects = %v, want ErrNotFound", err)
	}
	if _, err := b.GetObject(ctx, "alice", "u1.vcf"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetObject = %v, want ErrNotFound", err)
	}
	if _, err := b.Changes(ctx, "alice", 0); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Changes = %v, want ErrNotFound", err)
	}
}

func TestCollectionBeforeFirstSync(t *testing.T) {
	b := NewBook(memory.New(), true)
	if _, ok, err := b.Collection(context.Background(), "alice"); ok || err != nil {
		t.Fatalf("Collection = %v, %v, want false, nil", ok, err)
	}
}

func TestCollectionIsPresentedToCaller(t *testing.T) {
	ctx := context.Background()
	st := syncedStore(t)
	stored, err := st.GetCollection(ctx, ref)
	if err != nil {
		t.Fatal(err)
	}
	c, ok, err := NewBook(st, true).Collection(ctx, "alice")
	if err != nil || !ok {
		t.Fatalf("Collection = %v, %v", ok, err)
	}
	want := store.CollectionRef{Owner: "alice", Kind: store.KindAddressBook, Name: PresentedName}
	if c.Ref != want || c.ID != stored.ID || c.Props.DisplayName != DisplayName ||
		c.Revision != stored.Revision || c.Access != store.AccessRead {
		t.Fatalf("collection = %+v (stored %+v)", c, stored)
	}
}
