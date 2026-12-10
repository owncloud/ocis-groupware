// Package idmap maps classic user ids and group ids to oCIS ids. An id is
// looked up in CSV files first and, for the ones not listed there, in the
// oCIS Graph API with an administrator's access token. Ids that no source
// knows are reported, not guessed.
package idmap

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/owncloud/ocis-groupware/internal/ocisgraph"
)

// Kind says whether an id names a user or a group.
type Kind string

const (
	User  Kind = "user"
	Group Kind = "group"
)

// Reason says why an id has no mapping.
type Reason string

const (
	// ReasonNotFound means no source knows the id.
	ReasonNotFound Reason = "not found"
	// ReasonAmbiguous means the directory returned more than one match, and
	// the mapper does not choose between them.
	ReasonAmbiguous Reason = "more than one match"
)

// Unmapped is an id that was not mapped.
type Unmapped struct {
	Kind   Kind
	ID     string
	Reason Reason
}

// Result is the outcome of one Map call. Users and Groups map classic ids to
// oCIS ids. UsersByMail lists the user ids whose mapping came from the
// e-mail fallback of SetEmails, sorted. GroupsByName lists the classic group
// ids whose mapping came from a lookup of the display name in oCIS rather
// than from a CSV file, sorted. Unmapped lists the rest in the order the ids
// were given, users first.
type Result struct {
	Users        map[string]string
	Groups       map[string]string
	UsersByMail  []string
	GroupsByName []string
	Unmapped     []Unmapped
}

// Directory looks users and groups up in oCIS. *ocisgraph.Client implements
// it. The token is the administrator's access token.
type Directory interface {
	UsersByLogin(ctx context.Context, token, login string) ([]ocisgraph.User, error)
	UsersByMail(ctx context.Context, token, mail string) ([]ocisgraph.User, error)
	GroupsByName(ctx context.Context, token, name string) ([]ocisgraph.Group, error)
}

// Mapper maps ids. Configure it with WithDirectory and the CSV loaders
// before calling Map.
type Mapper struct {
	dir    Directory
	token  string
	users  map[string]string
	groups map[string]string
	// emails holds the source's e-mail address per user id, for SetEmails.
	emails map[string]string
	// folded holds the source user ids in lower case, built on first use.
	folded map[string]bool
}

// Option configures a Mapper.
type Option func(*Mapper)

// WithDirectory looks ids up in the directory using the given token.
func WithDirectory(d Directory, token string) Option {
	return func(m *Mapper) { m.dir, m.token = d, token }
}

// New returns a Mapper.
func New(opts ...Option) *Mapper {
	m := &Mapper{users: map[string]string{}, groups: map[string]string{}}
	for _, o := range opts {
		o(m)
	}
	return m
}

// LoadUsersCSV adds user mappings from a CSV stream. See LoadGroupsCSV for
// the format.
func (m *Mapper) LoadUsersCSV(r io.Reader) error { return loadCSV(r, m.users) }

// LoadGroupsCSV adds group mappings from a CSV stream with two columns: the
// source id and the oCIS id. Blank lines and lines starting with # are
// ignored, and so is a header: a first line whose first field is classic_id
// or whose second field is ocis_id, such as nextcloud_id,ocis_id. An id
// listed twice is an error. The ids in the file win over the directory.
func (m *Mapper) LoadGroupsCSV(r io.Reader) error { return loadCSV(r, m.groups) }

func loadCSV(r io.Reader, into map[string]string) error {
	cr := csv.NewReader(r)
	cr.Comment = '#'
	cr.FieldsPerRecord = 2
	cr.TrimLeadingSpace = true
	first := true
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("idmap: %w", err)
		}
		from, to := strings.TrimSpace(rec[0]), strings.TrimSpace(rec[1])
		if first {
			first = false
			if from == "classic_id" || to == "ocis_id" {
				continue
			}
		}
		line, _ := cr.FieldPos(0)
		if from == "" || to == "" {
			return fmt.Errorf("idmap: line %d: both ids are required", line)
		}
		if _, dup := into[from]; dup {
			return fmt.Errorf("idmap: line %d: %q is listed twice", line, from)
		}
		into[from] = to
	}
}

// SetEmails gives the e-mail address of each source user, and with the keys
// the ids of all source users. A user id that no oCIS user has as login is
// then looked up by its address; a CSV file still wins. Without SetEmails
// only the login is looked up.
//
// A source may let users set their own address, so an address proves
// nothing. A match whose oCIS username is the id of another source user is
// not taken, and Result.UsersByMail names the users found this way, so that
// the caller can withhold what would let them sign in.
func (m *Mapper) SetEmails(emails map[string]string) { m.emails, m.folded = emails, nil }

// Map resolves the given classic user ids and group ids. A directory that
// cannot be asked, for example because it refuses the token, is an error and
// stops the run, since every remaining id would otherwise be reported as
// missing.
func (m *Mapper) Map(ctx context.Context, userIDs, groupIDs []string) (Result, error) {
	res := Result{Users: map[string]string{}, Groups: map[string]string{}}
	for _, id := range userIDs {
		byMail := false
		var rejected Reason
		to, why, err := m.resolve(id, m.users, func() ([]string, error) {
			us, err := m.dir.UsersByLogin(ctx, m.token, id)
			if mail := m.emails[id]; err == nil && len(us) == 0 && mail != "" {
				us, err = m.dir.UsersByMail(ctx, m.token, mail)
				byMail = true
				if len(us) == 1 && m.otherSourceUser(id, us[0].Username) {
					rejected = Reason(fmt.Sprintf("the e-mail address leads to oCIS user %q, the id of another source user; give the right oCIS id in a --users file", us[0].Username))
				}
			}
			ids := make([]string, 0, len(us))
			for _, u := range us {
				ids = append(ids, u.ID)
			}
			return ids, err
		})
		if err != nil {
			return Result{}, fmt.Errorf("idmap: user %q: %w", id, err)
		}
		if why == "" && rejected != "" {
			why = rejected
		}
		if why != "" {
			res.Unmapped = append(res.Unmapped, Unmapped{User, id, why})
			continue
		}
		res.Users[id] = to
		if byMail {
			res.UsersByMail = append(res.UsersByMail, id)
		}
	}
	for _, id := range groupIDs {
		to, why, err := m.resolve(id, m.groups, func() ([]string, error) {
			gs, err := m.dir.GroupsByName(ctx, m.token, id)
			ids := make([]string, 0, len(gs))
			for _, g := range gs {
				ids = append(ids, g.ID)
			}
			return ids, err
		})
		if err != nil {
			return Result{}, fmt.Errorf("idmap: group %q: %w", id, err)
		}
		if why != "" {
			res.Unmapped = append(res.Unmapped, Unmapped{Group, id, why})
			continue
		}
		res.Groups[id] = to
		if _, fromCSV := m.groups[id]; !fromCSV {
			res.GroupsByName = append(res.GroupsByName, id)
		}
	}
	slices.Sort(res.UsersByMail)
	slices.Sort(res.GroupsByName)
	return res, nil
}

// otherSourceUser says whether the oCIS username is, ignoring case, the id
// of a source user other than id.
func (m *Mapper) otherSourceUser(id, username string) bool {
	if username == "" || strings.EqualFold(username, id) {
		return false
	}
	if m.folded == nil {
		m.folded = make(map[string]bool, len(m.emails))
		for other := range m.emails {
			m.folded[strings.ToLower(other)] = true
		}
	}
	return m.folded[strings.ToLower(username)]
}

func (m *Mapper) resolve(id string, csvMap map[string]string, ask func() ([]string, error)) (string, Reason, error) {
	if to, ok := csvMap[id]; ok {
		return to, "", nil
	}
	if m.dir == nil {
		return "", ReasonNotFound, nil
	}
	ids, err := ask()
	if err != nil {
		return "", "", err
	}
	switch len(ids) {
	case 0:
		return "", ReasonNotFound, nil
	case 1:
		return ids[0], "", nil
	}
	return "", ReasonAmbiguous, nil
}
