package migrate

import (
	"context"
	"fmt"
	"iter"
	"testing"

	"github.com/LukasHirt/groupkit/store"
)

func objects(pairs ...[]byte) iter.Seq2[string, []byte] {
	return func(yield func(string, []byte) bool) {
		for i := 0; i+1 < len(pairs); i += 2 {
			if !yield(string(pairs[i]), pairs[i+1]) {
				return
			}
		}
	}
}

func TestWriteObjectsSkipsIdenticalAndKeepsDifferent(t *testing.T) {
	e := newEnv(t, "")
	ctx := context.Background()
	ref := store.CollectionRef{Owner: "u", Kind: store.KindCalendar, Name: "work"}
	if _, err := e.st.CreateCollection(ctx, ref, store.Props{DisplayName: "Work"}); err != nil {
		t.Fatal(err)
	}
	a, b := ics("a", "A"), ics("b", "B")
	counts, problems, err := WriteObjects(ctx, e.st, ref, objects([]byte("a.ics"), a, []byte("b.ics"), b), false)
	if err != nil || len(problems) != 0 {
		t.Fatalf("first write: %v %v", err, problems)
	}
	if counts != (ObjectCounts{Added: 2}) {
		t.Fatalf("first write counts: %+v", counts)
	}

	b2 := ics("b", "B edited")
	task := []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//t//EN\r\nBEGIN:VTODO\r\nUID:t\r\nDTSTAMP:20260101T000000Z\r\nEND:VTODO\r\nEND:VCALENDAR\r\n")
	counts, problems, err = WriteObjects(ctx, e.st, ref,
		objects([]byte("a.ics"), a, []byte("b.ics"), b2, []byte("c.ics"), ics("c", "C"), []byte("t.ics"), task), false)
	if err != nil {
		t.Fatal(err)
	}
	if want := (ObjectCounts{Added: 1, Unchanged: 1, Different: 1, Skipped: 1}); counts != want {
		t.Fatalf("counts = %+v, want %+v", counts, want)
	}
	if len(problems) != 1 || problems[0] != "t.ics: not an event" {
		t.Fatalf("problems = %v", problems)
	}
	got, err := e.st.GetObject(ctx, ref, "b.ics")
	if err != nil {
		t.Fatal(err)
	}
	if store.ETag(got.Data) != store.ETag(b) {
		t.Fatal("the differing object was overwritten")
	}
}

func TestWriteObjectsDryRunWritesNothing(t *testing.T) {
	e := newEnv(t, "")
	ctx := context.Background()
	ref := store.CollectionRef{Owner: "u", Kind: store.KindAddressBook, Name: "missing"}
	counts, _, err := WriteObjects(ctx, e.st, ref, objects([]byte("c.vcf"), vcf("c", "C")), true)
	if err != nil || counts != (ObjectCounts{Added: 1}) {
		t.Fatalf("%+v %v", counts, err)
	}
	if _, err := e.st.GetCollection(ctx, ref); err == nil {
		t.Fatal("dry run created the collection")
	}
}

func TestJoinProblemsCuts(t *testing.T) {
	if got := JoinProblems(nil, nil); got != nil {
		t.Errorf("JoinProblems(nil, nil) = %v, want nil", got)
	}
	if got := JoinProblems([]string{"a"}, []string{"b"}); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("JoinProblems = %v, want [a b]", got)
	}
	many := make([]string, maxProblems)
	for i := range many {
		many[i] = "p"
	}
	got := JoinProblems([]string{"first"}, append(many, moreProblems))
	if len(got) != maxProblems+1 || got[0] != "first" || got[maxProblems] != moreProblems {
		t.Errorf("JoinProblems cut = %d entries, first %q, last %q", len(got), got[0], got[len(got)-1])
	}
	got = JoinProblems([]string{"a"}, []string{moreProblems})
	if len(got) != 2 || got[1] != moreProblems {
		t.Errorf("JoinProblems keeps the cut marker: %v", got)
	}
}

// TestWriteObjectsRepeatedNameInOneRun pins that an object name that comes
// twice in one run is judged against the first: the same content counts as
// unchanged, other content as different with the first kept, and a dry run,
// a real run and a rerun agree.
func TestWriteObjectsRepeatedNameInOneRun(t *testing.T) {
	e := newEnv(t, "")
	ctx := context.Background()
	ref := store.CollectionRef{Owner: "u", Kind: store.KindAddressBook, Name: "people"}
	same, first, second := vcf("s", "Same"), vcf("d", "First"), vcf("d", "Second")
	input := func() iter.Seq2[string, []byte] {
		return objects([]byte("s.vcf"), same, []byte("s.vcf"), same, []byte("d.vcf"), first, []byte("d.vcf"), second)
	}
	want := ObjectCounts{Added: 2, Unchanged: 1, Different: 1}

	counts, problems, err := WriteObjects(ctx, e.st, ref, input(), true)
	if err != nil || counts != want || len(problems) != 0 {
		t.Fatalf("dry run = %+v %v %v, want %+v and no problems", counts, problems, err, want)
	}
	if _, err := e.st.CreateCollection(ctx, ref, store.Props{}); err != nil {
		t.Fatal(err)
	}
	counts, problems, err = WriteObjects(ctx, e.st, ref, input(), false)
	if err != nil || counts != want || len(problems) != 0 {
		t.Fatalf("run = %+v %v %v, want %+v and no problems", counts, problems, err, want)
	}
	got, err := e.st.GetObject(ctx, ref, "d.vcf")
	if err != nil || store.ETag(got.Data) != store.ETag(first) {
		t.Fatalf("d.vcf = %q, %v; want the first", got.Data, err)
	}
	counts, _, err = WriteObjects(ctx, e.st, ref, input(), false)
	if want := (ObjectCounts{Unchanged: 3, Different: 1}); err != nil || counts != want {
		t.Fatalf("rerun = %+v %v, want %+v", counts, err, want)
	}
}

// preconditionStore refuses every write as if another writer got there first.
type preconditionStore struct{ store.Store }

func (preconditionStore) PutObject(context.Context, store.CollectionRef, string, []byte, store.PutOptions) (store.Object, error) {
	return store.Object{}, fmt.Errorf("%w: taken meanwhile", store.ErrPreconditionFailed)
}

func TestWriteObjectsPreconditionFailedIsAFailedObject(t *testing.T) {
	e := newEnv(t, "")
	ctx := context.Background()
	ref := store.CollectionRef{Owner: "u", Kind: store.KindAddressBook, Name: "people"}
	if _, err := e.st.CreateCollection(ctx, ref, store.Props{}); err != nil {
		t.Fatal(err)
	}
	counts, problems, err := WriteObjects(ctx, preconditionStore{e.st}, ref,
		objects([]byte("a.vcf"), vcf("a", "A"), []byte("b.vcf"), vcf("b", "B")), false)
	if err != nil || counts != (ObjectCounts{Failed: 2}) || len(problems) != 2 {
		t.Fatalf("= %+v %v %v, want two failed objects and no error", counts, problems, err)
	}
}

// A UID stored under another name, such as by a DAV client since the objects
// were listed, is copied anyway by default and counted as failed with
// RefuseUIDConflicts.
func TestWriteObjectsUIDConflict(t *testing.T) {
	for _, tc := range []struct {
		label string
		opts  []WriteOption
		want  ObjectCounts
		names int
	}{
		{"default", nil, ObjectCounts{Added: 1}, 2},
		{"refused", []WriteOption{RefuseUIDConflicts()}, ObjectCounts{Failed: 1}, 1},
	} {
		t.Run(tc.label, func(t *testing.T) {
			e := newEnv(t, "")
			ctx := context.Background()
			ref := store.CollectionRef{Owner: "u", Kind: store.KindAddressBook, Name: "people"}
			if _, err := e.st.CreateCollection(ctx, ref, store.Props{}); err != nil {
				t.Fatal(err)
			}
			if _, err := e.st.PutObject(ctx, ref, "client.vcf", vcf("a", "A"), store.PutOptions{UID: "a"}); err != nil {
				t.Fatal(err)
			}
			counts, problems, err := WriteObjects(ctx, e.st, ref, objects([]byte("a.vcf"), vcf("a", "A")), false, tc.opts...)
			if err != nil || counts != tc.want || len(problems) != 1 {
				t.Fatalf("= %+v %v %v, want %+v and one problem", counts, problems, err, tc.want)
			}
			objs, err := e.st.ListObjects(ctx, ref, store.ListOptions{})
			if err != nil || len(objs) != tc.names {
				t.Fatalf("objects = %d %v, want %d", len(objs), err, tc.names)
			}
		})
	}
}
