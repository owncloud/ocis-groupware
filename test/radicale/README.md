# Radicale test servers

This directory holds two Radicale servers with seeded calendars and contacts,
and the storage folders copied out of them. Tests that read a Radicale
installation use the copies, so they run without Docker. The compose file and
the seeding script exist to regenerate them.

## Version

Radicale 3.9.3, the newest release in December 2026, installed with `pip`
into `python:3.13-slim`. Set `RADICALE_VERSION` to build another release.

Radicale also publishes an image, `ghcr.io/kozea/radicale:3.9.3`. The fixture
does not use it because the Docker daemon on the machine that produced the
storage folders could not pull from ghcr.io (the registry answered "denied").
The image installs the same PyPI release, so the stored data would be the
same; it runs as user 1000 and keeps its data in `/var/lib/radicale`, which
the configuration here already uses.

| Folder | Radicale | `[sharing] type` |
|---|---|---|
| `storage/csv` | 3.9.3 | `csv` |
| `storage/none` | 3.9.3 | `none` |

`storage/none` stands for older installations and those that never turned
sharing on: it has no `collection-db` folder.

## Seeded data

Both servers get the same collections through CalDAV and CardDAV:

- alice: `personal` (three events: a plain one, one with non-ASCII text in
  several fields and a folded line, and a weekly one with a moved
  occurrence), `work` (two events and a task), `tasks` (two tasks only) and
  the address book `contacts` (two cards, one with a non-ASCII name).
- bob: the calendar `projects` (one event) and the address book `contacts`
  (one card).
- carol: the calendar `personal` (one event). The tests give carol no oCIS
  account.
- the group `team` (alice and bob): the calendar `team-cal` (one event) under
  `GROUPS/dGVhbQ==`, `dGVhbQ==` being "team" in base64.

Radicale parses each uploaded item and stores it as it writes it out again,
with CRLF line ends.

The csv server also gets shares, created through Radicale's sharing API
(`POST /.sharing/v1/<map|token>/<hook>`, see `SHARING.md` in the Radicale
source):

- alice/work to bob, read-write, accepted by bob;
- alice/work to the group team, read-only;
- bob/projects to alice, read-write, accepted by alice;
- alice/contacts to bob, never enabled by alice;
- a public link (token) to alice/personal.

## Files

- `compose.yml`: the two servers, `radicale-csv` on port 18100 and
  `radicale-none` on port 18101 (override with `RADICALE_CSV_PORT` and
  `RADICALE_NONE_PORT`). The compose project is `radicale-fixture`.
- `config/`: the Radicale configuration, the users (`htpasswd` with plain
  passwords), the group file (`htgroup`) and the rights file. The passwords
  are throwaway values for this fixture only.
- `seed.sh`: seeds both servers over HTTP, stops them and copies their
  storage folders to `storage/csv` and `storage/none`.
- `storage/`: the copies, as Radicale wrote them, minus its caches
  (`.Radicale.cache`) and lock file (`.Radicale.lock`). Radicale rebuilds
  both when it needs them, and the migration skips them anyway (the reader
  tests cover that). `.gitattributes` keeps git from changing line ends.

## Regenerating

```
rm -r test/radicale/storage
task radicale:up
task radicale:seed
task radicale:down
```

Seeding needs fresh servers (`down` removes them) and refuses to overwrite
existing storage folders. The public link gets a new random token and the
shares new timestamps on every run, so regenerate only when the seeded data or
the Radicale version changes, then run the tests
(`go test ./cmd/ocis-groupware/ -run Radicale`) and update the golden report
with `-update` if the expected change shows.

## Group folders

Radicale does not create the folder of a group (`GROUPS/<base64 name>`)
itself; its documentation says to create it by hand. The rights file of the
fixture lets members of team create it with `MKCOL`, so the seeding stays on
Radicale's HTTP interface.
