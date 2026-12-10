// Package classic reads the data of a classic ownCloud 10 installation
// straight from its database: users, groups, calendars with their events,
// address books with their cards, calendar subscriptions, shares and app
// tokens. It reads and never writes. MySQL, MariaDB and PostgreSQL are
// supported behind the same Reader.
//
// The package returns what the database holds as package source types and
// decides nothing about it. What to skip, how to map users and where data
// goes is up to the runner in package migrate.
package classic

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	_ "github.com/go-sql-driver/mysql" // registers "mysql"
	_ "github.com/jackc/pgx/v5/stdlib" // registers "pgx"

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
	"github.com/owncloud/ocis-groupware/internal/migrate/sqlquery"
)

// Driver names a supported database.
type Driver string

const (
	// MySQL covers MySQL and MariaDB.
	MySQL    Driver = "mysql"
	Postgres Driver = "postgres"
)

// ParseDriver accepts the names an administrator is likely to use, including
// the classic configuration's own (mysql, pgsql).
func ParseDriver(s string) (Driver, error) {
	switch strings.ToLower(s) {
	case "mysql", "mariadb":
		return MySQL, nil
	case "postgres", "postgresql", "pgsql":
		return Postgres, nil
	}
	return "", fmt.Errorf("classic: unsupported database %q (use mysql or postgres; export SQLite and Oracle installations to MariaDB first)", s)
}

// DefaultTablePrefix is the table prefix of a classic installation unless
// its configuration says otherwise.
const DefaultTablePrefix = "oc_"

// Option configures a Reader.
type Option func(*Reader)

// WithTablePrefix sets the table prefix, for installations that changed
// dbtableprefix.
func WithTablePrefix(p string) Option { return func(r *Reader) { r.prefix = p } }

// Reader reads a classic database. It is safe for concurrent use and
// implements migrate.Source.
type Reader struct {
	db     *sql.DB
	driver Driver
	prefix string
}

// Open connects to the database and checks the connection. dsn is the
// go-sql-driver DSN for MySQL (user:pass@tcp(host:3306)/db) or a PostgreSQL
// URL (postgres://user:pass@host:5432/db).
func Open(ctx context.Context, driver Driver, dsn string, opts ...Option) (*Reader, error) {
	name := "mysql"
	switch driver {
	case MySQL:
	case Postgres:
		name = "pgx"
	default:
		return nil, fmt.Errorf("classic: unsupported driver %q", driver)
	}
	db, err := sql.Open(name, dsn)
	if err != nil {
		return nil, fmt.Errorf("classic: %w", err)
	}
	r, err := NewReader(db, driver, opts...)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("classic: connect: %w", err)
	}
	return r, nil
}

// NewReader wraps an open database handle. Close closes the handle.
func NewReader(db *sql.DB, driver Driver, opts ...Option) (*Reader, error) {
	r := &Reader{db: db, driver: driver, prefix: DefaultTablePrefix}
	for _, o := range opts {
		o(r)
	}
	if !sqlquery.ValidPrefix(r.prefix) {
		return nil, fmt.Errorf("classic: table prefix %q has characters other than letters, digits and underscore", r.prefix)
	}
	return r, nil
}

// Name says what the Reader reads. The report words its texts with it.
func (r *Reader) Name() string { return "classic" }

// Skipped returns nothing: the runner knows what to leave out of a classic
// installation.
func (r *Reader) Skipped(context.Context) ([]source.Skipped, error) { return nil, nil }

// Close releases the database handle.
func (r *Reader) Close() error {
	if r.db == nil {
		return nil
	}
	return r.db.Close()
}

// q expands {name} to the prefixed table name and ? to the driver's
// placeholder.
func (r *Reader) q(query string) string {
	return sqlquery.Expand(query, r.prefix, r.driver == Postgres)
}

func (r *Reader) query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	rows, err := r.db.QueryContext(ctx, r.q(query), args...)
	if err != nil {
		return nil, fmt.Errorf("classic: %w", err)
	}
	return rows, nil
}

// each runs query and calls fn for every row. fn scans the row.
func (r *Reader) each(ctx context.Context, query string, args []any, fn func(*sql.Rows) error) error {
	rows, err := r.query(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("classic: %w", err)
	}
	return nil
}

// Users returns the accounts, ordered by id.
func (r *Reader) Users(ctx context.Context) ([]source.User, error) {
	var out []source.User
	err := r.each(ctx, `SELECT user_id, display_name, email, state FROM {accounts} ORDER BY user_id`, nil, func(rows *sql.Rows) error {
		var u source.User
		var name, mail sql.NullString
		var state int
		if err := rows.Scan(&u.ID, &name, &mail, &state); err != nil {
			return err
		}
		u.DisplayName, u.Email = name.String, mail.String
		// 0 is an account that has not signed in yet, 1 is enabled.
		u.Enabled = state == 0 || state == 1
		out = append(out, u)
		return nil
	})
	return out, err
}

// Groups returns the groups with their members, ordered by id. Members that
// the group tables list but no account matches are still returned.
func (r *Reader) Groups(ctx context.Context) ([]source.Group, error) {
	var out []source.Group
	idx := map[string]int{}
	err := r.each(ctx, `SELECT gid FROM {groups} ORDER BY gid`, nil, func(rows *sql.Rows) error {
		var g source.Group
		if err := rows.Scan(&g.ID); err != nil {
			return err
		}
		idx[g.ID] = len(out)
		out = append(out, g)
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = r.each(ctx, `SELECT gid, uid FROM {group_user} ORDER BY gid, uid`, nil, func(rows *sql.Rows) error {
		var gid, uid string
		if err := rows.Scan(&gid, &uid); err != nil {
			return err
		}
		i, ok := idx[gid]
		if !ok {
			idx[gid] = len(out)
			i = len(out)
			out = append(out, source.Group{ID: gid})
		}
		out[i].Members = append(out[i].Members, uid)
		return nil
	})
	return out, err
}

// Calendars returns every calendar, ordered by row id.
func (r *Reader) Calendars(ctx context.Context) ([]source.Calendar, error) {
	var out []source.Calendar
	err := r.each(ctx, `SELECT id, principaluri, uri, displayname, description, calendarcolor, timezone, calendarorder, components, transparent
		FROM {calendars} ORDER BY id`, nil, func(rows *sql.Rows) error {
		var c source.Calendar
		var id int64
		var principal string
		var name, desc, color, tz, comps sql.NullString
		var transparent int
		if err := rows.Scan(&id, &principal, &c.URI, &name, &desc, &color, &tz, &c.Order, &comps, &transparent); err != nil {
			return err
		}
		c.ID = strconv.FormatInt(id, 10)
		owner, err := source.ParsePrincipal(principal)
		if err != nil {
			return fmt.Errorf("calendar %d: %w", id, err)
		}
		c.Owner, c.DisplayName, c.Description, c.Color, c.Timezone = owner, name.String, desc.String, color.String, tz.String
		c.Transparent = transparent != 0
		if comps.String != "" {
			c.Components = strings.Split(comps.String, ",")
		}
		out = append(out, c)
		return nil
	})
	return out, err
}

// CalendarObjects calls fn for each object of the calendar, in row order,
// without holding them all in memory. A non-nil error from fn stops the
// read and is returned.
func (r *Reader) CalendarObjects(ctx context.Context, calendarID string, fn func(source.Object) error) error {
	id, err := strconv.ParseInt(calendarID, 10, 64)
	if err != nil {
		return fmt.Errorf("classic: calendar id %q: %w", calendarID, err)
	}
	return r.each(ctx, `SELECT uri, calendardata, etag, componenttype, uid, size
		FROM {calendarobjects} WHERE calendarid = ? ORDER BY id`, []any{id}, func(rows *sql.Rows) error {
		var o source.Object
		var etag, typ, uid sql.NullString
		if err := rows.Scan(&o.URI, &o.Data, &etag, &typ, &uid, &o.Size); err != nil {
			return err
		}
		o.ETag, o.Type, o.UID = etag.String, typ.String, uid.String
		return fn(o)
	})
}

// AddressBooks returns every address book, ordered by row id. The system
// address book, which lists all users, belongs to the system principal.
func (r *Reader) AddressBooks(ctx context.Context) ([]source.AddressBook, error) {
	var out []source.AddressBook
	err := r.each(ctx, `SELECT id, principaluri, uri, displayname, description FROM {addressbooks} ORDER BY id`, nil, func(rows *sql.Rows) error {
		var b source.AddressBook
		var id int64
		var principal string
		var name, desc sql.NullString
		if err := rows.Scan(&id, &principal, &b.URI, &name, &desc); err != nil {
			return err
		}
		b.ID = strconv.FormatInt(id, 10)
		owner, err := source.ParsePrincipal(principal)
		if err != nil {
			return fmt.Errorf("address book %d: %w", id, err)
		}
		b.Owner, b.DisplayName, b.Description = owner, name.String, desc.String
		out = append(out, b)
		return nil
	})
	return out, err
}

// Cards calls fn for each card of the address book, in row order.
func (r *Reader) Cards(ctx context.Context, addressBookID string, fn func(source.Card) error) error {
	id, err := strconv.ParseInt(addressBookID, 10, 64)
	if err != nil {
		return fmt.Errorf("classic: address book id %q: %w", addressBookID, err)
	}
	return r.each(ctx, `SELECT uri, carddata, size FROM {cards} WHERE addressbookid = ? ORDER BY id`,
		[]any{id}, func(rows *sql.Rows) error {
			var c source.Card
			if err := rows.Scan(&c.URI, &c.Data, &c.Size); err != nil {
				return err
			}
			return fn(c)
		})
}

// Subscriptions returns the calendar subscriptions, ordered by row id.
func (r *Reader) Subscriptions(ctx context.Context) ([]source.Subscription, error) {
	var out []source.Subscription
	err := r.each(ctx, `SELECT principaluri, uri, source, displayname
		FROM {calendarsubscriptions} ORDER BY id`, nil, func(rows *sql.Rows) error {
		var s source.Subscription
		var principal string
		var src, name sql.NullString
		if err := rows.Scan(&principal, &s.URI, &src, &name); err != nil {
			return err
		}
		owner, err := source.ParsePrincipal(principal)
		if err != nil {
			return fmt.Errorf("subscription %q: %w", s.URI, err)
		}
		s.Owner, s.Source, s.DisplayName = owner, src.String, name.String
		out = append(out, s)
		return nil
	})
	return out, err
}

// accessFromClassic maps the access column. Classic stores 2 for read-write
// and 3 for read-only; anything else is treated as read-only so that an
// unknown value never widens access.
func accessFromClassic(v int) source.Access {
	if v == 2 {
		return source.ReadWrite
	}
	return source.ReadOnly
}

// Shares returns the calendar and address book shares, ordered by row id.
func (r *Reader) Shares(ctx context.Context) ([]source.Share, error) {
	var out []source.Share
	err := r.each(ctx, `SELECT id, principaluri, type, access, resourceid, publicuri FROM {dav_shares} ORDER BY id`, nil, func(rows *sql.Rows) error {
		var s source.Share
		var id, resource int64
		var principal, kind string
		var access int
		var public sql.NullString
		if err := rows.Scan(&id, &principal, &kind, &access, &resource, &public); err != nil {
			return err
		}
		target, err := source.ParsePrincipal(principal)
		if err != nil {
			return fmt.Errorf("share %d: %w", id, err)
		}
		s.Kind, s.Target, s.Access = source.ResourceKind(kind), target, accessFromClassic(access)
		s.ResourceID, s.Public = strconv.FormatInt(resource, 10), public.String != ""
		out = append(out, s)
		return nil
	})
	return out, err
}

// permanentToken is the type value of an app password. Browser sessions are
// stored in the same table with type 0.
const permanentToken = 1

// AppTokens returns the app passwords, ordered by row id.
func (r *Reader) AppTokens(ctx context.Context) ([]source.AppToken, error) {
	var out []source.AppToken
	err := r.each(ctx, `SELECT uid, name, token, last_activity FROM {authtoken} WHERE type = ? ORDER BY id`,
		[]any{permanentToken}, func(rows *sql.Rows) error {
			var t source.AppToken
			var last sql.NullInt64
			if err := rows.Scan(&t.User, &t.Name, &t.Digest, &last); err != nil {
				return err
			}
			t.LastActivity = sqlquery.UnixTime(last)
			out = append(out, t)
			return nil
		})
	return out, err
}
