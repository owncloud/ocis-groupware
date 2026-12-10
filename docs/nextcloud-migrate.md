# The Nextcloud migrate command

`ocis-groupware admin migrate nextcloud` copies the calendars, address books,
shares and app passwords of a Nextcloud installation into the data directory of
the service. It reads the Nextcloud database directly. Nothing is changed on the
Nextcloud side. [migration.md](migration.md) is the guide for the whole move
around it. The command works like [the classic one](classic-migrate.md), and this
page lists where it differs.

```
ocis-groupware admin [--config <file>] migrate nextcloud --db-type <mysql|postgres|sqlite>
    [--db-dsn <dsn>] [--table-prefix <prefix>] [--user <uid>]...
    [--users <file>] [--groups <file>] [--dry-run] [--report-json <file>]
```

## Stop the service first

The command opens the data directory itself and writes to it, which the file
store allows for one process at a time. While the service runs, the command
refuses to start and says so. Stop the service, migrate, start it again. It needs
the same `GROUPWARE_DATA_DIR` or `--config` as the service, and write access to
the directory.

## What you need

- The Nextcloud database. MySQL, MariaDB, PostgreSQL and SQLite work. A read-only
  database user is enough, and a SQLite file is opened read-only, so it is never
  written, not even a journal. The schema the command assumes is in
  [nextcloud-database.md](nextcloud-database.md).
- A way to map Nextcloud ids to oCIS ids: `GROUPWARE_MIGRATE_OCIS_TOKEN` set to an
  administrator's access token (the command asks `ocis_url`, which defaults to the
  issuer), or CSV files given with `--users` and `--groups`.
- `GROUPWARE_LEGACY_TOKEN_SECRET`, in the environment of the service that runs
  afterwards, set to the `secret` value in the Nextcloud `config.php`. Without it,
  imported app passwords are stored but never sign in. The command warns when the
  secret is not set where it runs.

The database address comes from `--db-dsn` or, to keep the password out of the
process list, from `GROUPWARE_MIGRATE_DB_DSN`. MySQL uses
`user:pass@tcp(host:3306)/database`, PostgreSQL uses
`postgres://user:pass@host:5432/database`, and SQLite takes the path of the `.db`
file (`--db-type sqlite --db-dsn /var/www/nextcloud/data/owncloud.db`). Stop
Nextcloud, or put it into maintenance mode, before you copy or read a SQLite file
that it may still write. `--table-prefix` is needed only when the Nextcloud
`dbtableprefix` is not `oc_`.

## How users are mapped

For each Nextcloud user the command looks for an oCIS user in this order:

1. The `--users` file. An entry wins over everything else.
2. The Nextcloud user id as the oCIS username.
3. The user's e-mail address, as the oCIS `mail`. This is tried only when no oCIS
   user has the id as username. An address that belongs to several oCIS users is
   not guessed. The user is reported as unmapped with the reason
   `more than one match`.

Nextcloud users can set their own e-mail address, and two accounts can have the
same one. A match by address is therefore treated with care:

- A user matched by e-mail gets their calendars, address books and shares, but
  not their app passwords. Those would let whoever set the address sign in to the
  oCIS user's account. The report lists these users under
  `Users matched to oCIS by e-mail address`, and their devices need a new app
  password.
- An address that leads to an oCIS user whose username is the id of another
  Nextcloud user is not taken. The user is reported as unmapped.

Groups are mapped by the `--groups` file, then by display name.

The `--users` file has two columns, the Nextcloud id and the oCIS id. A first line
`nextcloud_id,ocis_id`, blank lines and lines starting with `#` are skipped. An
id that appears twice is an error.

```
nextcloud_id,ocis_id
alice,4c510ada-c86b-4815-8820-42cdf82c3d51
```

Two Nextcloud users never share one oCIS user. When several users of a run map to
the same one and exactly one of them was found by the `--users` file or by
username, that user is migrated. The others came by e-mail address and are
skipped with the reason
`the e-mail address leads to the oCIS user of <user>; give the right oCIS id in a --users file`.
In any other case all of them are skipped, with the reason
`maps to the same oCIS user as <others>; give each the right oCIS id in a --users file`.
Shares to skipped users are skipped too. Fix the `--users` file and run again.
The dry run shows these cases before anything is written.

The principal also records which Nextcloud user it was migrated from. A later
run, for example with `--user`, treats any other Nextcloud user who maps to the
same oCIS user as unmapped, with the reason
`the oCIS user was migrated from Nextcloud user <user> already`. That holds for
the users being migrated and for the recipients of their shares, so neither
their data nor a share to them reaches the first user. A recipient whose oCIS
user has no principal in the service yet is not checked, and the share is
written. The JSON report lists the oCIS id of every migrated user.

With Nextcloud's LDAP backend the user id is often an internal name, such as a
UUID, and not the login. The command reads that internal id, which is not an oCIS
username, so the e-mail fallback or a `--users` file is needed. The fallback
catches those whose address is the same in both systems, without their app
passwords. For the rest, and to keep the app passwords, write the pairs into a
`--users` file.

## What is copied

For every enabled Nextcloud user that maps to an oCIS user:

- A principal with the Nextcloud user id as username and the owner
  `migrated-<oCIS user id>`. It has no subject until the user signs in with a
  token for the first time, which binds it. Until then the user can sign in with an
  app password. No default calendar or address book is created for it, and it has
  no group memberships: those come with the first sign-in, from oCIS.
- Their calendars and address books with URIs, names, descriptions, colours,
  order and time zone, and every event and contact byte for byte. The ETags
  differ, since the service derives them from the content, so clients do one full
  resync.
- Their permanent app passwords (`authtoken` rows of type 1), with the same names.
  The password a device holds keeps working, and after its first use it becomes an
  ordinary app password. One that was never used expires after 180 days. Browser
  sessions and other token types are not copied.
  As in the classic migration, an imported token works for
  `GROUPWARE_IDENTITY_MAX_AGE` (30 days by default) after the import, and after
  that only once the user has opened oCIS Web or otherwise signed in with a token.
- The shares of their collections, as grants to the oCIS user or group the
  recipient maps to. Read-write becomes read-write and read-only becomes read. Any
  other access value becomes read, so an unknown value never widens access. A share
  to a group reaches the members of the oCIS group through the memberships their
  own sign-in recorded. The report lists the groups that were matched to an oCIS
  group by display name, not by the `--groups` file.

Group names in Nextcloud principals are stored URL-encoded, and the command
decodes them, so a group `Team A` is found as `Team A`.

A calendar that holds events and tasks is copied without the tasks. They are
counted in the report. A calendar that holds only tasks is not created, and the
report lists it as a task list with its number of tasks. The service stores
events only. When tasks are supported, a later run creates those calendars.

### A group share a member removed

In Nextcloud a member of a group can remove a share that came through the group,
for themselves only. The service cannot exclude one member of a group. The share
is copied to the whole group, so that everyone else keeps access, and the report
names every member who had removed it. Check those entries in the dry run, and
remove the share for those members in the service if it matters.

### Several sources, one secret

Only one `GROUPWARE_LEGACY_TOKEN_SECRET` can be set. If you migrate from a classic
installation and from Nextcloud into the same data directory, the tokens of one of
them cannot sign in. The command warns, per user, when the user already holds
imported app passwords that were never used and do not come from the source being
read. The tokens are imported anyway. A warning can also appear on a rerun of the
same source when an unused app password was deleted or regenerated in Nextcloud
between the runs, because its old digest is then no longer the one the command
sees. In that case it is harmless.

## What is not copied

The report lists these:

- Public links and shares to users of another server (federated shares).
- Calendar subscriptions, with their source address.
- Calendars that Nextcloud shares in from another server (`calendars_federated`).
- The birthday calendar and the system address book, which Nextcloud generates.
- The trash bin: deleted calendars, and events and contacts in it. Restore what
  you want in Nextcloud before the run.
- Calendar delegation (`dav_cal_proxy`), which says who may write to a user's
  calendars. Set it up again in the new service.
- Out-of-office periods (`dav_absence`).
- Shares to anything but users and groups, such as teams (circles).
- Calendars and address books owned by a group, the system or another principal.
- Objects the service does not hold: tasks in a calendar, and objects that are
  not valid iCalendar or vCard. They are counted and named in the report.
- Users and groups without an oCIS counterpart, and disabled accounts. Their data
  is skipped and they are listed.

Account passwords are not migrated either. Devices that signed in with the account
password need an app password. Files, Deck, Talk and the other Nextcloud apps are
outside the scope of the command.

The service does not hide the details of private or confidential events
(`CLASS:PRIVATE`, `CLASS:CONFIDENTIAL`) from the people a calendar is shared
with, as Nextcloud does. They see the whole event. Before migrating, look at the
shared calendars that hold such events.

With `--user`, entries that belong to groups or the system are listed only on a
run for everyone.

## Running it

Start with a dry run. It reads everything, writes nothing and prints what a real
run would do:

```
GROUPWARE_MIGRATE_OCIS_TOKEN=... GROUPWARE_MIGRATE_DB_DSN=... \
  ocis-groupware admin migrate nextcloud --db-type mysql --dry-run
```

Then run it without `--dry-run`. `--user alice` limits a run to one Nextcloud user
id, and can be repeated. The recipients of that user's shares are still mapped, so
the shares are written even when the recipient is migrated in a later run. Shares
from other users to alice are written when their owner is migrated.

The report is printed as text. `--report-json <file>` also writes it as JSON. The
exit code is 1 when the report lists problems, such as an object that could not be
written, and the text says which. Copying goes at the speed of the disk, because
the file store flushes each write.

## Running it again

A rerun adds only what is new. Principals are matched by oCIS id, collections by
name, objects by name and content, and shares by recipient. An app password that
was never used is found by its digest, and one that was used by its name.
Nothing is overwritten or deleted: an object that differs from the Nextcloud copy,
because someone edited it in the new service, is kept and counted as different in
the report. The properties of a collection that already exists are not changed.

## Tested versions

The reader is tested against dumps of Nextcloud 35.0.3 on MariaDB 10.11,
PostgreSQL 16 and SQLite, and of Nextcloud 34.0.6 on MariaDB 10.11, with the
Calendar and Contacts apps installed. The dumps and the script that makes them are
in `test/nextcloud`. Other versions may work, and the reader selects the columns it
needs by name. The tables for calendar delegation, federated calendars and
out-of-office exist only in newer releases, and a missing one is treated as empty.

What CI cannot check is the quirks of Apple, DAVx5, Thunderbird or Evolution
against a migrated instance, which are for a manual check, and a Nextcloud with an
LDAP backend.
