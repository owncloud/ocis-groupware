// Package nextcloud reads the data of a Nextcloud installation straight from
// its database: users, groups, calendars with their events, address books
// with their cards, calendar subscriptions, shares and app passwords. It reads
// and never writes. MySQL, MariaDB, PostgreSQL and SQLite are supported
// behind the same Reader; a SQLite file is opened read-only.
//
// The DAV app of Nextcloud keeps the SabreDAV tables that classic ownCloud
// has, plus a trash bin, delegation, federation and out-of-office data. The
// package returns what the database holds as package source types and lists
// what those types cannot carry in Skipped. What to skip beyond that, how to
// map users and where data goes is up to the runner in package migrate.
package nextcloud

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	_ "github.com/go-sql-driver/mysql" // registers "mysql"
	_ "github.com/jackc/pgx/v5/stdlib" // registers "pgx"
	_ "modernc.org/sqlite"             // registers "sqlite", pure Go

	"github.com/owncloud/ocis-groupware/internal/migrate/source"
	"github.com/owncloud/ocis-groupware/internal/migrate/sqlquery"
)

// Driver names a supported database.
type Driver string

const (
	// MySQL covers MySQL and MariaDB.
	MySQL    Driver = "mysql"
	Postgres Driver = "postgres"
	SQLite   Driver = "sqlite"
)

// ParseDriver accepts the names an administrator is likely to use, including
// the dbtype values of Nextcloud's config.php (mysql, pgsql, sqlite3).
func ParseDriver(s string) (Driver, error) {
	switch strings.ToLower(s) {
	case "mysql", "mariadb":
		return MySQL, nil
	case "postgres", "postgresql", "pgsql":
		return Postgres, nil
	case "sqlite", "sqlite3":
		return SQLite, nil
	}
	return "", fmt.Errorf("nextcloud: unsupported database %q (use mysql, postgres or sqlite)", s)
}

// DefaultTablePrefix is the table prefix of a Nextcloud installation unless
// its dbtableprefix says otherwise.
const DefaultTablePrefix = "oc_"

// Option configures a Reader.
type Option func(*Reader)

// WithTablePrefix sets the table prefix, for installations that changed
// dbtableprefix.
func WithTablePrefix(p string) Option { return func(r *Reader) { r.prefix = p } }

// Reader reads a Nextcloud database. It is safe for concurrent use and
// implements migrate.Source.
type Reader struct {
	db     *sql.DB
	driver Driver
	prefix string
}

// Open connects to the database and checks the connection. dsn is the
// go-sql-driver DSN for MySQL (user:pass@tcp(host:3306)/db), a PostgreSQL
// URL (postgres://user:pass@host:5432/db) or the path of a SQLite file.
func Open(ctx context.Context, driver Driver, dsn string, opts ...Option) (*Reader, error) {
	r := &Reader{driver: driver, prefix: DefaultTablePrefix}
	for _, o := range opts {
		o(r)
	}
	if !sqlquery.ValidPrefix(r.prefix) {
		return nil, fmt.Errorf("nextcloud: table prefix %q has characters other than letters, digits and underscore", r.prefix)
	}
	var name string
	switch driver {
	case MySQL:
		name = "mysql"
	case Postgres:
		name = "pgx"
	case SQLite:
		name = "sqlite"
		var err error
		if dsn, err = sqliteDSN(dsn); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("nextcloud: unsupported driver %q", driver)
	}
	db, err := sql.Open(name, dsn)
	if err != nil {
		return nil, fmt.Errorf("nextcloud: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("nextcloud: connect: %w", err)
	}
	r.db = db
	return r, nil
}

// sqliteDSN turns the path of a SQLite file into a URI that opens it
// read-only. The file must exist: SQLite would otherwise create it. It is not
// opened as immutable, so rows that Nextcloud committed to the write-ahead
// log are read too.
func sqliteDSN(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("nextcloud: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("nextcloud: %s is a folder, not a SQLite file", path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("nextcloud: %w", err)
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs), RawQuery: "mode=ro&_pragma=query_only(1)"}
	return u.String(), nil
}

// Name says what the Reader reads. The report words its texts with it.
func (r *Reader) Name() string { return "Nextcloud" }

// Close releases the database handle.
func (r *Reader) Close() error {
	if r.db == nil {
		return nil
	}
	return r.db.Close()
}

func (r *Reader) q(query string) string {
	return sqlquery.Expand(query, r.prefix, r.driver == Postgres)
}

// each runs query and calls fn for every row. fn scans the row.
func (r *Reader) each(ctx context.Context, query string, args []any, fn func(*sql.Rows) error) error {
	rows, err := r.db.QueryContext(ctx, r.q(query), args...)
	if err != nil {
		return fmt.Errorf("nextcloud: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("nextcloud: %w", err)
	}
	return nil
}

// hasTable says whether the table exists. Some tables came with later
// Nextcloud versions.
func (r *Reader) hasTable(ctx context.Context, table string) (bool, error) {
	var query string
	switch r.driver {
	case SQLite:
		query = `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`
	case MySQL:
		query = `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?`
	default:
		query = `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = $1`
	}
	var n int
	if err := r.db.QueryRowContext(ctx, query, r.prefix+table).Scan(&n); err != nil {
		return false, fmt.Errorf("nextcloud: look up table %s: %w", r.prefix+table, err)
	}
	return n > 0, nil
}

// hasColumn says whether the table has the column.
func (r *Reader) hasColumn(ctx context.Context, table, column string) (bool, error) {
	rows, err := r.db.QueryContext(ctx, r.q(`SELECT * FROM {`+table+`} WHERE 1 = 0`))
	if err != nil {
		return false, fmt.Errorf("nextcloud: %w", err)
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		return false, fmt.Errorf("nextcloud: %w", err)
	}
	return slices.ContainsFunc(cols, func(c string) bool { return strings.EqualFold(c, column) }), nil
}

// eachOptional is each for a table that older versions do not have. A
// missing table has no rows.
func (r *Reader) eachOptional(ctx context.Context, table, query string, fn func(*sql.Rows) error) error {
	ok, err := r.hasTable(ctx, table)
	if err != nil || !ok {
		return err
	}
	return r.each(ctx, query, nil, fn)
}

// parsePrincipal parses a principal URI. Nextcloud writes the name of a
// group principal with PHP's urlencode (apps/dav/lib/DAV/GroupPrincipalBackend.php),
// so a group "Team A" is principals/groups/Team+A. User principals hold
// the user id as it is.
func parsePrincipal(uri string) (source.Principal, error) {
	p, err := source.ParsePrincipal(uri)
	if err != nil || p.Kind != source.PrincipalGroup {
		return p, err
	}
	if name, err := url.QueryUnescape(p.Name); err == nil {
		p.Name = name
	}
	return p, nil
}

// scan scans the current row, with the package's prefix on errors.
func scan(rows *sql.Rows, dest ...any) error {
	if err := rows.Scan(dest...); err != nil {
		return fmt.Errorf("nextcloud: %w", err)
	}
	return nil
}

// enabledValue reads a boolean preference the way Nextcloud does: only 1,
// true, yes and on are true.
func enabledValue(v string) bool {
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// account is the part of accounts.data the reader uses.
type account struct {
	DisplayName struct {
		Value any `json:"value"`
	} `json:"displayname"`
	Email struct {
		Value any `json:"value"`
	} `json:"email"`
}

// Users returns the accounts, ordered by id. Users of the database backend
// are in users; accounts lists every user Nextcloud has seen, so users of
// other backends such as LDAP come from there, except those whose deletion
// did not finish (core preference deleted). The e-mail address is the
// one in accounts. A user is disabled when the core preference enabled is
// not true.
func (r *Reader) Users(ctx context.Context) ([]source.User, error) {
	disabled, deleted := map[string]bool{}, map[string]bool{}
	err := r.each(ctx, `SELECT userid, configkey, configvalue FROM {preferences}
		WHERE appid = 'core' AND configkey IN ('enabled', 'deleted')`, nil, func(rows *sql.Rows) error {
		var id, key string
		var v sql.NullString
		if err := scan(rows, &id, &key, &v); err != nil {
			return err
		}
		if key == "enabled" {
			disabled[id] = !enabledValue(v.String)
		} else {
			// Set while a deletion runs (lib/private/User/User.php, delete()).
			deleted[id] = v.String == "true"
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	byID := map[string]*source.User{}
	err = r.each(ctx, `SELECT uid, displayname FROM {users}`, nil, func(rows *sql.Rows) error {
		var u source.User
		var name sql.NullString
		if err := scan(rows, &u.ID, &name); err != nil {
			return err
		}
		u.DisplayName = name.String
		byID[u.ID] = &u
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = r.each(ctx, `SELECT uid, data FROM {accounts}`, nil, func(rows *sql.Rows) error {
		var id string
		var data sql.NullString
		if err := scan(rows, &id, &data); err != nil {
			return err
		}
		var a account
		_ = json.Unmarshal([]byte(data.String), &a) // a broken entry has no e-mail
		u, ok := byID[id]
		if !ok && deleted[id] {
			return nil
		}
		if !ok {
			u = &source.User{ID: id}
			u.DisplayName, _ = a.DisplayName.Value.(string)
			byID[id] = u
		}
		u.Email, _ = a.Email.Value.(string)
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]source.User, 0, len(byID))
	for _, u := range byID {
		u.Enabled = !disabled[u.ID]
		out = append(out, *u)
	}
	slices.SortFunc(out, func(a, b source.User) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// Groups returns the groups with their members, ordered by id. Members that
// the group tables list but no account matches are still returned.
func (r *Reader) Groups(ctx context.Context) ([]source.Group, error) {
	var out []source.Group
	idx := map[string]int{}
	err := r.each(ctx, `SELECT gid FROM {groups} ORDER BY gid`, nil, func(rows *sql.Rows) error {
		var g source.Group
		if err := scan(rows, &g.ID); err != nil {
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
		if err := scan(rows, &gid, &uid); err != nil {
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

// Calendars returns the calendars that are not in the trash bin, ordered
// by row id. Calendars of principals other than users, groups and the
// system, such as rooms, are left out and listed by Skipped.
func (r *Reader) Calendars(ctx context.Context) ([]source.Calendar, error) {
	var out []source.Calendar
	err := r.each(ctx, `SELECT id, principaluri, uri, displayname, description, calendarcolor, timezone, calendarorder, components, transparent
		FROM {calendars} WHERE deleted_at IS NULL ORDER BY id`, nil, func(rows *sql.Rows) error {
		var c source.Calendar
		var id int64
		var principal, uri, name, desc, color, tz, comps sql.NullString
		var transparent int
		if err := scan(rows, &id, &principal, &uri, &name, &desc, &color, &tz, &c.Order, &comps, &transparent); err != nil {
			return err
		}
		owner, err := parsePrincipal(principal.String)
		if err != nil {
			return nil
		}
		c.ID, c.Owner, c.URI = strconv.FormatInt(id, 10), owner, uri.String
		c.DisplayName, c.Description, c.Color, c.Timezone = name.String, desc.String, color.String, tz.String
		c.Transparent = transparent != 0
		if comps.String != "" {
			c.Components = strings.Split(comps.String, ",")
		}
		out = append(out, c)
		return nil
	})
	return out, err
}

// CalendarObjects calls fn for each object of the calendar that is not in
// the trash bin, in row order, without holding them all in memory. A
// non-nil error from fn stops the read and is returned.
func (r *Reader) CalendarObjects(ctx context.Context, calendarID string, fn func(source.Object) error) error {
	id, err := strconv.ParseInt(calendarID, 10, 64)
	if err != nil {
		return fmt.Errorf("nextcloud: calendar id %q: %w", calendarID, err)
	}
	// calendartype 1 marks the cached objects of a subscription, whose id
	// is in calendarid too.
	return r.each(ctx, `SELECT uri, calendardata, etag, componenttype, uid, size
		FROM {calendarobjects} WHERE calendarid = ? AND calendartype = 0 AND deleted_at IS NULL ORDER BY id`,
		[]any{id}, func(rows *sql.Rows) error {
			var o source.Object
			var uri, etag, typ, uid sql.NullString
			if err := scan(rows, &uri, &o.Data, &etag, &typ, &uid, &o.Size); err != nil {
				return err
			}
			o.URI, o.ETag, o.Type, o.UID = uri.String, etag.String, typ.String, uid.String
			return fn(o)
		})
}

// AddressBooks returns the address books, ordered by row id. The system
// address book, which lists all users, belongs to the system principal.
func (r *Reader) AddressBooks(ctx context.Context) ([]source.AddressBook, error) {
	var out []source.AddressBook
	err := r.each(ctx, `SELECT id, principaluri, uri, displayname, description FROM {addressbooks} ORDER BY id`, nil, func(rows *sql.Rows) error {
		var b source.AddressBook
		var id int64
		var principal, uri, name, desc sql.NullString
		if err := scan(rows, &id, &principal, &uri, &name, &desc); err != nil {
			return err
		}
		owner, err := parsePrincipal(principal.String)
		if err != nil {
			return nil
		}
		b.ID, b.Owner, b.URI = strconv.FormatInt(id, 10), owner, uri.String
		b.DisplayName, b.Description = name.String, desc.String
		out = append(out, b)
		return nil
	})
	return out, err
}

// Cards calls fn for each card of the address book, in row order.
func (r *Reader) Cards(ctx context.Context, addressBookID string, fn func(source.Card) error) error {
	id, err := strconv.ParseInt(addressBookID, 10, 64)
	if err != nil {
		return fmt.Errorf("nextcloud: address book id %q: %w", addressBookID, err)
	}
	return r.each(ctx, `SELECT uri, carddata, size FROM {cards} WHERE addressbookid = ? ORDER BY id`,
		[]any{id}, func(rows *sql.Rows) error {
			var c source.Card
			var uri sql.NullString
			if err := scan(rows, &uri, &c.Data, &c.Size); err != nil {
				return err
			}
			c.URI = uri.String
			return fn(c)
		})
}

// Subscriptions returns the calendar subscriptions, ordered by row id.
func (r *Reader) Subscriptions(ctx context.Context) ([]source.Subscription, error) {
	var out []source.Subscription
	err := r.each(ctx, `SELECT principaluri, uri, source, displayname
		FROM {calendarsubscriptions} ORDER BY id`, nil, func(rows *sql.Rows) error {
		var s source.Subscription
		var principal, uri, src, name sql.NullString
		if err := scan(rows, &principal, &uri, &src, &name); err != nil {
			return err
		}
		owner, err := parsePrincipal(principal.String)
		if err != nil {
			return nil
		}
		s.Owner, s.URI, s.Source, s.DisplayName = owner, uri.String, src.String, name.String
		out = append(out, s)
		return nil
	})
	return out, err
}

// permanentToken is the type of an app password. Sessions (0), remote wipe
// tokens (2) and one-time tokens (3) are in the same table.
const permanentToken = 1

// AppTokens returns the app passwords, ordered by row id. Digest is
// sha512(token . secret), with the secret of config.php.
func (r *Reader) AppTokens(ctx context.Context) ([]source.AppToken, error) {
	var out []source.AppToken
	err := r.each(ctx, `SELECT uid, name, token, last_activity FROM {authtoken} WHERE type = ? ORDER BY id`,
		[]any{permanentToken}, func(rows *sql.Rows) error {
			var t source.AppToken
			var last sql.NullInt64
			if err := scan(rows, &t.User, &t.Name, &t.Digest, &last); err != nil {
				return err
			}
			t.LastActivity = sqlquery.UnixTime(last)
			out = append(out, t)
			return nil
		})
	return out, err
}
