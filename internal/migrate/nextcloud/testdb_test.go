package nextcloud

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
)

// The tests that read a real Nextcloud database use the dumps in
// test/nextcloud/dumps. The SQLite file is read as it is. The MariaDB and
// PostgreSQL dumps are loaded into the databases named here; without them
// those variants are skipped, unless NEXTCLOUD_REQUIRE_DB is set, which CI
// does.
//
//	NEXTCLOUD_TEST_MYSQL_DSN      user:pass@tcp(127.0.0.1:3306)/nextcloud
//	NEXTCLOUD_TEST_POSTGRES_URL   postgres://user:pass@127.0.0.1:5432/nextcloud
//
// Both MariaDB dumps go into the same database, one after the other.
const (
	envMySQL    = "NEXTCLOUD_TEST_MYSQL_DSN"
	envPostgres = "NEXTCLOUD_TEST_POSTGRES_URL"
	envRequire  = "NEXTCLOUD_REQUIRE_DB"
)

// dump is one dump of test/nextcloud/dumps, named <major>-<database>.
type dump struct {
	name   string
	driver Driver
	env    string
}

var dumps = []dump{
	{"35-sqlite", SQLite, ""},
	{"35-mariadb", MySQL, envMySQL},
	{"35-postgres", Postgres, envPostgres},
	{"34-mariadb", MySQL, envMySQL},
}

func dumpPath(name string) string {
	return filepath.Join("..", "..", "..", "test", "nextcloud", "dumps", name)
}

// fixtureInfo is the description next to a dump.
type fixtureInfo struct {
	Version   string `json:"version"`
	Secret    string `json:"secret"`
	AppTokens []struct {
		User   string `json:"user"`
		Name   string `json:"name"`
		Token  string `json:"token"`
		Digest string `json:"sha512"`
	} `json:"app_tokens"`
	Rows map[string]int `json:"rows"`
	// Calendars is keyed by principal URI and calendar URI.
	Calendars map[string]struct {
		Objects        int `json:"objects"`
		TrashedObjects int `json:"trashed_objects"`
		InTrash        int `json:"in_trash"`
	} `json:"calendars"`
}

func readFixture(t *testing.T, name string) fixtureInfo {
	t.Helper()
	raw, err := os.ReadFile(dumpPath(name + ".json"))
	if err != nil {
		t.Fatal(err)
	}
	var f fixtureInfo
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// dbMu serialises the loads: the MariaDB dumps share one database.
var dbMu sync.Mutex

// eachDump runs fn once for every dump, with a Reader on it. The SQLite
// file is copied first, so a bug cannot change the checked-in file.
func eachDump(t *testing.T, fn func(t *testing.T, r *Reader, fx fixtureInfo)) {
	t.Helper()
	for _, d := range dumps {
		t.Run(d.name, func(t *testing.T) {
			dsn := ""
			if d.driver == SQLite {
				raw, err := os.ReadFile(dumpPath(d.name + ".db"))
				if err != nil {
					t.Fatal(err)
				}
				dsn = filepath.Join(t.TempDir(), "owncloud.db")
				if err := os.WriteFile(dsn, raw, 0o600); err != nil {
					t.Fatal(err)
				}
			} else {
				dsn = os.Getenv(d.env)
				if dsn == "" {
					if os.Getenv(envRequire) != "" {
						t.Fatalf("%s is required but not set", d.env)
					}
					t.Skip("no database configured")
				}
				dbMu.Lock()
				defer dbMu.Unlock()
				if err := loadDump(d, dsn); err != nil {
					t.Fatal(err)
				}
			}
			if d.driver == SQLite {
				if err := addRows(d.driver, "sqlite", dsn); err != nil {
					t.Fatal(err)
				}
			}
			r, err := Open(context.Background(), d.driver, dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = r.Close() }()
			fn(t, r, readFixture(t, d.name))
		})
	}
}

// loadDump empties the database and loads the dump into it.
func loadDump(d dump, dsn string) error {
	raw, err := os.ReadFile(dumpPath(d.name + ".sql"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if d.driver == Postgres {
		conn, err := pgconn.Connect(ctx, dsn)
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close(ctx) }()
		if _, err := conn.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public").ReadAll(); err != nil {
			return err
		}
		if _, err = conn.Exec(ctx, strings.ReplaceAll(string(raw), "\r\n", "\n")).ReadAll(); err != nil {
			return err
		}
		_ = conn.Close(ctx)
		return addRows(d.driver, "pgx", dsn)
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return err
	}
	cfg.MultiStatements = true
	c, err := mysql.NewConnector(cfg)
	if err != nil {
		return err
	}
	db := sql.OpenDB(c)
	defer func() { _ = db.Close() }()
	// Drop every table, so that none of an earlier dump is left over.
	rows, err := db.QueryContext(ctx, "SHOW TABLES")
	if err != nil {
		return err
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			return err
		}
		tables = append(tables, name)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, table := range tables {
		if _, err := db.ExecContext(ctx, "DROP TABLE IF EXISTS `"+strings.ReplaceAll(table, "`", "``")+"`"); err != nil {
			return err
		}
	}
	if _, err = db.ExecContext(ctx, string(raw)); err != nil {
		return err
	}
	return addRows(d.driver, "mysql", dsn)
}

// addRows adds what the seeded instances do not have: a federated calendar
// and an out-of-office period, which need a second server and the
// absence UI. The reader's queries of those tables then run on every
// database.
func addRows(driver Driver, name, dsn string) error {
	db, err := sql.Open(name, dsn)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	for _, q := range []string{
		`INSERT INTO oc_calendars_federated (display_name, uri, principaluri, remote_url, token, shared_by, shared_by_display_name, components, permissions)
			VALUES ('Partner', 'partner_shared_by_x', 'principals/users/bob', 'https://other.invalid/remote.php/dav/remote-calendars/abc', 't0k3n', 'x@other.invalid', 'X', 'VEVENT', 1)`,
		`INSERT INTO oc_dav_absence (user_id, first_day, last_day, status, message) VALUES ('carol', '2026-12-21', '2027-01-04', 'Holidays', 'Back in January')`,
	} {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("%s: %w", driver, err)
		}
	}
	return nil
}
