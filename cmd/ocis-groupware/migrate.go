package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/LukasHirt/groupkit/store/filestore"

	"github.com/owncloud/ocis-groupware/internal/config"
	"github.com/owncloud/ocis-groupware/internal/migrate"
	"github.com/owncloud/ocis-groupware/internal/migrate/classic"
	"github.com/owncloud/ocis-groupware/internal/migrate/idmap"
	"github.com/owncloud/ocis-groupware/internal/migrate/nextcloud"
	"github.com/owncloud/ocis-groupware/internal/migrate/radicale"
	"github.com/owncloud/ocis-groupware/internal/ocisgraph"
	"github.com/owncloud/ocis-groupware/internal/principals"
)

const migrateUsage = `       ocis-groupware admin [--config <file>] migrate classic --db-type <mysql|postgres>
                    [--db-dsn <dsn>] [--table-prefix <prefix>] [--user <login>]...
                    [--users <file>] [--groups <file>] [--dry-run] [--report-json <file>]

migrate classic copies the calendars, address books, shares and app tokens of a
classic installation into the data directory. It reads the classic database
and writes the data directory itself, so the service must be stopped first:
the data directory allows one process at a time.

  --db-type         mysql (also MariaDB) or postgres
  --db-dsn          mysql: user:pass@tcp(host:3306)/database
                    postgres: postgres://user:pass@host:5432/database
                    Defaults to GROUPWARE_MIGRATE_DB_DSN, which keeps the
                    password out of the process list.
  --table-prefix    the classic dbtableprefix, default oc_
  --user            migrate only this classic user; repeat for several
  --users, --groups CSV files with two columns, classic id and oCIS id, that
                    take precedence over the oCIS lookup
  --dry-run         read everything, write nothing, print what would happen
  --report-json     also write the report as JSON to this file

Classic ids are mapped to oCIS ids with the CSV files and, for the rest, with
the oCIS Graph API using the administrator access token in
GROUPWARE_MIGRATE_OCIS_TOKEN (the address is ocis_url). Running it again
copies only what is new.
`

const nextcloudUsage = `       ocis-groupware admin [--config <file>] migrate nextcloud --db-type <mysql|postgres|sqlite>
                    [--db-dsn <dsn>] [--table-prefix <prefix>] [--user <login>]...
                    [--users <file>] [--groups <file>] [--dry-run] [--report-json <file>]

migrate nextcloud copies the calendars, address books, shares and app
passwords of a Nextcloud installation into the data directory. Like migrate
classic, it needs the service stopped.

  --db-type         mysql (also MariaDB), postgres or sqlite
  --db-dsn          mysql and postgres: as for migrate classic
                    sqlite: the path of the .db file, which is opened
                    read-only
                    Defaults to GROUPWARE_MIGRATE_DB_DSN.
  --table-prefix    the Nextcloud dbtableprefix, default oc_
  --user            migrate only this Nextcloud user id; repeat for several
  --users, --groups CSV files with two columns, Nextcloud id and oCIS id
  --dry-run, --report-json
                    as for migrate classic

Nextcloud ids are mapped to oCIS ids like classic ids, with one addition: a
user whose id is no oCIS username is looked up by e-mail address. Users
found that way get no app passwords. Two Nextcloud users are never put on
one oCIS user. App passwords keep working when GROUPWARE_LEGACY_TOKEN_SECRET
is the secret from the Nextcloud config.php.
`

const radicaleUsage = `       ocis-groupware admin [--config <file>] migrate radicale --storage <dir>
                    [--sharing-type auto|csv|files|none] [--sharing-path <path>]
                    [--groups-folder <name>] [--user <login>]... [--users <file>]
                    [--groups <file>] [--dry-run] [--report-json <file>]

migrate radicale copies the calendars, address books and shares of a Radicale
installation into the data directory. It only reads the storage folder. Like
migrate classic, it needs the service stopped; stop Radicale too, so that no
item is half written while it is read.

  --storage         the filesystem_folder of Radicale's [storage] section,
                    the folder that holds collection-root
  --sharing-type    the type of Radicale's [sharing] section. auto (the
                    default) reads collection-db/sharing.csv or
                    collection-db/files if one exists, and no shares if
                    neither does
  --sharing-path    the database_path of the [sharing] section, if it is not
                    the default; needs --sharing-type csv or files
  --groups-folder   the group_collections_folder of the [group] section,
                    default GROUPS
  --user            migrate only this Radicale user; repeat for several
  --users, --groups CSV files with two columns, Radicale name and oCIS id
  --dry-run, --report-json
                    as for migrate classic

Radicale users are mapped to oCIS ids like classic ids. Radicale has no app
passwords, so devices need a new app password from ocis-groupware.
`

// The sources "migrate" reads.
const (
	sourceClassic   = "classic"
	sourceNextcloud = "nextcloud"
	sourceRadicale  = "radicale"
)

// migrateOptions is a parsed "migrate classic", "migrate nextcloud" or
// "migrate radicale" command line.
type migrateOptions struct {
	// source is sourceClassic, sourceNextcloud or sourceRadicale.
	source      string
	dbType      string
	dsn         string
	tablePrefix string
	users       []string
	usersCSV    string
	groupsCSV   string
	dryRun      bool
	reportJSON  string

	// The Radicale storage folder and where its sharing database is.
	storage      string
	sharingType  radicale.SharingKind
	sharingPath  string
	groupsFolder string
}

// stringList is a flag that can be given more than once.
type stringList []string

func (l *stringList) String() string     { return strings.Join(*l, ",") }
func (l *stringList) Set(v string) error { *l = append(*l, v); return nil }

// parseMigrate parses what follows "migrate".
func parseMigrate(args []string) (*migrateOptions, error) {
	if len(args) == 0 || !slices.Contains([]string{sourceClassic, sourceNextcloud, sourceRadicale}, args[0]) {
		return nil, errors.New(`expected "migrate classic", "migrate nextcloud" or "migrate radicale"`)
	}
	o := migrateOptions{source: args[0]}
	var users stringList
	var sharingType string
	fs := flag.NewFlagSet("migrate "+o.source, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Var(&users, "user", "")
	fs.StringVar(&o.usersCSV, "users", "", "")
	fs.StringVar(&o.groupsCSV, "groups", "", "")
	fs.BoolVar(&o.dryRun, "dry-run", false, "")
	fs.StringVar(&o.reportJSON, "report-json", "", "")
	switch o.source {
	case sourceRadicale:
		fs.StringVar(&o.storage, "storage", "", "")
		fs.StringVar(&sharingType, "sharing-type", string(radicale.SharingAuto), "")
		fs.StringVar(&o.sharingPath, "sharing-path", "", "")
		fs.StringVar(&o.groupsFolder, "groups-folder", "GROUPS", "")
	default:
		prefix := classic.DefaultTablePrefix
		if o.source == sourceNextcloud {
			prefix = nextcloud.DefaultTablePrefix
		}
		fs.StringVar(&o.dbType, "db-type", "", "")
		fs.StringVar(&o.dsn, "db-dsn", "", "")
		fs.StringVar(&o.tablePrefix, "table-prefix", prefix, "")
	}
	if err := fs.Parse(args[1:]); err != nil {
		return nil, err
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	o.users = users
	if o.source == sourceRadicale {
		if err := o.checkRadicale(sharingType); err != nil {
			return nil, err
		}
	} else if err := o.checkDatabase(); err != nil {
		return nil, err
	}
	for _, u := range o.users {
		if strings.TrimSpace(u) == "" {
			return nil, errors.New("--user must not be empty")
		}
	}
	return &o, nil
}

// checkDatabase checks the database flags of classic and Nextcloud and
// falls back to GROUPWARE_MIGRATE_DB_DSN.
func (o *migrateOptions) checkDatabase() error {
	if o.dbType == "" {
		return errors.New("--db-type is required")
	}
	if err := o.checkDriver(); err != nil {
		return err
	}
	if o.dsn == "" {
		o.dsn = os.Getenv("GROUPWARE_MIGRATE_DB_DSN")
	}
	if o.dsn == "" {
		return errors.New("give the database with --db-dsn or GROUPWARE_MIGRATE_DB_DSN")
	}
	return nil
}

// checkRadicale checks the flags of migrate radicale.
func (o *migrateOptions) checkRadicale(sharingType string) error {
	if o.storage == "" {
		return errors.New("--storage is required")
	}
	o.sharingType = radicale.SharingKind(sharingType)
	switch o.sharingType {
	case radicale.SharingAuto, radicale.SharingNone:
		if o.sharingPath != "" {
			return errors.New("--sharing-path needs --sharing-type csv or files")
		}
	case radicale.SharingCSV, radicale.SharingFiles:
	default:
		return fmt.Errorf("--sharing-type must be auto, csv, files or none, not %q", sharingType)
	}
	if o.groupsFolder == "" {
		return errors.New("--groups-folder must not be empty")
	}
	return nil
}

// mapsByEmail says whether a user whose id is no oCIS login is looked up by
// e-mail address. Nextcloud ids are often not the login (LDAP, e-mail
// logins); classic keeps its id-only mapping.
func (o *migrateOptions) mapsByEmail() bool { return o.source == sourceNextcloud }

// checkDriver checks that the source supports the database type.
func (o *migrateOptions) checkDriver() error {
	var err error
	if o.source == sourceNextcloud {
		_, err = nextcloud.ParseDriver(o.dbType)
	} else {
		_, err = classic.ParseDriver(o.dbType)
	}
	return err
}

// openSource opens the database or storage folder of the source.
func (o *migrateOptions) openSource(ctx context.Context) (migrate.Source, io.Closer, error) {
	if o.source == sourceRadicale {
		src, err := radicale.Open(o.storage, radicale.WithSharing(o.sharingType, o.sharingPath), radicale.WithGroupsFolder(o.groupsFolder))
		if err != nil {
			return nil, nil, err
		}
		// The reader holds nothing open.
		return src, io.NopCloser(nil), nil
	}
	if o.source == sourceNextcloud {
		driver, err := nextcloud.ParseDriver(o.dbType)
		if err != nil {
			return nil, nil, err
		}
		src, err := nextcloud.Open(ctx, driver, o.dsn, nextcloud.WithTablePrefix(o.tablePrefix))
		if err != nil {
			return nil, nil, err
		}
		return src, src, nil
	}
	driver, err := classic.ParseDriver(o.dbType)
	if err != nil {
		return nil, nil, err
	}
	src, err := classic.Open(ctx, driver, o.dsn, classic.WithTablePrefix(o.tablePrefix))
	if err != nil {
		return nil, nil, err
	}
	return src, src, nil
}

// noRadicaleAppPasswords is the warning of every Radicale run: devices
// signed in with the Radicale password, which oCIS does not know.
const noRadicaleAppPasswords = "no app passwords in Radicale; devices need a new app password"

// errMigrateProblems is a run that finished with problems in the report. The
// report already names them.
var errMigrateProblems = errors.New("the migration finished with problems, see the report")

// run performs the migration against the data directory of the configuration.
func (o *migrateOptions) run(ctx context.Context, cfg config.Config, stdout, stderr io.Writer) error {
	if cfg.DataDir == "" {
		return errors.New("config: data_dir must be set (GROUPWARE_DATA_DIR)")
	}
	logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))

	mapper, err := o.mapper(cfg)
	if err != nil {
		return err
	}

	// The data directory first: a service that is still running is the
	// likeliest mistake, and it should show before anything else happens.
	st, err := filestore.Open(cfg.DataDir, filestore.WithLogger(logger))
	if err != nil {
		if errors.Is(err, filestore.ErrLocked) {
			return fmt.Errorf("the data directory %s is in use by another process: stop the ocis-groupware service before migrating, since the data directory allows one process at a time (%w)", cfg.DataDir, err)
		}
		return fmt.Errorf("opening data directory %s: %w", cfg.DataDir, err)
	}
	defer func() {
		if err := st.Close(); err != nil {
			logger.Error("closing the file store", "error", err)
		}
	}()

	src, closer, err := o.openSource(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = closer.Close() }()
	if o.mapsByEmail() {
		users, err := src.Users(ctx)
		if err != nil {
			return err
		}
		emails := make(map[string]string, len(users))
		for _, u := range users {
			emails[u.ID] = u.Email
		}
		mapper.SetEmails(emails)
	}

	reg, err := principals.NewRegistry(cfg.DataDir, st, st.OwnerDir, logger,
		principals.WithLegacyTokens(cfg.LegacyTokenSecret, cfg.LegacyTokenTTL))
	if err != nil {
		return err
	}
	shares, err := openShares(st, reg, logger)
	if err != nil {
		return err
	}
	reg.SetShares(shares)

	rep, err := migrate.Run(ctx, migrate.Config{
		Source: src, Mapper: mapper, Store: st, Registry: reg, Shares: shares,
		Users: o.users, DryRun: o.dryRun, LegacyTokensEnabled: cfg.LegacyTokenSecret != "",
		Logger: logger,
	})
	if err != nil {
		return err
	}
	if o.source == sourceRadicale {
		rep.Warnings = append(rep.Warnings, noRadicaleAppPasswords)
	}
	if err := rep.WriteText(stdout); err != nil {
		return err
	}
	if o.reportJSON != "" {
		f, err := os.OpenFile(o.reportJSON, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}
		if err := rep.WriteJSON(f); err != nil {
			_ = f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	if rep.Totals.Problems > 0 {
		return errMigrateProblems
	}
	return nil
}

// mapper builds the id mapper from the CSV files and, when the token is set,
// the oCIS directory.
func (o *migrateOptions) mapper(cfg config.Config) (*idmap.Mapper, error) {
	var opts []idmap.Option
	token := os.Getenv("GROUPWARE_MIGRATE_OCIS_TOKEN")
	if token != "" {
		if cfg.OCISURL == "" {
			return nil, errors.New("config: ocis_url (GROUPWARE_OCIS_URL) must be set to look users up in oCIS")
		}
		graph, err := ocisgraph.New(ocisgraph.Config{BaseURL: cfg.OCISURL, CAFile: cfg.OIDCCAFile})
		if err != nil {
			return nil, err
		}
		opts = append(opts, idmap.WithDirectory(graph, token))
	}
	m := idmap.New(opts...)
	for _, f := range []struct {
		path string
		load func(io.Reader) error
	}{{o.usersCSV, m.LoadUsersCSV}, {o.groupsCSV, m.LoadGroupsCSV}} {
		if f.path == "" {
			continue
		}
		file, err := os.Open(f.path)
		if err != nil {
			return nil, err
		}
		err = f.load(file)
		_ = file.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.path, err)
		}
	}
	if token == "" && o.usersCSV == "" {
		name := map[string]string{sourceClassic: "classic", sourceNextcloud: "Nextcloud", sourceRadicale: "Radicale"}[o.source]
		return nil, errors.New(name + " users cannot be mapped to oCIS: set GROUPWARE_MIGRATE_OCIS_TOKEN to an administrator access token, or give --users with a CSV file")
	}
	return m, nil
}

// runMigrate runs the parsed command and returns the exit code.
func runMigrate(configPath string, o *migrateOptions, stdout, stderr io.Writer) int {
	cfg, err := config.Load(configPath)
	if err == nil {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		err = o.run(ctx, cfg, stdout, stderr)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ocis-groupware:", err)
		return 1
	}
	return 0
}
