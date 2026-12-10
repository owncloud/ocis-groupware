package nextcloud

import (
	"context"
	"database/sql"
	"slices"
	"strconv"
	"strings"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

// The access column of dav_shares.
const (
	accessOwner     = 1
	accessReadWrite = 2
	accessPublic    = 4
	accessUnshared  = 5
)

// accessOf maps a share's access. Anything but read-write is read-only, so
// that an unknown value never widens access.
func accessOf(v int) source.Access {
	if v == accessReadWrite {
		return source.ReadWrite
	}
	return source.ReadOnly
}

// shareRow is one row of dav_shares.
type shareRow struct {
	principal string
	kind      string
	access    int
	resource  int64
	publicURI string
	token     string
}

// remotePrincipals starts the principal of a user of another server.
const remotePrincipals = "principals/remote-users/"

// public says whether the row has no local recipient: a public link or a
// federated share. A public link has the owner's principal, access 4 and a
// public URI.
func (s shareRow) public() bool {
	return s.access == accessPublic || s.publicURI != "" || s.federated()
}

// federated says whether the row shares with a user of another server: a
// remote principal, and since Nextcloud 32 a token.
func (s shareRow) federated() bool {
	return s.access != accessPublic && s.publicURI == "" &&
		(s.token != "" || strings.HasPrefix(s.principal, remotePrincipals))
}

func (s shareRow) key() resourceKey { return resourceKey{s.kind, s.resource} }

// resourceKey names a calendar or address book in dav_shares.
type resourceKey struct {
	kind string
	id   int64
}

// collection is the owner and URI of a calendar or address book.
type collection struct {
	principal string
	uri       string
}

// shareRows reads dav_shares in row order.
func (r *Reader) shareRows(ctx context.Context) ([]shareRow, error) {
	// The token column came with Nextcloud 32.
	hasToken, err := r.hasColumn(ctx, "dav_shares", "token")
	if err != nil {
		return nil, err
	}
	token := "NULL"
	if hasToken {
		token = "token"
	}
	var out []shareRow
	err = r.each(ctx, `SELECT principaluri, type, access, resourceid, publicuri, `+token+` FROM {dav_shares} ORDER BY id`, nil,
		func(rows *sql.Rows) error {
			var s shareRow
			var principal, kind, public, token sql.NullString
			var access sql.NullInt64
			if err := scan(rows, &principal, &kind, &access, &s.resource, &public, &token); err != nil {
				return err
			}
			s.principal, s.kind, s.access = principal.String, kind.String, int(access.Int64)
			s.publicURI, s.token = public.String, token.String
			out = append(out, s)
			return nil
		})
	return out, err
}

// collections returns the owner and URI of every calendar and address book,
// including those in the trash bin, by the key dav_shares uses.
func (r *Reader) collections(ctx context.Context) (map[resourceKey]collection, error) {
	out := map[resourceKey]collection{}
	for kind, table := range map[string]string{"calendar": "calendars", "addressbook": "addressbooks"} {
		err := r.each(ctx, `SELECT id, principaluri, uri FROM {`+table+`}`, nil, func(rows *sql.Rows) error {
			var id int64
			var principal, uri sql.NullString
			if err := scan(rows, &id, &principal, &uri); err != nil {
				return err
			}
			out[resourceKey{kind, id}] = collection{principal.String, uri.String}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Shares returns the calendar and address book shares to users and groups
// and the public links, ordered by row id. Rows with access 1 record the
// owner and are left out. A row with access 5 records that a member of a
// group removed a group share for themselves: the member is listed in
// ExcludedMembers of the group shares of that resource they are in, or of
// all of them when group_user does not know the member, as with LDAP
// groups. Shares to other principals, such as teams, are listed by Skipped.
func (r *Reader) Shares(ctx context.Context) ([]source.Share, error) {
	rows, err := r.shareRows(ctx)
	if err != nil {
		return nil, err
	}
	colls, err := r.collections(ctx)
	if err != nil {
		return nil, err
	}
	var out []source.Share
	groupShares := map[resourceKey][]int{}
	var unshared []shareRow
	for _, s := range rows {
		share := source.Share{Kind: source.ResourceKind(s.kind), ResourceID: strconv.FormatInt(s.resource, 10), Access: accessOf(s.access)}
		switch {
		case s.public():
			share.Public, share.Federated = true, s.federated()
			// The target of a public link is the owner.
			share.Target, _ = parsePrincipal(colls[s.key()].principal)
		case s.access == accessOwner:
			continue
		case s.access == accessUnshared:
			unshared = append(unshared, s)
			continue
		default:
			target, err := parsePrincipal(s.principal)
			if err != nil {
				continue
			}
			share.Target = target
			if target.Kind == source.PrincipalGroup {
				groupShares[s.key()] = append(groupShares[s.key()], len(out))
			}
		}
		out = append(out, share)
	}
	if len(unshared) == 0 {
		return out, nil
	}

	members, err := r.groupMembers(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range unshared {
		p, err := parsePrincipal(s.principal)
		if err != nil || p.Kind != source.PrincipalUser {
			continue
		}
		shares := groupShares[s.key()]
		var in []int
		for _, i := range shares {
			if members[out[i].Target.Name][p.Name] {
				in = append(in, i)
			}
		}
		if len(in) == 0 {
			in = shares
		}
		for _, i := range in {
			if !slices.Contains(out[i].ExcludedMembers, p.Name) {
				out[i].ExcludedMembers = append(out[i].ExcludedMembers, p.Name)
				slices.Sort(out[i].ExcludedMembers)
			}
		}
	}
	return out, nil
}

// groupMembers returns the members of each group by group id.
func (r *Reader) groupMembers(ctx context.Context) (map[string]map[string]bool, error) {
	out := map[string]map[string]bool{}
	err := r.each(ctx, `SELECT gid, uid FROM {group_user}`, nil, func(rows *sql.Rows) error {
		var gid, uid string
		if err := scan(rows, &gid, &uid); err != nil {
			return err
		}
		if out[gid] == nil {
			out[gid] = map[string]bool{}
		}
		out[gid][uid] = true
		return nil
	})
	return out, err
}
