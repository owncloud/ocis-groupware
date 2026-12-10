# The Radicale migrate command

`ocis-groupware admin migrate radicale` copies the calendars, address books and
shares of a Radicale installation into the data directory of the service. It reads
Radicale's storage folder directly and changes nothing in it.
[migration.md](migration.md) is the guide for the whole move. The command works like
[the classic one](classic-migrate.md), and this page lists where it differs.

```
ocis-groupware admin [--config <file>] migrate radicale --storage <dir>
    [--sharing-type auto|csv|files|none] [--sharing-path <path>]
    [--groups-folder <name>] [--user <login>]... [--users <file>]
    [--groups <file>] [--dry-run] [--report-json <file>]
```

## Stop the service first, and Radicale too

The command opens the data directory itself and writes to it, which the file store
allows for one process at a time. While the service runs, the command refuses to
start and says so. Stop the service, migrate, start it again. It needs the same
`GROUPWARE_DATA_DIR` or `--config` as the service, and write access to the
directory.

The storage folder is only read. Stopping Radicale before the run is still
recommended: Radicale writes an item in several steps, and a copy taken while a
client saves can catch one half written.

## What you need

- Read access to the storage folder, the `filesystem_folder` of Radicale's
  `[storage]` section. It is the folder that holds `collection-root`. When you run
  the command in a container, mount the folder into it, read-only is enough.
- A way to map Radicale names to oCIS ids: `GROUPWARE_MIGRATE_OCIS_TOKEN` set to an
  administrator's access token (the command asks `ocis_url`, which defaults to the
  issuer), or CSV files given with `--users` and `--groups`.

## How users are mapped

For each Radicale user the command looks for an oCIS user in this order:

1. The `--users` file. An entry wins over everything else.
2. The Radicale user name, which is the folder name in `collection-root`, as the
   oCIS username.

There is no e-mail fallback. A Radicale user that matches nothing is skipped and
listed. Groups are mapped by the `--groups` file, then by display name, so the
Radicale group `team` becomes the oCIS group `team`. The report lists the groups
matched by name, so you can check that they hold the people you expect.

Two Radicale users never share one oCIS user. When several users of a run map to
the same oCIS user, through the `--users` file or their user names, none of them is
migrated, with the reason
`maps to the same oCIS user as <others>; give each the right oCIS id in a --users file`.
Shares to them are skipped too. The principal also records which Radicale user it
was migrated from. A later run, for example with `--user`, treats any other Radicale
user who maps to the same oCIS user as unmapped, with the reason
`the oCIS user was migrated from Radicale user <user> already`. Neither their data
nor a share to them reaches the first user.

The `--users` and `--groups` files have two columns, the Radicale name and the oCIS
id. A first line `radicale_name,ocis_id`, blank lines and lines starting with `#`
are skipped. A name that appears twice is an error.

## What is copied

For every Radicale user that maps to an oCIS user:

- A principal with the Radicale user name as username and the owner
  `migrated-<oCIS user id>`. It has no subject until the user signs in with a token
  for the first time, which binds it.
- Their calendars and address books with names, descriptions, colours and order,
  and every event and contact byte for byte. The ETags differ, since the service
  derives them from the content, so clients do one full resync.
- The shares of their collections, as grants to the oCIS user or group the recipient
  maps to. A share is copied when its permissions contain `r` or `i`. With `w` as
  well it becomes read-write, otherwise read. A share to a group reaches the members
  of the oCIS group through the memberships their own sign-in recorded.

A calendar that holds events and tasks is copied without the tasks, which are
counted in the report. A calendar that holds only tasks is not created, and the
report lists it as a task list with its number of tasks. The service stores events
only. When tasks are supported, a later run creates those calendars.

## What is not copied

The report lists these:

- Public links (token shares). The report names the calendar or address book, and
  you create the link again in the new service if it is still needed.
- Shares that are disabled, because the owner never enabled them or the recipient
  never accepted. They are listed with the reason.
- Shares that show the recipient free/busy time only (`f` without `r` or `i`,
  Radicale 3.8.2 and later). The service has no free/busy-only grant, so share the
  calendar again if the recipient needs it. A share without any read permission is
  listed too.
- Calendars and address books owned by a group (the `GROUPS` folder). Share them
  with the group again in the new service.
- Calendar subscriptions of Radicale 3.x.
- Rights rules. Radicale's `[rights]` section keeps its rules outside the storage
  folder, so the command cannot know what they allowed. The report always says so,
  also on a run for one user. Look at your rights file and recreate the sharing it
  gave as shares in the new service.
- Objects the service does not hold, such as tasks in a calendar and files that are
  not valid iCalendar or vCard. They are counted and named in the report.
- Users and groups without an oCIS counterpart. Their data is skipped and they are
  listed.

Radicale has no app passwords, and its passwords are not migrated. The report says
"no app passwords in Radicale; devices need a new app password". After the move
every user signs in to oCIS, creates an app password (see App passwords in the
README) and enters it in the calendar and contacts apps, with the new address. The
old address is not served, since Radicale's URLs differ from the service's.

## The sharing database

Radicale 3.7 and later keep shares in a sharing database, set by the `type` option
of the `[sharing]` section. `--sharing-type` tells the command which one:

- `auto`, the default, looks in `collection-db` inside the storage folder. It reads
  `sharing.csv` if that exists, the `files` folder if that exists, and no shares if
  neither does. If both exist it stops and asks you to name one.
- `csv` reads `collection-db/sharing.csv`.
- `files` reads the folder `collection-db/files`. Radicale writes each share there
  as a Python pickle. The command decodes the format itself and never runs the
  contents of a file, so a changed file cannot execute code.
- `none` reads no shares. Use it for older Radicale versions and for installations
  that never turned sharing on.

If the `database_path` option of the `[sharing]` section moved the database, pass
the file (csv) or folder (files) with `--sharing-path`. It needs `--sharing-type csv`
or `files`. Mount it into the container as well when you run in one.

`--groups-folder` names the folder that holds the collections of groups. Radicale
calls it `group_collections_folder` and defaults to `GROUPS`. Set the flag only when
the installation changed it, otherwise that folder is read as a user.

## Running it

Start with a dry run. It reads everything, writes nothing and prints what a real run
would do:

```
GROUPWARE_MIGRATE_OCIS_TOKEN=... \
  ocis-groupware admin migrate radicale --storage /var/lib/radicale/collections --dry-run
```

Then run it without `--dry-run`. `--user alice` limits a run to one Radicale user and
can be repeated. The recipients of that user's shares are still mapped, so the
shares are written even when the recipient is migrated in a later run.

The report is printed as text. `--report-json <file>` also writes it as JSON. The
exit code is 1 when the report lists problems, such as an object that could not be
written, and the text says which.

## Running it again

A rerun adds only what is new. Principals are matched by oCIS id, collections by
name, objects by name and content, and shares by recipient. Nothing is overwritten or
deleted: an object that differs from the Radicale copy, because someone edited it in
the new service, is kept and counted as different in the report. The properties of a
collection that already exists are not changed.

## Tested versions

The reader is tested against the storage folders of Radicale 3.9.3, with a sharing
database of type `csv` and without one. The folders and the script that makes them
are in `test/radicale`. The `files` type is covered by files written with Python's
pickle for each protocol. Subscriptions are covered by the reader's unit tests only.
Other versions may work; the reader follows the layout and the sharing database of
the 3.9 source.

The stack test `TestMigrateRadicale` runs both folders against oCIS in CI. Each run
starts from an empty data volume and fresh oCIS users. It checks that the migration
refuses to run next to the service, that a dry run writes nothing, the totals of the
report, and what alice, bob and a member of the group see over DAV afterwards,
including that a read-only share refuses writes. Real calendar and contacts apps are
not part of it.
