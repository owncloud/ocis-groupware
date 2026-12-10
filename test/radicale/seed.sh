#!/usr/bin/env bash
# Seeds the fresh Radicale servers of compose.yml through Radicale's own
# interfaces only: CalDAV and CardDAV for collections and items, and the
# sharing API (POST /.sharing/v1/...) for shares. Then it stops the servers
# and copies their storage folders, without Radicale's caches and lock file,
# to storage/csv (with a sharing database) and storage/none (without one).
#
# Start the servers first, see compose.yml and README.md. Seeding needs fresh
# servers: down -v removes the old data.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
compose=(docker compose -f "$here/compose.yml")
project=radicale-fixture
csv_port=${RADICALE_CSV_PORT:-18100}
none_port=${RADICALE_NONE_PORT:-18101}

# The throwaway passwords of config/users.
pw() {
  case $1 in
  alice) echo alice-pass-5d1e ;;
  bob) echo bob-pass-8a2c ;;
  carol) echo carol-pass-3f9b ;;
  esac
}

# req <port> <user> <method> <path> [curl args...] prints the HTTP status.
req() {
  local port=$1 user=$2 method=$3 path=$4
  shift 4
  curl -s -o /dev/null -w '%{http_code}' -u "$user:$(pw "$user")" -X "$method" "$@" "http://localhost:$port$path"
}

# expect <status...> -- <port> <user> <method> <path> [curl args...] fails
# unless the request answers with one of the statuses.
expect() {
  local want=()
  while [ "$1" != "--" ]; do
    want+=("$1")
    shift
  done
  shift
  local got
  got=$(req "$@")
  for w in "${want[@]}"; do
    [ "$got" = "$w" ] && return 0
  done
  echo "$3 $4 as $2 on port $1 answered $got, want ${want[*]}" >&2
  exit 1
}

# mkcalendar <port> <user> <path> <name> <description> <color> <components...>
mkcalendar() {
  local port=$1 user=$2 path=$3 name=$4 desc=$5 color=$6
  shift 6
  local comps=""
  for c in "$@"; do
    comps="$comps<C:comp name=\"$c\"/>"
  done
  expect 201 -- "$port" "$user" MKCALENDAR "$path" -H 'Content-Type: application/xml; charset=utf-8' --data-binary @- <<EOF
<?xml version="1.0" encoding="utf-8"?>
<C:mkcalendar xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:I="http://apple.com/ns/ical/">
  <D:set><D:prop>
    <D:displayname>$name</D:displayname>
    <C:calendar-description>$desc</C:calendar-description>
    <I:calendar-color>$color</I:calendar-color>
    <C:supported-calendar-component-set>$comps</C:supported-calendar-component-set>
  </D:prop></D:set>
</C:mkcalendar>
EOF
}

# mkaddressbook <port> <user> <path> <name> <description>
mkaddressbook() {
  local port=$1 user=$2 path=$3 name=$4 desc=$5
  expect 201 -- "$port" "$user" MKCOL "$path" -H 'Content-Type: application/xml; charset=utf-8' --data-binary @- <<EOF
<?xml version="1.0" encoding="utf-8"?>
<D:mkcol xmlns:D="DAV:" xmlns:CR="urn:ietf:params:xml:ns:carddav">
  <D:set><D:prop>
    <D:resourcetype><D:collection/><CR:addressbook/></D:resourcetype>
    <D:displayname>$name</D:displayname>
    <CR:addressbook-description>$desc</CR:addressbook-description>
  </D:prop></D:set>
</D:mkcol>
EOF
}

# put <port> <user> <path> <content type>; the item comes on stdin with LF
# line ends and is sent with CRLF, as clients do.
put() {
  awk '{ printf "%s\r\n", $0 }' | {
    expect 201 -- "$1" "$2" PUT "$3" -H "Content-Type: $4; charset=utf-8" --data-binary @-
  }
}

event() {
  local uid=$1 summary=$2 start=$3 end=$4
  cat <<EOF
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//ocis-groupware//radicale fixture//EN
BEGIN:VEVENT
UID:$uid
DTSTAMP:20261201T090000Z
DTSTART:$start
DTEND:$end
SUMMARY:$summary
END:VEVENT
END:VCALENDAR
EOF
}

task() {
  cat <<EOF
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//ocis-groupware//radicale fixture//EN
BEGIN:VTODO
UID:$1
DTSTAMP:20261201T090000Z
SUMMARY:$2
STATUS:NEEDS-ACTION
END:VTODO
END:VCALENDAR
EOF
}

card() {
  cat <<EOF
BEGIN:VCARD
VERSION:3.0
UID:$1
FN:$2
N:$3
EMAIL:$4
END:VCARD
EOF
}

seed_dav() {
  local p=$1

  mkcalendar "$p" alice /alice/personal/ Personal "Alice's own appointments" '#3a87adff' VEVENT
  event radicale-standup Standup 20261214T090000Z 20261214T091500Z | put "$p" alice /alice/personal/standup.ics text/calendar
  # Non-ASCII text, folded lines and CRLF line ends.
  cat <<'EOF' | put "$p" alice /alice/personal/cafe.ics text/calendar
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//ocis-groupware//radicale fixture//EN
BEGIN:VEVENT
UID:radicale-cafe
DTSTAMP:20261201T090000Z
DTSTART:20261215T150000Z
DTEND:20261215T160000Z
SUMMARY:Café with Zoë in Köln
LOCATION:Café Schöne Aussicht, Straße 1
DESCRIPTION:Kaffee und Kuchen – über das Jahr reden. Ein langer Text, der d
 ie Zeile umbricht: äöüß €.
END:VEVENT
END:VCALENDAR
EOF
  cat <<'EOF' | put "$p" alice /alice/personal/weekly.ics text/calendar
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//ocis-groupware//radicale fixture//EN
BEGIN:VEVENT
UID:radicale-weekly
DTSTAMP:20261201T090000Z
DTSTART:20261216T100000Z
DTEND:20261216T110000Z
RRULE:FREQ=WEEKLY;COUNT=6
SUMMARY:Weekly review
END:VEVENT
BEGIN:VEVENT
UID:radicale-weekly
DTSTAMP:20261201T090000Z
RECURRENCE-ID:20261223T100000Z
DTSTART:20261223T140000Z
DTEND:20261223T150000Z
SUMMARY:Weekly review (moved)
END:VEVENT
END:VCALENDAR
EOF

  # A calendar with events and tasks, and one with tasks only.
  mkcalendar "$p" alice /alice/work/ Work "Shared with the team" '#ff8800ff' VEVENT VTODO
  event radicale-review "Design review" 20261217T130000Z 20261217T140000Z | put "$p" alice /alice/work/review.ics text/calendar
  event radicale-planning Planning 20261218T080000Z 20261218T090000Z | put "$p" alice /alice/work/planning.ics text/calendar
  task radicale-report "Write the report" | put "$p" alice /alice/work/report.ics text/calendar
  mkcalendar "$p" alice /alice/tasks/ Tasks "" '#00aa00ff' VTODO
  task radicale-milk "Buy milk" | put "$p" alice /alice/tasks/milk.ics text/calendar
  task radicale-taxes "File taxes" | put "$p" alice /alice/tasks/taxes.ics text/calendar

  mkaddressbook "$p" alice /alice/contacts/ Contacts "Alice's contacts"
  card radicale-card-bob "Bob Builder" "Builder;Bob;;;" bob@example.org | put "$p" alice /alice/contacts/bob.vcf text/vcard
  card radicale-card-zoe "Zoë Müller" "Müller;Zoë;;;" zoe@example.org | put "$p" alice /alice/contacts/zoe.vcf text/vcard

  mkcalendar "$p" bob /bob/projects/ Projects "Bob's projects" '#aa00aaff' VEVENT
  event radicale-kickoff Kickoff 20261221T100000Z 20261221T110000Z | put "$p" bob /bob/projects/kickoff.ics text/calendar
  mkaddressbook "$p" bob /bob/contacts/ Contacts ""
  card radicale-card-alice "Alice Liddell" "Liddell;Alice;;;" alice@example.org | put "$p" bob /bob/contacts/alice.vcf text/vcard

  # carol has no oCIS account in the tests.
  mkcalendar "$p" carol /carol/personal/ Personal "" '#888888ff' VEVENT
  event radicale-dentist Dentist 20261222T080000Z 20261222T083000Z | put "$p" carol /carol/personal/dentist.ics text/calendar

  # A collection of the group team. Radicale does not create the group
  # folder itself; the rights file lets members of team create it.
  expect 201 -- "$p" alice MKCOL /GROUPS/
  expect 201 -- "$p" alice MKCOL /GROUPS/dGVhbQ==/
  mkcalendar "$p" alice /GROUPS/dGVhbQ==/team-cal/ "Team calendar" "" '#0000ffff' VEVENT
  event radicale-offsite Offsite 20261228T090000Z 20261228T170000Z | put "$p" alice /GROUPS/dGVhbQ==/team-cal/offsite.ics text/calendar
}

# share <user> <type> <hook> <json> calls the sharing API of the csv server.
share() {
  local out
  out=$(curl -s -u "$1:$(pw "$1")" -H 'Content-Type: application/json' -H 'Accept: application/json' \
    -d "$4" "http://localhost:$csv_port/.sharing/v1/$2/$3")
  grep -q '"Status": "success"' <<<"$out" || {
    echo "sharing $2/$3 as $1 failed: $out" >&2
    exit 1
  }
}

seed_shares() {
  # alice/work to bob, read-write; bob accepts.
  share alice map create '{"PathOrToken": "/bob/alice-work/", "PathMapped": "/alice/work/", "User": "bob", "Permissions": "rw", "Enabled": true, "Hidden": false}'
  share bob map update '{"PathOrToken": "/bob/alice-work/", "Enabled": true, "Hidden": false}'
  # alice/work to the group team, read-only.
  share alice map create '{"PathOrToken": "/{user}/team-work/", "PathMapped": "/alice/work/", "User": ":team", "Permissions": "r", "Enabled": true, "Hidden": false}'
  # bob/projects to alice, read-write; alice accepts.
  share bob map create '{"PathOrToken": "/alice/bob-projects/", "PathMapped": "/bob/projects/", "User": "alice", "Permissions": "rw", "Enabled": true, "Hidden": false}'
  share alice map update '{"PathOrToken": "/alice/bob-projects/", "Enabled": true, "Hidden": false}'
  # alice/contacts to bob, but alice never enabled it.
  share alice map create '{"PathOrToken": "/bob/alice-contacts/", "PathMapped": "/alice/contacts/", "User": "bob", "Permissions": "r", "Enabled": false, "Hidden": false}'
  # A public link to alice/personal.
  share alice token create '{"PathMapped": "/alice/personal/", "Enabled": true, "Hidden": false}'
}

for kind in csv none; do
  if [ -e "$here/storage/$kind" ]; then
    echo "$here/storage/$kind exists; remove it to regenerate it" >&2
    exit 1
  fi
done
for p in "$csv_port" "$none_port"; do
  echo "waiting for port $p"
  for _ in $(seq 60); do
    if curl -fs -o /dev/null "http://localhost:$p/.web/"; then break; fi
    sleep 1
  done
  if [ "$(req "$p" alice PROPFIND /alice/personal/ -H 'Depth: 0')" != 404 ]; then
    echo "the server on port $p is already seeded; run down -v and up again" >&2
    exit 1
  fi
done

echo "seeding the server with a sharing database"
seed_dav "$csv_port"
seed_shares
echo "seeding the server without one"
seed_dav "$none_port"

"${compose[@]}" stop
for kind in csv none; do
  mkdir -p "$here/storage"
  docker cp "$project-radicale-$kind-1:/var/lib/radicale/collections" "$here/storage/$kind"
  # Radicale's caches and lock file are rebuilt on demand and hold nothing
  # the migration reads; leave them out of the committed copy.
  find "$here/storage/$kind" -name .Radicale.cache -type d -prune -exec rm -r {} +
  find "$here/storage/$kind" -name .Radicale.lock -type f -exec rm {} +
done
echo "wrote $here/storage/csv and $here/storage/none"
