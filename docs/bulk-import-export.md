# Exporting and importing a user's calendars and contacts

`admin export` writes every calendar and address book a user owns to a folder.
`admin import` reads such a folder, or any folder of `.ics` and `.vcf` files, into
a user. Use them to copy one user's data to another user, to take a copy before a
risky change, or to load files that another server exported.

Both commands talk to the running service over the admin socket, so the service
does not stop. That is the difference from `admin migrate`, which opens the data
directory itself and needs the service stopped. See [administration.md](administration.md)
for how the `admin` command finds the socket.

```sh
docker exec <container> /ocis-groupware admin export --user alice /data/alice-export
docker exec <container> /ocis-groupware admin import --user bob /data/alice-export
```

The folder is read and written by the process that runs the command, so with
Docker it has to be a path inside the container. `docker cp` moves it in and out.

## What an export holds

```
alice-export/
  manifest.json
  calendars/
    work-1f2e3d4c.ics
    personal.ics
  addressbooks/
    contacts.vcf
```

Each calendar is one `.ics` file with all its events, each address book one `.vcf`
file with all its cards. Only collections the user owns are exported. Collections
shared with the user are left out, and so are the shares themselves.

File names are lower-case ASCII slugs of the collection name. When the slug does not
spell the name exactly (capital letters, spaces, non-ASCII letters, characters a
file system dislikes), the file name ends in a dash and eight hex digits taken from
the name, so `Work` and `work`, or two names that differ only in how a letter is
encoded, never share a file, even on a file system that ignores case. The real name
is in `manifest.json`.

`manifest.json` lists each collection:

```json
{
  "version": 1,
  "calendars": [
    {"file": "calendars/work-1f2e3d4c.ics", "name": "Work", "display_name": "Work",
     "description": "", "color": "#ff0000", "order": 0}
  ],
  "address_books": [
    {"file": "addressbooks/contacts.vcf", "name": "contacts", "display_name": "Contacts",
     "description": "", "color": "", "order": 0}
  ]
}
```

`file` is relative to the folder. `name` is the collection's name, the one in its
DAV address.

The target folder has to be empty or missing. The command never overwrites a file.

### When an export does not finish

If the connection breaks or the service fails halfway, the files that were
complete stay, and the manifest gets `"incomplete": true`. `admin import` refuses
such a folder. Export again, or pass `--allow-incomplete` to import what it holds.

An object the service stores but cannot parse is left out of the export. The command
names each one, keeps the file and the manifest, and exits with 1, so a script
notices that the copy lacks something.

The same goes for objects that a purge or a client deletes while the export runs.
They are missing from the file, and the command says how many and exits with 1.

## Importing

```sh
ocis-groupware admin import --user <user> [--users <file>] [--dry-run]
                [--report-json <file>] [--allow-incomplete] <dir>
```

`<dir>` is an export, or a flat folder of `.ics` and `.vcf` files. Each file becomes
one collection named after the file. When the folder has `calendars/` or
`addressbooks/` next to other files, those other files are listed in the report
under "Not migrated" and are not read.

A name the service does not accept, such as one with a slash, becomes a slug. If two
names end up equal, the second and later get `-2`, `-3` in the order of the files.
The report lists every such change under Warnings.

`--dry-run` writes nothing and prints what would happen. `--report-json` also
writes the report as JSON to a file (mode 0600). The text report is the same one
`admin migrate` prints.

### Who the user is

`--user` is a username or an oCIS user id. A user who has signed in is found
directly. For one who has not, the service has to know the oCIS id to create the
account the data belongs to. There are two ways:

- `--users <file>`: a CSV file with the username and the oCIS id in two columns, in
  the format described in [classic-user-mapping.md](classic-user-mapping.md). The
  command reads the file itself and sends the id to the service, so the file can
  live on the machine where you run the command.
- `GROUPWARE_MIGRATE_OCIS_TOKEN`: an oCIS administrator's access token. The
  command sends it to the service in an `X-OCIS-Token` header, and the service
  looks the user up in oCIS. The token is never put on a command line.

A disabled user is refused, and so is an oCIS id from `--users` that differs from
the one the service has for the user, or a username that belongs to another user
of the service. Any of these stops the run at the first file, since every other
file would be refused the same way.

Bulk import does not read or record the `migrated_from` entry that `admin migrate`
keeps for a principal. You name the target user yourself.

### What happens to what is already there

- A collection is matched by name. If it does not exist, it is created with the
  display name, description, colour and order from the manifest. If it exists,
  its own settings are kept; only objects are added.
- An object is matched by its UID. One that is already there with the same content
  is left alone and counted as unchanged. One that differs is kept as it is, and the
  report counts it as "different". Nothing is overwritten.
- An object without a UID gets one derived from its content, so running the same
  import again does not add it a second time.
- If a client stores an object with the same UID under another name while the
  import runs, the import counts its copy as failed and does not store it.
- Items that are not events (tasks, for instance) are skipped and counted.
- A single file may be at most 100 MB, and a single object at most 10 MB.

Running the same import twice therefore changes nothing: the second run reports
every object as unchanged.

### Importing into the user the data came from

The service stores events re-encoded, so a stored event rarely matches the exported
text byte for byte. If you import an export into the user it came from, most events
are reported as "different" and the stored copies stay as they are. Nothing is lost
or duplicated. Cards are stored as they arrived and come back unchanged. The report
adds a note when this happens.

This does not affect copying to another user, or loading files from elsewhere.

### Exit code

`import` exits with 1 when the report lists failed collections or failed objects,
for example a refused file or an object over the size limit. An unknown or disabled
user, or a mismatched oCIS id, stops the run. `export` exits with 1 when objects
were left out or deleted while it ran.

## Files from other servers

Any folder of standard `.ics` and `.vcf` files can be imported as a flat folder, for
example calendars saved from another server or an export from a mail client. Put
one collection in each file and name the file after the collection you want.

## Tested

`TestBulkRoundTrip` in `test/stack` exports one user and imports the folder into
another against a running stack, then imports again. It runs in CI and by hand with
`STACK_BULK=true go test -tags stack -run TestBulkRoundTrip ./test/stack/`.
