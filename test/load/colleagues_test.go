package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/LukasHirt/groupkit/store"
	"github.com/LukasHirt/groupkit/store/filestore"
	"github.com/owncloud/ocis-groupware/internal/colleagues"
)

const colleagueUsers = 10000

// TestColleagueSyncAtTarget measures the colleague sync at the target size
// of 10,000 users: a first sync into an empty book, a second one that finds
// nothing to do, and one in which every user changed. The directory is a fake
// source and the store is a real filestore opened as the service opens it. The
// idle run must write nothing. It is skipped unless LOAD_COLLEAGUES is set,
// because every card is flushed to disk and a run takes minutes. It reports
// figures with t.Log (run with -v) and fails only on the counts and on writes
// by the idle run. The load workflow runs it.
func TestColleagueSyncAtTarget(t *testing.T) {
	if os.Getenv("LOAD_COLLEAGUES") == "" {
		t.Skip("writes 10,000 cards to a filestore, which takes minutes; set LOAD_COLLEAGUES=1")
	}
	people := make([]colleagues.Person, colleagueUsers)
	for i := range people {
		people[i] = colleagues.Person{
			ID:          fmt.Sprintf("00000000-0000-4000-8000-%012d", i),
			Username:    fmt.Sprintf("user%05d", i),
			DisplayName: fmt.Sprintf("User %05d Example", i),
			Mail:        fmt.Sprintf("user%05d@example.org", i),
		}
	}
	st, err := filestore.Open(t.TempDir(), filestore.WithMaxJournal(20000))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	syncer, err := colleagues.NewSyncer(colleagues.SyncConfig{
		Store:    st,
		Source:   colleagues.SourceFunc(func(context.Context) ([]colleagues.Person, error) { return people, nil }),
		Email:    true,
		Interval: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	ref := store.CollectionRef{Owner: colleagues.Owner, Kind: store.KindAddressBook, Name: colleagues.CollectionName}
	ctx := context.Background()
	run := func(name string) (colleagues.Result, time.Duration) {
		t.Helper()
		start := time.Now()
		res, err := syncer.RunOnce(ctx)
		d := time.Since(start)
		if err != nil {
			t.Fatalf("%s sync: %v", name, err)
		}
		t.Logf("%s sync: %v, %+v", name, d.Round(time.Millisecond), res)
		return res, d
	}

	first, _ := run("first")
	if first.Added != colleagueUsers || first.Total != colleagueUsers {
		t.Fatalf("first sync = %+v, want %d added", first, colleagueUsers)
	}
	after, err := st.Changes(ctx, ref, 0)
	if err != nil {
		t.Fatal(err)
	}

	idle, _ := run("idle")
	if idle.Added+idle.Updated+idle.Removed != 0 || idle.Total != colleagueUsers {
		t.Errorf("idle sync = %+v, want no changes", idle)
	}
	again, err := st.Changes(ctx, ref, after.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if again.Revision != after.Revision || len(again.Changes) != 0 {
		t.Errorf("idle sync wrote: revision %d -> %d, %d changes", after.Revision, again.Revision, len(again.Changes))
	}

	for i := range people {
		people[i].DisplayName += " Renamed"
	}
	changed, _ := run("full change")
	if changed.Updated != colleagueUsers {
		t.Errorf("full change sync = %+v, want %d updated", changed, colleagueUsers)
	}
}
