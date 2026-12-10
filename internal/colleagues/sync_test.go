package colleagues

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LukasHirt/groupkit/store"
	"github.com/LukasHirt/groupkit/store/memory"
	"github.com/LukasHirt/groupkit/vcard"
	"github.com/prometheus/client_golang/prometheus"
)

var ref = store.CollectionRef{Owner: Owner, Kind: store.KindAddressBook, Name: CollectionName}

func people(n int) []Person {
	all := []Person{
		{"u1", "ada", "Ada Lovelace", "ada@x"},
		{"u2", "bob", "Bob Builder", "bob@x"},
		{"u3", "cy", "Cy Young", "cy@x"},
	}
	return all[:n]
}

type fixture struct {
	st  store.Store
	cur []Person
	err error
	s   *Syncer
}

func newFixture(t *testing.T, email bool, ps []Person) *fixture {
	t.Helper()
	f := &fixture{st: memory.New(), cur: ps}
	f.s = f.syncer(t, email)
	return f
}

func (f *fixture) syncer(t *testing.T, email bool) *Syncer {
	t.Helper()
	s, err := NewSyncer(SyncConfig{
		Store: f.st,
		Source: SourceFunc(func(context.Context) ([]Person, error) {
			return f.cur, f.err
		}),
		Email:    email,
		Interval: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func (f *fixture) objects(t *testing.T) []store.Object {
	t.Helper()
	objs, err := f.st.ListObjects(context.Background(), ref, store.ListOptions{IncludeData: true})
	if err != nil {
		t.Fatal(err)
	}
	return objs
}

func (f *fixture) run(t *testing.T) Result {
	t.Helper()
	r, err := f.s.RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestOwnerAccepted(t *testing.T) {
	if err := store.ValidateRef(ref); err != nil {
		t.Fatal(err)
	}
}

func TestFirstRunCreatesCollectionAndCards(t *testing.T) {
	f := newFixture(t, true, people(3))
	if r := f.run(t); r != (Result{Added: 3, Total: 3}) {
		t.Fatalf("result %+v", r)
	}
	col, err := f.st.GetCollection(context.Background(), ref)
	if err != nil {
		t.Fatal(err)
	}
	if col.Props.DisplayName != DisplayName {
		t.Fatalf("display name %q", col.Props.DisplayName)
	}
	objs := f.objects(t)
	if len(objs) != 3 || objs[0].Name != "u1.vcf" || objs[0].UID != "u1" {
		t.Fatalf("objects %+v", objs)
	}
}

func TestIdleRunWritesNothing(t *testing.T) {
	f := newFixture(t, true, people(3))
	f.run(t)
	col, _ := f.st.GetCollection(context.Background(), ref)
	if r := f.run(t); r != (Result{Total: 3}) {
		t.Fatalf("result %+v", r)
	}
	ch, err := f.st.Changes(context.Background(), ref, col.Revision)
	if err != nil || len(ch.Changes) != 0 {
		t.Fatalf("changes %+v %v", ch, err)
	}
}

func TestRenameUpdatesInPlace(t *testing.T) {
	f := newFixture(t, true, people(3))
	f.run(t)
	col, _ := f.st.GetCollection(context.Background(), ref)
	f.cur = append([]Person(nil), people(3)...)
	f.cur[1].DisplayName = "Robert Builder"
	if r := f.run(t); r != (Result{Updated: 1, Total: 3}) {
		t.Fatalf("result %+v", r)
	}
	ch, err := f.st.Changes(context.Background(), ref, col.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Changes) != 1 || ch.Changes[0].Name != "u2.vcf" || ch.Changes[0].Deleted {
		t.Fatalf("changes %+v", ch.Changes)
	}
}

func TestRemovedUserIsDeleted(t *testing.T) {
	f := newFixture(t, true, people(3))
	f.run(t)
	f.cur = people(2)
	if r := f.run(t); r != (Result{Removed: 1, Total: 2}) {
		t.Fatalf("result %+v", r)
	}
	if _, err := f.st.GetObject(context.Background(), ref, "u3.vcf"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}

func TestSourceFailureKeepsBook(t *testing.T) {
	f := newFixture(t, true, people(3))
	f.run(t)
	f.cur, f.err = nil, errors.New("ldap down")
	if _, err := f.s.RunOnce(context.Background()); err == nil || errors.Is(err, ErrEmptyDirectory) {
		t.Fatalf("err %v", err)
	}
	if n := len(f.objects(t)); n != 3 {
		t.Fatalf("%d objects", n)
	}
}

func TestEmptyDirectoryGuard(t *testing.T) {
	f := newFixture(t, true, people(3))
	f.run(t)
	f.cur = nil
	if _, err := f.s.RunOnce(context.Background()); !errors.Is(err, ErrEmptyDirectory) {
		t.Fatalf("err %v", err)
	}
	if n := len(f.objects(t)); n != 3 {
		t.Fatalf("%d objects after first empty run", n)
	}
	r, err := f.s.RunOnce(context.Background())
	if err != nil || r != (Result{Removed: 3}) {
		t.Fatalf("second empty run %+v %v", r, err)
	}
	if n := len(f.objects(t)); n != 0 {
		t.Fatalf("%d objects after second empty run", n)
	}
}

func TestEmptyFlagResetsAfterNonEmptyRun(t *testing.T) {
	f := newFixture(t, true, people(3))
	f.run(t)
	f.cur = nil
	if _, err := f.s.RunOnce(context.Background()); !errors.Is(err, ErrEmptyDirectory) {
		t.Fatalf("first empty run: err %v, want ErrEmptyDirectory", err)
	}
	f.cur = people(3)
	f.run(t)
	f.cur = nil
	if _, err := f.s.RunOnce(context.Background()); !errors.Is(err, ErrEmptyDirectory) {
		t.Fatalf("err %v", err)
	}
}

func TestEmptyDirectoryOnFreshBook(t *testing.T) {
	f := newFixture(t, true, nil)
	if r := f.run(t); r != (Result{}) {
		t.Fatalf("result %+v", r)
	}
}

func TestEmailSwitchRewritesCards(t *testing.T) {
	f := newFixture(t, true, people(3))
	f.run(t)
	f.s = f.syncer(t, false)
	if r := f.run(t); r != (Result{Updated: 3, Total: 3}) {
		t.Fatalf("result %+v", r)
	}
	for _, o := range f.objects(t) {
		c, err := vcard.Parse(o.Data)
		if err != nil || len(c.Find("EMAIL")) != 0 {
			t.Fatalf("%s: %v", o.Name, err)
		}
	}
}

func TestDuplicateIDsAndEmptyID(t *testing.T) {
	f := newFixture(t, true, []Person{{"u1", "a", "A", ""}, {"u1", "b", "B", ""}, {"", "c", "C", ""}})
	if r := f.run(t); r.Total != 1 || r.Added != 1 {
		t.Fatalf("result %+v", r)
	}
}

func TestRunStopsWithContext(t *testing.T) {
	var calls atomic.Int32
	s, err := NewSyncer(SyncConfig{
		Store: memory.New(),
		Source: SourceFunc(func(context.Context) ([]Person, error) {
			calls.Add(1)
			return people(1), nil
		}),
		Interval: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	deadline := time.After(5 * time.Second)
	for calls.Load() < 2 {
		select {
		case <-deadline:
			t.Fatal("source not called twice")
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop")
	}
}

func TestMetrics(t *testing.T) {
	reg := prometheus.NewRegistry()
	f := &fixture{st: memory.New(), cur: people(3)}
	s, err := NewSyncer(SyncConfig{Store: f.st, Registerer: reg, Interval: time.Minute,
		Source: SourceFunc(func(context.Context) ([]Person, error) { return f.cur, f.err })})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.err = errors.New("x")
	if _, err := s.RunOnce(context.Background()); err == nil {
		t.Fatal("RunOnce with a failing source: err = nil")
	}
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, mf := range mfs {
		m := mf.GetMetric()[0]
		switch {
		case m.Gauge != nil:
			got[mf.GetName()] = m.Gauge.GetValue()
		case m.Counter != nil:
			got[mf.GetName()] = m.Counter.GetValue()
		case m.Histogram != nil:
			got[mf.GetName()] = float64(m.Histogram.GetSampleCount())
		}
	}
	if got["groupware_colleagues_users"] != 3 || got["groupware_colleagues_sync_failures_total"] != 1 ||
		got["groupware_colleagues_sync_duration_seconds"] != 2 || got["groupware_colleagues_last_success_timestamp_seconds"] == 0 {
		t.Fatalf("metrics %v", got)
	}
}

func TestRetryDelay(t *testing.T) {
	for i, want := range []time.Duration{10 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 15 * time.Minute, 15 * time.Minute} {
		if got := retryDelay(i, 15*time.Minute); got != want {
			t.Errorf("retryDelay(%d) = %v, want %v", i, got, want)
		}
	}
	if got := retryDelay(0, 5*time.Second); got != 5*time.Second {
		t.Errorf("a delay above the interval = %v, want the interval", got)
	}
	if got := retryDelay(1000, time.Hour); got != time.Hour {
		t.Errorf("a huge attempt = %v, want the interval", got)
	}
}

func TestRunRetriesAFailedRunWithBackoff(t *testing.T) {
	var calls atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s, err := NewSyncer(SyncConfig{
		Store: memory.New(),
		Source: SourceFunc(func(context.Context) ([]Person, error) {
			switch n := calls.Add(1); {
			case n <= 3:
				return nil, errors.New("directory down")
			case n == 4:
				return people(1), nil
			default:
				cancel()
				return nil, errors.New("again")
			}
		}),
		Interval: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	var waits []time.Duration
	s.after = func(d time.Duration) <-chan time.Time {
		waits = append(waits, d)
		ch := make(chan time.Time, 1)
		ch <- time.Now()
		return ch
	}
	s.Run(ctx)
	// Three failures wait 10s, 30s and 1m. The success waits the interval and
	// resets the schedule, so the failure after it waits 10s again.
	want := []time.Duration{10 * time.Second, 30 * time.Second, time.Minute, time.Hour, 10 * time.Second}
	if len(waits) < len(want) || !slices.Equal(waits[:len(want)], want) {
		t.Fatalf("waits = %v, want %v first", waits, want)
	}
}
