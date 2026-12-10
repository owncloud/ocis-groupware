package migrate

import (
	"context"
	"errors"
	"fmt"
	"iter"

	"github.com/LukasHirt/groupkit/ical"
	"github.com/LukasHirt/groupkit/store"
	"github.com/LukasHirt/groupkit/vcard"
)

// errStop ends the read of a source when WriteObjects needs no more objects.
var errStop = errors.New("stop reading")

// WriteOption changes how WriteObjects writes.
type WriteOption func(*writeOptions)

type writeOptions struct {
	refuseUIDConflicts bool
}

// RefuseUIDConflicts makes an object whose UID the collection holds under
// another name count as failed. Without it the object is copied anyway, with
// no entry in the UID index, which a migration wants: two objects of the
// source may share a UID. A bulk import does not, because the other object
// may be one a client stored since the objects were listed.
func RefuseUIDConflicts() WriteOption {
	return func(o *writeOptions) { o.refuseUIDConflicts = true }
}

// WriteObjects writes objects, by object name, into the collection, which
// must exist unless dryRun is set. An object the collection holds already is
// not touched: with the same content it counts as unchanged, with other
// content as different, since the collection may have been edited since an
// earlier run. A name that comes twice in one run is judged the same way
// against the first object, which is kept. The others are validated the way
// the DAV engine does and created. The problems say which objects were
// skipped or failed, up to maxProblems; the counts are exact. Only a fault of
// the store is an error. With dryRun nothing is written and the counts say
// what would be.
func WriteObjects(ctx context.Context, st store.Store, ref store.CollectionRef,
	objects iter.Seq2[string, []byte], dryRun bool, opts ...WriteOption) (ObjectCounts, []string, error) {

	var o writeOptions
	for _, opt := range opts {
		opt(&o)
	}
	var (
		counts   ObjectCounts
		problems []string
	)
	have := map[string]string{}
	objs, err := st.ListObjects(ctx, ref, store.ListOptions{})
	switch {
	case err == nil:
		for _, o := range objs {
			have[o.Name] = o.ETag
		}
	case errors.Is(err, store.ErrNotFound) && dryRun:
		// A collection a dry run would create holds nothing.
	default:
		return counts, nil, fmt.Errorf("list objects: %w", err)
	}

	problem := func(name, why string) {
		if len(problems) < maxProblems {
			problems = append(problems, fmt.Sprintf("%s: %s", name, why))
		} else if len(problems) == maxProblems {
			problems = append(problems, moreProblems)
		}
	}
	for name, data := range objects {
		etag := store.ETag(data)
		if old, ok := have[name]; ok {
			if old == etag {
				counts.Unchanged++
			} else {
				counts.Different++
			}
			continue
		}
		uid, skip, err := checkObject(ref.Kind, data)
		switch {
		case err != nil:
			counts.Failed++
			problem(name, err.Error())
			continue
		case skip != "":
			counts.Skipped++
			problem(name, skip)
			continue
		}
		if dryRun {
			counts.Added++
			// A name that comes again later in the run is judged against
			// this object, as it would be after a real write.
			have[name] = etag
			continue
		}
		_, err = st.PutObject(ctx, ref, name, data, store.PutOptions{IfNoneMatch: true, UID: uid})
		var conflict *store.ConflictError
		switch {
		case errors.As(err, &conflict) && o.refuseUIDConflicts:
			counts.Failed++
			problem(name, fmt.Sprintf("uid %q is also used by %q; not copied", uid, conflict.Name))
			continue
		case errors.As(err, &conflict):
			// Two objects with one UID: keep both, the second without an
			// entry in the UID index.
			problem(name, fmt.Sprintf("uid %q is also used by %q; copied anyway", uid, conflict.Name))
			_, err = st.PutObject(ctx, ref, name, data, store.PutOptions{IfNoneMatch: true})
		}
		switch {
		case err == nil:
			counts.Added++
			have[name] = etag
		case errors.Is(err, store.ErrInvalidName), errors.Is(err, store.ErrExists),
			// Another writer, such as a client of the running service, took
			// the name since the objects were listed.
			errors.Is(err, store.ErrPreconditionFailed):
			counts.Failed++
			problem(name, err.Error())
		default:
			return counts, problems, fmt.Errorf("write %s/%s/%s: %w", ref.Owner, ref.Name, name, err)
		}
	}
	return counts, problems, nil
}

// moreProblems ends a list of problems that was cut at maxProblems.
const moreProblems = "more problems are not listed"

// JoinProblems puts two lists of problems of one collection together, each
// possibly cut as WriteObjects cuts its own, and cuts the result the same
// way.
func JoinProblems(a, b []string) []string {
	var out []string
	more := false
	for _, list := range [][]string{a, b} {
		for _, p := range list {
			if p == moreProblems {
				more = true
				continue
			}
			out = append(out, p)
		}
	}
	if len(out) > maxProblems {
		out, more = out[:maxProblems], true
	}
	if more {
		out = append(out, moreProblems)
	}
	return out
}

// checkObject validates an object the way the DAV engine does. It returns the
// UID, a reason to skip the object, or an error for an object that is not
// valid.
func checkObject(kind store.Kind, data []byte) (uid, skip string, err error) {
	if kind == store.KindAddressBook {
		uid, err = vcard.Validate(data)
		return uid, "", err
	}
	// The service holds events only. This is where a calendar's own component
	// set will be used once tasks are supported.
	info, err := ical.Validate(data, []string{"VEVENT"})
	if errors.Is(err, ical.ErrUnsupportedComponent) {
		return "", "not an event", nil
	}
	return info.UID, "", err
}
