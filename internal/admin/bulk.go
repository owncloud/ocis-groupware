package admin

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LukasHirt/groupkit/ical"
	"github.com/LukasHirt/groupkit/store"

	"github.com/owncloud/ocis-groupware/internal/migrate"
	"github.com/owncloud/ocis-groupware/internal/migrate/idmap"
	"github.com/owncloud/ocis-groupware/internal/objectfile"
	"github.com/owncloud/ocis-groupware/internal/principals"
)

// maxImportFile is the largest file a bulk import takes, in bytes. The HTTP
// import's limit of 20 MB per file does not apply to an administrator, but
// the file is held in memory with its parsed objects, so there is a limit,
// and only one import runs at a time.
const maxImportFile = 100 << 20

// minUploadRate is the slowest an import body may arrive, in bytes per
// second. The read deadline of an import is sized from it and the file
// limit.
const minUploadRate = 1 << 20

// bulkStep is how far each object written moves the write deadline of an
// export or an import, so a large collection is not cut off by the server's
// write timeout while a stalled one still is.
const bulkStep = time.Minute

// Trailers of an export. Skipped is the number of stored objects that were
// left out because they do not parse; SkippedNames names the first few,
// each escaped with url.PathEscape and joined with ", ", so a name with a
// comma or a character a header cannot carry stays readable. Vanished is the
// number of objects that were deleted, by a purge or a client, between the
// listing of the collection and their read.
const (
	trailerSkipped      = "X-Export-Skipped"
	trailerSkippedNames = "X-Export-Skipped-Names"
	trailerVanished     = "X-Export-Vanished"
	maxSkippedNames     = 10
)

// tokenHeader carries the oCIS access token an import maps a user with.
const tokenHeader = "X-OCIS-Token"

// Bulk is what the bulk export and import need. Store must be the store the
// DAV handlers write through, so that an import takes the same locks as a
// client's write and the service can keep running.
type Bulk struct {
	Store      store.Store
	Principals *principals.Registry
	// Directory looks up a user in oCIS when an import names a user without
	// a principal. *ocisgraph.Client is one. It may be nil.
	Directory idmap.Directory
	// Now is the time recorded for a principal an import creates. It
	// defaults to time.Now.
	Now func() time.Time
}

type bulkConfig struct {
	Bulk
	maxFile int64
	step    time.Duration
}

// extendWrite moves the write deadline of the request one step on. A
// writer without deadlines, such as a test recorder, is fine.
func (b *bulkConfig) extendWrite(rc *http.ResponseController) {
	_ = rc.SetWriteDeadline(time.Now().Add(b.step))
}

// WithBulk serves the bulk endpoints:
//
//	GET  /v1/bulk/collections?user=          the collections the user owns
//	GET  /v1/bulk/export?user=&kind=&name=   one collection as a file
//	POST /v1/bulk/import?user=&kind=&name=   a file into one collection
//
// user is a username or an oCIS user id, kind is calendar or addressbook,
// and name is the collection's name. The import takes dry_run=0|1 and, for
// a collection it creates, display_name, description, color and order. For
// a user without a principal it takes the oCIS id from ocis_id, which the
// caller mapped itself, or looks the name up in the oCIS directory with the
// access token in the X-OCIS-Token header, and creates the principal
// migrated-<oCIS id>.
//
// An import refused because of the user rather than the collection, such as
// a user who cannot be found or mapped, is disabled, or has another oCIS id
// in the service, answers with "scope": "user" next to the error, so that a
// caller importing several files can stop.
//
// An export ends with the trailers X-Export-Skipped, the number of stored
// objects left out because they do not parse, X-Export-Skipped-Names, and
// X-Export-Vanished, the number of objects deleted while the export ran.
func WithBulk(b Bulk) Option {
	return func(h *handler) {
		if b.Now == nil {
			b.Now = time.Now
		}
		h.bulk = &bulkConfig{Bulk: b, maxFile: maxImportFile, step: bulkStep}
	}
}

// bulkCollectionJSON is a collection as the list shows it.
type bulkCollectionJSON struct {
	Kind        store.Kind `json:"kind"`
	Name        string     `json:"name"`
	DisplayName string     `json:"display_name"`
	Description string     `json:"description"`
	Color       string     `json:"color"`
	Order       int        `json:"order"`
}

// bulkImportJSON is the answer to an import. Owner and Principal are left
// out when a file that does not split names a user without a principal.
type bulkImportJSON struct {
	Owner string `json:"owner,omitempty"`
	// Principal is created or existing.
	Principal string `json:"principal,omitempty"`
	// Collection is created, existing, or failed for a file that does not
	// split, in which case nothing was stored.
	Collection string               `json:"collection"`
	Objects    migrate.ObjectCounts `json:"objects"`
	Problems   []string             `json:"problems"`
}

const (
	statusCreated  = "created"
	statusExisting = "existing"
	statusFailed   = "failed"
)

var bulkKinds = []store.Kind{store.KindCalendar, store.KindAddressBook}

// findPrincipal returns the principal with the username user or, failing
// that, the one whose oCIS id is user.
func (b *bulkConfig) findPrincipal(ctx context.Context, user string) (principals.Principal, bool) {
	reg := b.Principals
	if owner, ok := reg.LookupUsername(user); ok {
		if p, err := reg.Get(owner); err == nil {
			return p, true
		}
	}
	if p, err := reg.Get(migrate.OwnerPrefix + user); err == nil {
		return p, true
	}
	for _, p := range reg.ListPrincipals(ctx) {
		if id, err := reg.Identity(p.Owner); err == nil && id.OCISID == user {
			return p, true
		}
	}
	return principals.Principal{}, false
}

// owned says whether the collection is the owner's own rather than one
// shared with the owner.
func owned(c store.Collection, owner string) bool {
	return c.Access == store.AccessFull && c.Ref.Owner == owner
}

func (h *handler) bulkCollections(w http.ResponseWriter, r *http.Request) {
	user := r.URL.Query().Get("user")
	if user == "" {
		writeError(w, http.StatusBadRequest, "user must not be empty")
		return
	}
	p, ok := h.bulk.findPrincipal(r.Context(), user)
	if !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	out := []bulkCollectionJSON{}
	for _, kind := range bulkKinds {
		cols, err := h.bulk.Store.ListCollections(r.Context(), p.Owner, kind)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			h.logger.Error("could not list collections", "owner", p.Owner, "error", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		for _, c := range cols {
			if !owned(c, p.Owner) {
				continue
			}
			out = append(out, bulkCollectionJSON{
				Kind: kind, Name: c.Ref.Name, DisplayName: c.Props.DisplayName,
				Description: c.Props.Description, Color: c.Props.Color, Order: c.Props.Order,
			})
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// collectionQuery reads user, kind and name. It returns the status and
// message to answer with, or 0.
func collectionQuery(r *http.Request) (user string, kind store.Kind, name string, status int, msg string) {
	q := r.URL.Query()
	user, kind, name = q.Get("user"), store.Kind(q.Get("kind")), q.Get("name")
	switch {
	case user == "":
		return "", "", "", http.StatusBadRequest, "user must not be empty"
	case !kind.Valid():
		return "", "", "", http.StatusBadRequest, "kind must be calendar or addressbook"
	case name == "":
		return "", "", "", http.StatusBadRequest, "name must not be empty"
	case store.ValidateName(name) != nil:
		return "", "", "", http.StatusBadRequest, "name is not a valid collection name"
	}
	return user, kind, name, 0, ""
}

func (h *handler) bulkExport(w http.ResponseWriter, r *http.Request) {
	user, kind, name, status, msg := collectionQuery(r)
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	ctx := r.Context()
	p, ok := h.bulk.findPrincipal(ctx, user)
	if !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	ref := store.CollectionRef{Owner: p.Owner, Kind: kind, Name: name}
	col, err := h.bulk.Store.GetCollection(ctx, ref)
	switch {
	case errors.Is(err, store.ErrNotFound), err == nil && !owned(col, p.Owner):
		writeError(w, http.StatusNotFound, "collection not found")
		return
	case err != nil:
		h.logger.Error("could not read a collection", "owner", p.Owner, "collection", name, "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	// The names are listed first and the objects read one at a time, so the
	// collection is never in memory as a whole.
	objs, err := h.bulk.Store.ListObjects(ctx, ref, store.ListOptions{})
	if err != nil {
		h.logger.Error("could not list objects", "owner", p.Owner, "collection", name, "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	names := make([]string, 0, len(objs))
	for _, o := range objs {
		names = append(names, o.Name)
	}
	slices.Sort(names)

	rc := http.NewResponseController(w)
	vanished := 0
	read := func(yield func(store.Object) bool) {
		for _, n := range names {
			// A client that is gone cancels the context.
			if ctx.Err() != nil {
				return
			}
			h.bulk.extendWrite(rc)
			o, err := h.bulk.Store.GetObject(ctx, ref, n)
			if errors.Is(err, store.ErrNotFound) {
				vanished++ // deleted since the list
				continue
			}
			if err != nil {
				// The status is sent already; cutting the connection is the
				// only way left to tell the client the file is incomplete.
				h.logger.Error("could not read an object for an export", "owner", p.Owner, "collection", name, "object", n, "error", err)
				panic(http.ErrAbortHandler)
			}
			if !yield(o) {
				return
			}
		}
	}
	w.Header().Set("Trailer", trailerSkipped+", "+trailerSkippedNames+", "+trailerVanished)
	defer func() { w.Header().Set(trailerVanished, strconv.Itoa(vanished)) }()
	if kind == store.KindCalendar {
		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		skipped := h.writeCalendar(w, p.Owner, read)
		w.Header().Set(trailerSkipped, strconv.Itoa(len(skipped)))
		if len(skipped) > maxSkippedNames {
			skipped = skipped[:maxSkippedNames]
		}
		for i, n := range skipped {
			skipped[i] = url.PathEscape(n)
		}
		w.Header().Set(trailerSkippedNames, strings.Join(skipped, ", "))
		return
	}
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	// Cards are copied as stored, so none is left out.
	defer w.Header().Set(trailerSkipped, "0")
	for o := range read {
		if _, err := w.Write(o.Data); err != nil {
			return
		}
		if !bytes.HasSuffix(o.Data, []byte("\r\n")) {
			if _, err := io.WriteString(w, "\r\n"); err != nil {
				return
			}
		}
	}
}

// writeCalendar writes the objects as one calendar file, an object at a
// time: the top-level properties of the first object, each time zone the
// first time an object brings it, and the other components in object
// order. An object that does not parse is left out, logged and named in the
// result.
func (h *handler) writeCalendar(w io.Writer, owner string, objs iter.Seq[store.Object]) (skipped []string) {
	const end = "END:VCALENDAR\r\n"
	started := false
	seen := map[string]bool{}
	write := func(b []byte) bool {
		_, err := w.Write(b)
		return err == nil
	}
	for o := range objs {
		cal, err := ical.Parse(o.Data)
		if err != nil {
			h.logger.Warn("left a stored event that does not parse out of an export", "owner", owner, "object", o.Name, "error", err)
			skipped = append(skipped, o.Name)
			continue
		}
		if !started {
			// The file's top-level properties (VERSION, PRODID, CALSCALE, ...)
			// can only be written once, before any component, so they are the
			// first object's. Stored objects of one calendar rarely differ in
			// them; an import copies them into every object it cuts out.
			started = true
			head := (&ical.Component{Name: "VCALENDAR", Props: cal.Props}).Encode()
			if !write(bytes.TrimSuffix(head, []byte(end))) {
				return skipped
			}
		}
		for _, k := range cal.Children {
			if k.Name == "VTIMEZONE" {
				// Each object carries the time zones it uses. In one file a TZID
				// may be defined once, so the first definition wins; objects of
				// one calendar normally share it, and a later object's own
				// rules for the same TZID are lost in the export.
				tzid := ""
				if p := k.Prop("TZID"); p != nil {
					tzid = strings.TrimSpace(p.Value)
				}
				if seen[tzid] {
					continue
				}
				seen[tzid] = true
			}
			if !write(k.Encode()) {
				return skipped
			}
		}
	}
	if !started {
		head := (&ical.Component{Name: "VCALENDAR", Props: []ical.Property{
			{Name: "VERSION", Value: "2.0"}, {Name: "PRODID", Value: "-//ocis-groupware//export//EN"},
		}}).Encode()
		if !write(bytes.TrimSuffix(head, []byte(end))) {
			return skipped
		}
	}
	write([]byte(end))
	return skipped
}

// importQuery is the part of an import's query that is not the collection.
type importQuery struct {
	dryRun bool
	props  store.Props
	// ocisID is the user's oCIS id as the caller mapped it.
	ocisID string
}

func readImportQuery(r *http.Request, kind store.Kind, name string) (importQuery, string) {
	q := r.URL.Query()
	var iq importQuery
	if v := q.Get("dry_run"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return iq, "dry_run must be 0 or 1"
		}
		iq.dryRun = b
	}
	iq.props = store.Props{DisplayName: q.Get("display_name"), Description: q.Get("description"), Color: q.Get("color")}
	if iq.props.DisplayName == "" {
		iq.props.DisplayName = name
	}
	if v := q.Get("order"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return iq, "order must be a whole number"
		}
		iq.props.Order = n
	}
	if kind == store.KindCalendar {
		// The service holds events only.
		iq.props.Components = []string{"VEVENT"}
	}
	if q.Has("ocis_id") {
		// The id becomes part of the owner of a principal the import creates,
		// which names a folder, so it must make a valid owner on its own.
		iq.ocisID = q.Get("ocis_id")
		if iq.ocisID == "" || strings.Contains(iq.ocisID, "/") || store.ValidateOwner(migrate.OwnerPrefix+iq.ocisID) != nil {
			return iq, "ocis_id is not a valid oCIS user id"
		}
	}
	return iq, ""
}

func (h *handler) bulkImport(w http.ResponseWriter, r *http.Request) {
	user, kind, name, status, msg := collectionQuery(r)
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	iq, msg := readImportQuery(r, kind, name)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	// One import at a time. Memory peaks at the body, up to maxFile, plus the
	// objects split out of it, which are about as large again; one import
	// running bounds that to a few times maxFile.
	if !h.importMu.TryLock() {
		writeError(w, http.StatusConflict, "an import is running")
		return
	}
	defer h.importMu.Unlock()

	// The body may take longer than the server's read timeout: give it the
	// time the file limit needs at the slowest rate allowed.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(h.timeouts.read + time.Duration(h.bulk.maxFile/minUploadRate)*time.Second))
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.bulk.maxFile))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		writeError(w, http.StatusBadRequest, "the file could not be read")
		return
	}
	var items []objectfile.Item
	if kind == store.KindCalendar {
		items, err = objectfile.SplitCalendar(data, objectfile.StableUIDs())
	} else {
		items, err = objectfile.SplitCards(data, objectfile.StableUIDs())
	}
	ctx := r.Context()
	h.bulk.extendWrite(rc)
	if err != nil {
		out := bulkImportJSON{Collection: statusFailed, Problems: []string{"the file is not valid: " + err.Error()}}
		if p, ok := h.bulk.findPrincipal(ctx, user); ok {
			out.Owner, out.Principal = p.Owner, statusExisting
		}
		writeJSON(w, http.StatusOK, out)
		return
	}

	// The writes run next to no purge, enable or disable.
	h.mu.Lock()
	defer h.mu.Unlock()
	// Waiting for the lock may have taken a while.
	h.bulk.extendWrite(rc)
	owner, principal, status, msg := h.importPrincipal(r, user, iq)
	switch {
	case status == http.StatusInternalServerError:
		writeError(w, status, msg)
		return
	case status != 0:
		// Every other file of the user would be refused the same way.
		writeJSON(w, status, map[string]string{"error": msg, "scope": "user"})
		return
	}
	ref := store.CollectionRef{Owner: owner, Kind: kind, Name: name}
	out := bulkImportJSON{Owner: owner, Principal: principal}
	col, err := h.bulk.Store.GetCollection(ctx, ref)
	switch {
	case err == nil && !owned(col, owner):
		writeError(w, http.StatusConflict, "the collection is shared with the user, not owned")
		return
	case err == nil:
		out.Collection = statusExisting
	case errors.Is(err, store.ErrNotFound):
		out.Collection = statusCreated
		if iq.dryRun {
			break
		}
		_, err = h.bulk.Store.CreateCollection(ctx, ref, iq.props)
		switch {
		case err == nil:
		case errors.Is(err, store.ErrExists):
			writeError(w, http.StatusConflict, "the name is taken by a collection shared with the user")
			return
		case errors.Is(err, store.ErrInvalidName):
			writeError(w, http.StatusBadRequest, "name is not a valid collection name")
			return
		default:
			h.logger.Error("could not create a collection for an import", "owner", owner, "collection", name, "error", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
	default:
		h.logger.Error("could not read a collection", "owner", owner, "collection", name, "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	counts, problems, err := h.writeItems(ctx, ref, items, out.Collection == statusExisting, iq.dryRun,
		func() { h.bulk.extendWrite(rc) })
	if err != nil {
		h.logger.Error("could not import a file", "owner", owner, "collection", name, "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	out.Objects, out.Problems = counts, problems
	if out.Problems == nil {
		out.Problems = []string{}
	}
	if !iq.dryRun {
		h.logger.Info("collection imported by admin", "owner", owner, "user", user, "kind", kind, "collection", name,
			"status", out.Collection, "added", counts.Added, "unchanged", counts.Unchanged, "different", counts.Different,
			"skipped", counts.Skipped, "failed", counts.Failed)
	}
	writeJSON(w, http.StatusOK, out)
}

// importPrincipal finds the principal an import writes to, or maps the user
// to oCIS and creates one. It returns the owner and whether the principal
// was created or exists, or the status and message to answer with.
func (h *handler) importPrincipal(r *http.Request, user string, iq importQuery) (owner, principal string, status int, msg string) {
	ctx := r.Context()
	if p, ok := h.bulk.findPrincipal(ctx, user); ok {
		if iq.ocisID != "" {
			if id, err := h.bulk.Principals.Identity(p.Owner); err == nil && id.OCISID != "" && id.OCISID != iq.ocisID {
				return "", "", http.StatusConflict, fmt.Sprintf("the user has the oCIS id %q in the service, not %q", id.OCISID, iq.ocisID)
			}
		}
		if p.Disabled {
			return "", "", http.StatusConflict, "the user is disabled in the service"
		}
		return p.Owner, statusExisting, 0, ""
	}
	token := r.Header.Get(tokenHeader)
	ocisID := iq.ocisID
	if ocisID == "" && (token == "" || h.bulk.Directory == nil) {
		return "", "", http.StatusNotFound,
			"user not found: there is no principal, and no ocis_id or " + tokenHeader + " to map the user to oCIS"
	}
	if store.ValidateName(user) != nil {
		return "", "", http.StatusBadRequest, "user is not a valid username"
	}
	if ocisID == "" {
		res, err := idmap.New(idmap.WithDirectory(h.bulk.Directory, token)).Map(ctx, []string{user}, nil)
		if err != nil {
			h.logger.Warn("could not look a user up in oCIS", "user", user, "error", err)
			return "", "", http.StatusBadGateway, "the oCIS lookup failed: " + err.Error()
		}
		var ok bool
		if ocisID, ok = res.Users[user]; !ok {
			why := idmap.ReasonNotFound
			if len(res.Unmapped) > 0 {
				why = res.Unmapped[0].Reason
			}
			return "", "", http.StatusNotFound, fmt.Sprintf("user not found in oCIS: %s", why)
		}
	}
	owner, created, reason, err := migrate.PrincipalFor(ctx, h.bulk.Principals, user, "", ocisID, iq.dryRun, h.bulk.Now())
	switch {
	case err != nil:
		h.logger.Error("could not create a principal for an import", "user", user, "error", err)
		return "", "", http.StatusInternalServerError, "internal error"
	case reason != "":
		return "", "", http.StatusConflict, reason
	}
	principal = statusExisting
	if created {
		principal = statusCreated
		if !iq.dryRun {
			h.logger.Info("principal created by admin import", "owner", owner, "username", user, "ocis_id", ocisID)
		}
	}
	return owner, principal, 0, ""
}

// writeItems writes the items into the collection by the rerun rule of the
// migrations. An item takes the name of the object with its UID when the
// collection has one, so an event a client stored under a name of its own
// is matched too; otherwise its name comes from its UID. Items the split
// refused, and items larger than an object may be, are counted here; the
// others go through migrate.WriteObjects.
func (h *handler) writeItems(ctx context.Context, ref store.CollectionRef, items []objectfile.Item,
	exists, dryRun bool, progress func()) (migrate.ObjectCounts, []string, error) {

	byUID := map[string]string{}
	uidOf := map[string]string{}
	if exists {
		objs, err := h.bulk.Store.ListObjects(ctx, ref, store.ListOptions{})
		if err != nil {
			return migrate.ObjectCounts{}, nil, fmt.Errorf("list objects: %w", err)
		}
		for _, o := range objs {
			uidOf[o.Name] = o.UID
			if o.UID != "" {
				byUID[o.UID] = o.Name
			}
		}
	}
	ext := ".ics"
	if ref.Kind == store.KindAddressBook {
		ext = ".vcf"
	}
	var (
		failed, skipped int
		problems        []string
	)
	objects := func(yield func(string, []byte) bool) {
		for i, it := range items {
			label := fmt.Sprintf("object %d", i+1)
			if it.UID != "" {
				label = objectfile.Name(it.UID, ext)
			}
			switch {
			case it.Unsupported:
				skipped++
				problems = append(problems, label+": not an event")
			case it.Err != "":
				failed++
				problems = append(problems, label+": "+it.Err)
			case len(it.Data) > objectfile.MaxObject:
				failed++
				problems = append(problems, fmt.Sprintf("%s: the object is larger than %d MB", label, objectfile.MaxObject>>20))
			default:
				name, ok := byUID[it.UID]
				if !ok {
					name = objectfile.Name(it.UID, ext)
					if other, taken := uidOf[name]; taken && other != it.UID {
						// The name is held by an object with another UID, which
						// would make this one count as different and never be copied.
						name = objectfile.HashName(it.UID, ext)
						if other, taken := uidOf[name]; taken && other != it.UID {
							failed++
							problems = append(problems, label+": the name and its hashed fallback are taken by other objects; not copied")
							continue
						}
					}
				}
				progress()
				if !yield(name, it.Data) {
					return
				}
			}
		}
	}
	// A UID taken under another name was stored by a client since the list
	// above; a second copy would leave the user with two of one event.
	counts, written, err := migrate.WriteObjects(ctx, h.bulk.Store, ref, objects, dryRun, migrate.RefuseUIDConflicts())
	if err != nil {
		return counts, nil, err
	}
	counts.Failed += failed
	counts.Skipped += skipped
	return counts, migrate.JoinProblems(problems, written), nil
}
