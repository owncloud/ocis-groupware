# Reading a Nextcloud database

The package `internal/migrate/nextcloud` reads the data of a Nextcloud
installation from its database. It only issues `SELECT` statements. This page
lists what it assumes about the schema, so an administrator can check an
installation against it before a migration.

## Databases

| Database | Driver | Connection string |
|---|---|---|
| MySQL, MariaDB | `go-sql-driver/mysql` | `user:pass@tcp(host:3306)/dbname` |
| PostgreSQL | `jackc/pgx` | `postgres://user:pass@host:5432/dbname` |
| SQLite | `modernc.org/sqlite`, pure Go | the path of the `.db` file |

A SQLite file is opened read-only and the connection is set to `query_only`, so
the file is not written and no journal file appears next to it. Rows that sit in
the write-ahead log are read.

The tables are expected to carry the prefix `oc_`. An installation with another
`dbtableprefix` sets it explicitly. The reader accepts only letters, digits and
underscores in the prefix.

## Tables and columns

The reader is tested against dumps of Nextcloud 35 and 34 (`test/nextcloud`).
Other releases may have other column sets; the reader selects the columns it
needs by name and does not depend on the others.

| Data | Table | Used columns |
|---|---|---|
| Users | `oc_users`, `oc_accounts` | `uid`, `displayname`; `uid`, `data` |
| User state | `oc_preferences` | `userid`, `appid`, `configkey`, `configvalue` |
| Groups | `oc_groups`, `oc_group_user` | `gid`, `uid` |
| Calendars | `oc_calendars` | `id`, `principaluri`, `uri`, `displayname`, `description`, `calendarcolor`, `timezone`, `calendarorder`, `components`, `transparent`, `deleted_at` |
| Events and tasks | `oc_calendarobjects` | `calendarid`, `calendartype`, `uri`, `calendardata`, `etag`, `componenttype`, `uid`, `size`, `deleted_at` |
| Subscriptions | `oc_calendarsubscriptions` | `principaluri`, `uri`, `source`, `displayname` |
| Address books | `oc_addressbooks` | `id`, `principaluri`, `uri`, `displayname`, `description` |
| Cards | `oc_cards` | `addressbookid`, `uri`, `carddata`, `size` |
| Shares | `oc_dav_shares` | `principaluri`, `type`, `access`, `resourceid`, `publicuri`, `token` |
| App passwords | `oc_authtoken` | `uid`, `name`, `token`, `type`, `last_activity` |
| Delegation | `oc_dav_cal_proxy` | `owner_id`, `proxy_id`, `permissions` |
| Federated calendars | `oc_calendars_federated` | `principaluri`, `uri`, `display_name`, `shared_by`, `remote_url` |
| Out-of-office | `oc_dav_absence` | `user_id`, `first_day`, `last_day`, `status` |

The last three tables, and the `token` column of the shares, were added in later
releases. A table or column that does not exist is treated as empty, and the
other tables must exist.

## Assumptions

- **Principals.** Owners and share recipients are stored as `principals/users/<uid>`,
  `principals/groups/<gid>` or `principals/system/system`. Nextcloud writes the
  group name URL-encoded, so `Team A` is stored as `Team+A`. The reader decodes
  group names and leaves user names as they are. Any other principal, such as a
  team (`principals/circles/...`), is listed in the report and not copied.
- **Generated collections.** The birthday calendar has the URI `contact_birthdays`
  and the system address book belongs to `principals/system/system`. Both are left
  to the caller to skip. The address book of the contactsinteraction app is not
  stored in `oc_addressbooks`.
- **Trash bin.** A calendar with `deleted_at` set and an object with `deleted_at`
  set are in the trash bin. They are not read as data and are listed. Only rows
  with `calendartype` 0 are events of a calendar. Rows with 1 belong to
  subscriptions.
- **Share access.** In `oc_dav_shares.access`, 2 means read-write and 3 means
  read. Any other value is read as read. A row with 1 is the owner and one with 5
  records that a member of a group removed the share for themselves. Neither
  becomes a share. The members with a 5 are named in the report.
- **Public links and federated shares.** A row with access 4 or a public URI is a
  public link. Any other row with a token (Nextcloud 32 and later) or a
  `principals/remote-users/` principal is a share to a user of another server.
- **Shared resources.** `resourceid` is the row id of a calendar or an address
  book, depending on `type` (`calendar` or `addressbook`).
- **Accounts.** The user list comes from `oc_accounts`, which also holds users of
  other backends such as LDAP, and from `oc_users`. The e-mail address and the
  display name are in the JSON of `oc_accounts.data`. A user is disabled when the
  `core` preference `enabled` is not true. A user whose deletion did not finish,
  with the `core` preference `deleted` set to true and no `oc_users` row, is left
  out. Group membership comes from `oc_group_user`.
- **App passwords.** Only rows of type 1 are app passwords. Sessions (0), remote
  wipe tokens (2) and one-time tokens (3) are ignored. The `token` column holds the
  hex SHA-512 of the token followed by the instance secret. The secret is in
  `config.php` as `secret`, not in the database. It is the value for
  `GROUPWARE_LEGACY_TOKEN_SECRET`.
- **Objects.** `calendardata` and `carddata` are returned as stored, byte for
  byte, and streamed row by row.
- **Text.** NULL in a text column is read as empty. The reader expects the
  database to return UTF-8 text.

## Tests

`go test ./internal/migrate/nextcloud` loads the committed dumps into the
databases named by `NEXTCLOUD_TEST_MYSQL_DSN` and `NEXTCLOUD_TEST_POSTGRES_URL`
and skips those database tests when they are unset. The SQLite dump needs no
server. `NEXTCLOUD_REQUIRE_DB=1` turns a missing database into a failure. CI
starts MariaDB and PostgreSQL as service containers and sets all three.

To run them locally:

```
docker run -d --name nextcloud-mariadb -p 127.0.0.1:23307:3306 \
  -e MARIADB_ROOT_PASSWORD=root -e MARIADB_DATABASE=nextcloud mariadb:10.11
docker run -d --name nextcloud-postgres -p 127.0.0.1:25433:5432 \
  -e POSTGRES_PASSWORD=pg -e POSTGRES_DB=nextcloud postgres:16

NEXTCLOUD_TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:23307)/nextcloud' \
NEXTCLOUD_TEST_POSTGRES_URL='postgres://postgres:pg@127.0.0.1:25433/nextcloud?sslmode=disable' \
go test ./internal/migrate/nextcloud
```

The loader drops the tables before it loads, so point it at a scratch database.
How the dumps are made and what they hold is in
[test/nextcloud/README.md](../test/nextcloud/README.md).
