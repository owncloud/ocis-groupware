// Package objectfile cuts calendar and address book files into the objects a
// collection stores. The Graph API import and the admin import share it.
package objectfile

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/LukasHirt/groupkit/ical"
	"github.com/LukasHirt/groupkit/store"
	"github.com/LukasHirt/groupkit/vcard"
)

// MaxObject is the largest single object an import stores. It is the size
// the DAV endpoints accept as well.
const MaxObject = 10 << 20

// Name returns the name an imported object gets in its collection: its UID
// plus the extension, or a hash of the UID when the UID is not usable as a
// name.
func Name(uid, ext string) string {
	if name := uid + ext; store.ValidateName(name) == nil && !strings.HasPrefix(name, ".") {
		return name
	}
	return HashName(uid, ext)
}

// Option changes how a file is split.
type Option func(*options)

type options struct{ stable bool }

// StableUIDs gives an object without a UID one derived from its content
// instead of a random one, so the same file split twice yields the same
// UIDs. The bulk import uses it, to make a repeated import find what the
// first one stored.
func StableUIDs() Option { return func(o *options) { o.stable = true } }

func (o *options) uid(content []byte) string {
	if !o.stable {
		return newUID()
	}
	sum := sha256.Sum256(content)
	return formatUID(sum[:16])
}

func newOptions(opts []Option) *options {
	o := &options{}
	for _, f := range opts {
		f(o)
	}
	return o
}

// HashName returns the name Name falls back to: a hash of the UID plus the
// extension.
func HashName(uid, ext string) string {
	sum := sha256.Sum256([]byte(uid))
	return hex.EncodeToString(sum[:16]) + ext
}

// Item is one object cut out of a file, ready to store or already known to be
// broken.
type Item struct {
	// UID is the UID of the object. It is empty when the object could not be
	// read far enough to tell.
	UID  string
	Data []byte
	// Err says why the object cannot be stored. Data is empty then.
	Err string
	// Unsupported is set, with Err, for an object of a type the service does
	// not hold yet, such as a task.
	Unsupported bool
}

// SplitCalendar cuts a calendar file into events. Components of other types
// than VEVENT come back as failed items, and so do events the stored form
// would refuse.
func SplitCalendar(data []byte, opts ...Option) ([]Item, error) {
	o := newOptions(opts)
	objs, err := ical.Split(data)
	if err != nil {
		return nil, err
	}
	items := make([]Item, len(objs))
	for i, obj := range objs {
		cal := obj.Calendar
		if obj.UID == "" {
			// Without a UID the object cannot be matched against what is stored,
			// so it gets one: a random one, which makes it new every time, or
			// with StableUIDs one from its content.
			uid := o.uid(cal.Encode())
			for _, k := range cal.Children {
				if k.Name != "VTIMEZONE" {
					k.Props = append(k.Props, ical.Property{Name: "UID", Value: uid})
				}
			}
		}
		enc := cal.Encode()
		info, err := ical.Validate(enc, []string{"VEVENT"})
		if err != nil {
			items[i] = Item{UID: obj.UID, Err: "not an event the calendar can store: " + err.Error(),
				Unsupported: errors.Is(err, ical.ErrUnsupportedComponent)}
			continue
		}
		items[i] = Item{UID: info.UID, Data: enc}
	}
	return items, nil
}

// SplitCards cuts an address book file into cards. A card without a UID gets
// one.
func SplitCards(data []byte, opts ...Option) ([]Item, error) {
	opt := newOptions(opts)
	objs, err := vcard.Split(data)
	if err != nil {
		return nil, err
	}
	items := make([]Item, len(objs))
	for i, o := range objs {
		if o.Err != nil {
			items[i] = Item{Err: "not a valid card: " + o.Err.Error()}
			continue
		}
		uid, card := o.Card.UID(), o.Data
		if uid == "" {
			uid = opt.uid(card)
			card = withCardUID(card, uid)
		}
		if _, err := vcard.Validate(card); err != nil {
			items[i] = Item{UID: uid, Err: "not a valid card: " + err.Error()}
			continue
		}
		items[i] = Item{UID: uid, Data: card}
	}
	return items, nil
}

// withCardUID adds a UID line before the END line of a card. Split ends every
// card with an END:VCARD line and CRLF.
func withCardUID(card []byte, uid string) []byte {
	i := bytes.LastIndex(bytes.ToUpper(card), []byte("END:VCARD"))
	if i < 0 {
		return card
	}
	out := make([]byte, 0, len(card)+len(uid)+8)
	out = append(out, card[:i]...)
	out = append(out, "UID:"...)
	out = append(out, uid...)
	out = append(out, '\r', '\n')
	return append(out, card[i:]...)
}

// newUID returns a random UID in the usual 8-4-4-4-12 form.
func newUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return formatUID(b[:])
}

// formatUID writes 16 bytes in the 8-4-4-4-12 form.
func formatUID(b []byte) string {
	s := hex.EncodeToString(b)
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
