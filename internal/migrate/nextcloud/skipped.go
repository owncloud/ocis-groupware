package nextcloud

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
)

// onlyUsers is the reason for data of a principal that is not a user,
// group or the system, such as a room, a resource or a team. The runner
// gives the same reason for data of groups.
const onlyUsers = "only users own data here"

// Skipped lists what the database holds and the source types cannot carry,
// in this order: per calendar, the calendar or its objects in the trash bin
// and calendars of other principals; subscriptions and address books of
// other principals; shares to other principals; calendar delegations;
// federated calendars; out-of-office periods. The tables of the last three
// came with later versions; a missing one has no entries.
//
// The birthday calendars, the system address book, subscriptions and public
// links are returned by the other methods, and the runner lists them.
func (r *Reader) Skipped(ctx context.Context) ([]source.Skipped, error) {
	var out []source.Skipped
	add := func(s source.Skipped) { out = append(out, s) }

	err := r.each(ctx, `SELECT c.principaluri, c.uri, c.deleted_at,
			COUNT(o.id), SUM(CASE WHEN o.deleted_at IS NULL THEN 0 ELSE 1 END)
		FROM {calendars} c LEFT JOIN {calendarobjects} o ON o.calendarid = c.id AND o.calendartype = 0
		GROUP BY c.id, c.principaluri, c.uri, c.deleted_at ORDER BY c.id`, nil, func(rows *sql.Rows) error {
		var principal, uri sql.NullString
		var deleted, objects, trashed sql.NullInt64
		if err := scan(rows, &principal, &uri, &deleted, &objects, &trashed); err != nil {
			return err
		}
		owner, known := ownerName(principal.String)
		switch {
		case deleted.Valid:
			add(source.Skipped{What: "calendar in the trash bin", Owner: owner, Name: uri.String,
				Detail: countObjects(objects.Int64) + "; restore the calendar in Nextcloud first to migrate it"})
		case !known:
			add(source.Skipped{What: "calendar", Owner: owner, Name: uri.String, Detail: onlyUsers})
		case trashed.Int64 == 1:
			add(source.Skipped{What: "objects in the trash bin", Owner: owner, Name: uri.String,
				Detail: "1 object; restore it in Nextcloud first to migrate it"})
		case trashed.Int64 > 1:
			add(source.Skipped{What: "objects in the trash bin", Owner: owner, Name: uri.String,
				Detail: countObjects(trashed.Int64) + "; restore them in Nextcloud first to migrate them"})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, c := range []struct{ what, table string }{{"subscription", "calendarsubscriptions"}, {"address book", "addressbooks"}} {
		err := r.each(ctx, `SELECT principaluri, uri FROM {`+c.table+`} ORDER BY id`, nil, func(rows *sql.Rows) error {
			var principal, uri sql.NullString
			if err := scan(rows, &principal, &uri); err != nil {
				return err
			}
			if owner, known := ownerName(principal.String); !known {
				add(source.Skipped{What: c.what, Owner: owner, Name: uri.String, Detail: onlyUsers})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	if err := r.skippedShares(ctx, add); err != nil {
		return nil, err
	}

	err = r.eachOptional(ctx, "dav_cal_proxy", `SELECT owner_id, proxy_id, permissions FROM {dav_cal_proxy} ORDER BY id`, func(rows *sql.Rows) error {
		var owner, proxy string
		var perms sql.NullInt64
		if err := scan(rows, &owner, &proxy, &perms); err != nil {
			return err
		}
		o, _ := ownerName(owner)
		p, _ := ownerName(proxy)
		add(source.Skipped{What: "calendar delegation", Owner: o, Name: p, Detail: proxyRights(perms.Int64) + "; set it up again in the new service"})
		return nil
	})
	if err != nil {
		return nil, err
	}

	err = r.eachOptional(ctx, "calendars_federated", `SELECT principaluri, uri, display_name, shared_by, remote_url
		FROM {calendars_federated} ORDER BY id`, func(rows *sql.Rows) error {
		var principal, uri, name, by, remote sql.NullString
		if err := scan(rows, &principal, &uri, &name, &by, &remote); err != nil {
			return err
		}
		owner, _ := ownerName(principal.String)
		n := name.String
		if n == "" {
			n = uri.String
		}
		add(source.Skipped{What: "federated calendar", Owner: owner, Name: n, Detail: "shared by " + by.String + " from " + remote.String})
		return nil
	})
	if err != nil {
		return nil, err
	}

	err = r.eachOptional(ctx, "dav_absence", `SELECT user_id, first_day, last_day, status FROM {dav_absence} ORDER BY id`, func(rows *sql.Rows) error {
		var user, first, last, status sql.NullString
		if err := scan(rows, &user, &first, &last, &status); err != nil {
			return err
		}
		add(source.Skipped{What: "out-of-office", Owner: user.String, Name: first.String + " to " + last.String, Detail: status.String})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// skippedShares lists the shares to principals other than users and groups,
// such as teams (circles).
func (r *Reader) skippedShares(ctx context.Context, add func(source.Skipped)) error {
	rows, err := r.shareRows(ctx)
	if err != nil {
		return err
	}
	var colls map[resourceKey]collection
	for _, s := range rows {
		if s.public() || s.access == accessOwner || s.access == accessUnshared {
			continue
		}
		if _, err := parsePrincipal(s.principal); err == nil {
			continue
		}
		if colls == nil {
			if colls, err = r.collections(ctx); err != nil {
				return err
			}
		}
		c := colls[s.key()]
		owner, _ := ownerName(c.principal)
		add(source.Skipped{What: "share", Owner: owner, Name: c.uri, Detail: "to " + s.principal + "; only users and groups can receive a share"})
	}
	return nil
}

// ownerName returns the name of a user, group or the system principal, the
// group name decoded, and the whole URI with false for any other.
func ownerName(principal string) (string, bool) {
	p, err := parsePrincipal(principal)
	if err != nil {
		return principal, false
	}
	return p.Name, true
}

func countObjects(n int64) string {
	if n == 1 {
		return "1 object"
	}
	return fmt.Sprintf("%d objects", n)
}

// proxyRights words the permissions of a delegation: 1 is read, 2 is write.
func proxyRights(p int64) string {
	switch p {
	case 1:
		return "read"
	case 2:
		return "write"
	case 3:
		return "read and write"
	}
	return fmt.Sprintf("permissions %d", p)
}
