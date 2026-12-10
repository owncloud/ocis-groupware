#!/usr/bin/env bash
# Seeds a fresh Nextcloud instance through its own APIs (OCS provisioning,
# CalDAV, CardDAV, sharing, the app password endpoint) and occ, then writes
# the database dump and its description (dumps/<major>-<db>.sql|.db and .json).
#
#   NEXTCLOUD_DB=mariadb (default), mariadb-prev, postgres or sqlite
#
# Start the matching compose profile first, see compose.yml and README.md.
# Running it again on a seeded instance is safe: collections, events, shares
# and users are set again, and the app passwords are replaced.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
db=${NEXTCLOUD_DB:-mariadb}

case $db in
mariadb) app=nextcloud-mariadb dbsvc=mariadb port=${NEXTCLOUD_MARIADB_PORT:-18090} kind=mariadb ;;
mariadb-prev) app=nextcloud-mariadb-prev dbsvc=mariadb-prev port=${NEXTCLOUD_PREV_PORT:-18091} kind=mariadb ;;
postgres) app=nextcloud-postgres dbsvc=postgres port=${NEXTCLOUD_PG_PORT:-18092} kind=postgres ;;
sqlite) app=nextcloud-sqlite dbsvc="" port=${NEXTCLOUD_SQLITE_PORT:-18093} kind=sqlite ;;
*)
  echo "NEXTCLOUD_DB must be mariadb, mariadb-prev, postgres or sqlite" >&2
  exit 2
  ;;
esac

project=nextcloud-fixture
app_c=$project-$app-1
db_c=$project-$dbsvc-1
base=http://localhost:$port
dav=$base/remote.php/dav
ocs=$base/ocs/v2.php
secret=fixture-secret-4c8e1a6b9d2f7035
admin=admin:admin-pass-9f3b1c
# The tables the migration reads. Tables a version does not have are skipped.
candidates="oc_users oc_accounts oc_groups oc_group_user oc_preferences oc_calendars oc_calendarobjects oc_calendarchanges oc_calendarsubscriptions oc_calendars_federated oc_schedulingobjects oc_dav_shares oc_dav_cal_proxy oc_dav_absence oc_properties oc_addressbooks oc_cards oc_cards_properties oc_addressbookchanges oc_authtoken"

occ() { docker exec -u www-data "$app_c" php occ "$@"; }
sql() {
  case $kind in
  mariadb) docker exec -i "$db_c" mariadb -N -B -unextcloud -pnextcloud nextcloud -e "$1" | tr '\t' '|' ;;
  postgres) docker exec -i "$db_c" psql -t -A -U nextcloud nextcloud -c "$1" ;;
  sqlite) if [ -n "${sqlite_work:-}" ]; then sqlite3 "$sqlite_work" "$1"; else docker exec -u www-data "$app_c" php -r '$d = new PDO("sqlite:/var/www/html/data/nextcloud.db"); $r = $d->query($argv[1]); if ($r) { foreach ($r as $row) { echo $row[0], "\n"; } }' "$1"; fi ;;
  esac
}

echo "waiting for $base"
for _ in $(seq 150); do
  if curl -fs "$base/status.php" | grep -q '"installed":true'; then break; fi
  sleep 2
done
curl -fs "$base/status.php" | grep -q '"installed":true' || { echo "instance did not come up" >&2; exit 1; }
version=$(occ status | sed -nE 's/.*versionstring: *//p' | tr -d '\r')
major=${version%%.*}
echo "Nextcloud $version"

enabled_apps=$(occ app:list --enabled)
for a in calendar contacts; do
  grep -q -- "- $a:" <<<"$enabled_apps" || occ app:install "$a" >/dev/null
done

# The token hash is sha512(token . secret), so fix the secret first.
occ config:system:set secret --value "$secret" >/dev/null

ocs_call() { # method path [curl args...]; fails unless the OCS status is 100 or 200
  local method=$1 path=$2 out
  shift 2
  out=$(curl -fsS -u "$admin" -H 'OCS-APIRequest: true' -X "$method" "$ocs/$path" "$@" -H 'Accept: application/json')
  grep -Eq '"statuscode":(100|200)' <<<"$out" || { echo "OCS $method $path failed: $out" >&2; return 1; }
}

user_exists() { curl -fs -u "$admin" -H 'OCS-APIRequest: true' -H 'Accept: application/json' "$ocs/cloud/users/$1" | grep -Eq '"statuscode":(100|200)'; }

# The server puts a sample contact with a large photo into every new address
# book; leave it out to keep the dumps small. Set before any user exists.
occ config:app:set dav enableDefaultContact --value=0 --type=boolean >/dev/null

# The admin account exists from the installation, before the setting above.
curl -sS -o /dev/null -u "$admin" -X DELETE "$dav/addressbooks/users/admin/contacts/default"

# users and groups, through the provisioning API
for u in alice bob carol dave; do
  if ! user_exists "$u"; then
    ocs_call POST cloud/users --data-urlencode "userid=$u" --data-urlencode "password=$u-pass-7d1e" \
      --data-urlencode "displayName=$(tr '[:lower:]' '[:upper:]' <<<"${u:0:1}")${u:1}" --data-urlencode "email=$u@example.org"
  fi
done
groups=$(occ group:list)
for g in team staff; do
  grep -q -- "- $g:" <<<"$groups" || ocs_call POST cloud/groups --data-urlencode "groupid=$g"
done
for u in carol dave; do ocs_call POST "cloud/users/$u/groups" --data-urlencode groupid=team; done
for u in alice bob; do ocs_call POST "cloud/users/$u/groups" --data-urlencode groupid=staff; done
ocs_call PUT cloud/users/dave/disable
pw() { echo "$1-pass-7d1e"; }

req() { # user method path [curl args...]; fails on any status of 400 or above
  local user=$1 method=$2 path=$3
  shift 3
  curl -fsS -o /dev/null -u "$user:$(pw "$user")" -X "$method" "$dav/$path" "$@"
}
# like req, but accepts the status of a collection that exists or is gone
mk() {
  local user=$1 method=$2 path=$3 code
  shift 3
  code=$(curl -sS -o /dev/null -w '%{http_code}' -u "$user:$(pw "$user")" -X "$method" "$dav/$path" "$@")
  case $code in 2??) ;; 404 | 405 | 409) ;; *) echo "$method $path: HTTP $code" >&2; return 1 ;; esac
}

mkcal() { # user uri displayname color components
  mk "$1" MKCALENDAR "calendars/$1/$2" -H 'Content-Type: application/xml' --data "<c:mkcalendar xmlns:c=\"urn:ietf:params:xml:ns:caldav\" xmlns:d=\"DAV:\" xmlns:a=\"http://apple.com/ns/ical/\"><d:set><d:prop><d:displayname>$3</d:displayname><a:calendar-color>$4</a:calendar-color><c:supported-calendar-component-set>$5</c:supported-calendar-component-set></d:prop></d:set></c:mkcalendar>"
}
vevent='<c:comp name="VEVENT"/>'
vtodo='<c:comp name="VTODO"/>'

share() { # user path "principal:principals/users/bob[ rw]" ...
  local user=$1 path=$2 set="" entry
  shift 2
  for entry in "$@"; do
    case $entry in
    *" rw") set="$set<oc:set><d:href>${entry% rw}</d:href><oc:read-write/></oc:set>" ;;
    *) set="$set<oc:set><d:href>$entry</d:href></oc:set>" ;;
    esac
  done
  req "$user" POST "$path" -H 'Content-Type: application/xml' --data "<?xml version=\"1.0\"?><oc:share xmlns:oc=\"http://owncloud.org/ns\" xmlns:d=\"DAV:\">$set</oc:share>"
}

ics() { # component uid summary extra-lines...
  local comp=$1 uid=$2 summary=$3
  shift 3
  printf 'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:%s\r\nUID:%s\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:%s\r\n' "$comp" "$uid" "$summary"
  local l
  for l in "$@"; do printf '%s\r\n' "$l"; done
  printf 'END:%s\r\nEND:VCALENDAR\r\n' "$comp"
}
put() { # user calendar uid summary extra-lines...
  local user=$1 cal=$2 uid=$3
  shift 3
  ics VEVENT "$uid" "$@" | req "$user" PUT "calendars/$user/$cal/$uid.ics" -H 'Content-Type: text/calendar' --data-binary @-
}

# alice: the default calendar, a second one that is shared, an archive
req alice PROPFIND calendars/alice/ -H 'Depth: 0' >/dev/null
mkcal alice personal Personal '#0082c9' "$vevent"
mkcal alice tasks Tasks '#795aa4' "$vtodo"
mkcal alice work Work '#1d2d44' "$vevent"
mkcal alice archive 'Archiv 2024 (ä)' '#6a994e' "$vevent"
mkcal bob projects Projects '#c1121f' "$vevent"

put alice personal standup "Standup" "DTSTART:20260302T080000Z" "DTEND:20260302T083000Z" "RRULE:FREQ=WEEKLY;COUNT=6" "EXDATE:20260309T080000Z"
put alice personal holiday "Summer holiday" "DTSTART;VALUE=DATE:20260801" "DTEND;VALUE=DATE:20260815" "TRANSP:TRANSPARENT"
put alice personal dentist "Dentist" "DTSTART:20260210T090000Z" "DTEND:20260210T094500Z" "CLASS:PRIVATE" "STATUS:TENTATIVE" "LOCATION:Main street 4\\, Prague" "ORGANIZER:mailto:alice@example.org" "ATTENDEE;CN=Outside;PARTSTAT=ACCEPTED:mailto:outside@example.net" "BEGIN:VALARM" "ACTION:DISPLAY" "DESCRIPTION:reminder" "TRIGGER:-PT15M" "END:VALARM"
put alice personal besprechung "Besprechung Café ü" "DTSTART:20260415T100000Z" "DTEND:20260415T110000Z" "DESCRIPTION:Line one\\nLine two\\, with a comma"
# a task, in a calendar for tasks as the Tasks app makes it
ics VTODO buy-milk "Buy milk" "DUE:20260320T120000Z" "STATUS:NEEDS-ACTION" "PRIORITY:5" |
  req alice PUT calendars/alice/tasks/buy-milk.ics -H 'Content-Type: text/calendar' --data-binary @-
for i in 1 2 3; do
  put alice work "planning-$i" "Planning $i" "DTSTART:2026050${i}T130000Z" "DTEND:2026050${i}T140000Z"
done
for i in 1 2; do
  put alice archive "old-$i" "Alter Termin $i" "DTSTART:2024030${i}T100000Z" "DTEND:2024030${i}T110000Z"
done
for i in 1 2; do
  put bob projects "kickoff-$i" "Project step $i" "DTSTART:2026060${i}T100000Z" "DTEND:2026060${i}T110000Z"
done
# an event in the trash bin: delete it and the server keeps it with deleted_at
if [ "$(sql "SELECT count(*) FROM oc_calendarobjects WHERE uri = 'cancelled.ics' AND deleted_at IS NOT NULL" | tr -d '[:space:]')" = 0 ]; then
  put alice personal cancelled "Cancelled trip" "DTSTART:20260601T080000Z" "DTEND:20260601T180000Z"
  req alice DELETE calendars/alice/personal/cancelled.ics
fi
# a calendar in the trash bin
if [ "$(sql "SELECT count(*) FROM oc_calendars WHERE uri LIKE 'scratch%' AND deleted_at IS NOT NULL" | tr -d '[:space:]')" = 0 ]; then
  mkcal alice scratch Scratch '#999999' "$vevent"
  put alice scratch scratch-1 "Scratch event" "DTSTART:20260701T080000Z" "DTEND:20260701T090000Z"
  req alice DELETE calendars/alice/scratch
fi

# shares: alice/work read-write to bob and read-only to group team
share alice calendars/alice/work "principal:principals/users/bob rw" "principal:principals/groups/team"
share bob calendars/bob/projects "principal:principals/users/alice rw"
# carol removes the group share for herself, which leaves an access 5 row
req carol PROPFIND calendars/carol/ -H 'Depth: 1' >/dev/null
mk carol DELETE calendars/carol/work_shared_by_alice

# a public link
req alice POST calendars/alice/archive -H 'Content-Type: application/xml' \
  --data '<?xml version="1.0"?><cs:publish-calendar xmlns:cs="http://calendarserver.org/ns/"/>'

# subscriptions; the source does not resolve, so nothing is fetched
mk alice MKCOL calendars/alice/holidays -H 'Content-Type: application/xml' --data '<?xml version="1.0"?><d:mkcol xmlns:d="DAV:" xmlns:cs="http://calendarserver.org/ns/"><d:set><d:prop><d:resourcetype><d:collection/><cs:subscribed/></d:resourcetype><d:displayname>Holidays</d:displayname><cs:source><d:href>https://calendar.invalid/holidays.ics</d:href></cs:source></d:prop></d:set></d:mkcol>'

# delegation: bob may read and write alice's calendars
req alice PROPPATCH principals/users/alice/calendar-proxy-write/ -H 'Content-Type: application/xml' \
  --data '<?xml version="1.0"?><d:propertyupdate xmlns:d="DAV:"><d:set><d:prop><d:group-member-set><d:href>/remote.php/dav/principals/users/bob/</d:href></d:group-member-set></d:prop></d:set></d:propertyupdate>'

# contacts; the cards with a birthday make the server fill contact_birthdays
card() { # user book n
  local user=$1 book=$2 n=$3 num name extra=""
  num=$(printf '%03d' "$n")
  name="Contact$num"
  if ((n % 4 == 0)); then extra=$'BDAY:1985-0'$((1 + n % 9))$'-1'$((n % 9))$'\r\nORG:Example '$num$';Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\n'; fi
  if ((n % 5 == 0)); then name="Zoë Ünal$num"; fi
  printf 'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-%s-%s-%s\r\nFN:%s Example\r\nN:Example;%s;;;\r\nEMAIL;TYPE=WORK:c%s@example.org\r\nTEL;TYPE=CELL:+4930%06d\r\n%sEND:VCARD\r\n' \
    "$user" "$book" "$num" "$name" "$name" "$num" "$n" "$extra" |
    req "$user" PUT "addressbooks/users/$user/$book/card-$num.vcf" -H 'Content-Type: text/vcard' --data-binary @-
}
req alice PROPFIND addressbooks/users/alice/ -H 'Depth: 0' >/dev/null
for n in $(seq 1 12); do card alice contacts "$n"; done
mk alice MKCOL addressbooks/users/alice/friends -H 'Content-Type: application/xml' --data '<?xml version="1.0"?><d:mkcol xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:carddav"><d:set><d:prop><d:resourcetype><d:collection/><c:addressbook/></d:resourcetype><d:displayname>Friends</d:displayname></d:prop></d:set></d:mkcol>'
for n in $(seq 1 5); do card alice friends "$n"; done
for n in $(seq 1 3); do card bob contacts "$n"; done
share alice addressbooks/users/alice/friends "principal:principals/users/bob rw"

# App passwords, created the way a client asks for one: the endpoint behind
# the personal security page, called with the account password. The device name
# comes from the user agent.
sql "DELETE FROM oc_authtoken WHERE type = 1" >/dev/null
tokens=""
app_token() { # user device
  local user=$1 device=$2 out token digest
  out=$(curl -fsS -u "$user:$(pw "$user")" -A "$device" -H 'OCS-APIRequest: true' -H 'Accept: application/json' "$ocs/core/getapppassword")
  token=$(printf '%s' "$out" | sed -E 's/.*"apppassword":"([^"]+)".*/\1/')
  digest=$(printf '%s%s' "$token" "$secret" | shasum -a 512 | cut -d' ' -f1)
  tokens="$tokens${tokens:+,}
    {\"user\": \"$user\", \"name\": \"$device\", \"token\": \"$token\", \"sha512\": \"$digest\"}"
}
app_token alice "Phone One"
app_token alice "DAVx5 on Pixel"
app_token bob "Thunderbird"

# the tables of this version that the migration reads
case $kind in
mariadb) listing="SELECT table_name FROM information_schema.tables WHERE table_schema = database()" ;;
postgres) listing="SELECT table_name FROM information_schema.tables WHERE table_schema = 'public'" ;;
sqlite) listing="SELECT name FROM sqlite_master WHERE type = 'table'" ;;
esac
existing=$(sql "$listing" | tr '[:upper:]' '[:lower:]')
tables=""
for t in $candidates; do
  if grep -qx "$t" <<<"$existing"; then tables="$tables $t"; fi
done
tables=${tables# }

mkdir -p "$here/dumps"
case $kind in
mariadb)
  dumpfile=$here/dumps/$major-mariadb.sql
  # shellcheck disable=SC2086
  docker exec "$db_c" mariadb-dump -unextcloud -pnextcloud --skip-extended-insert --skip-comments \
    --skip-dump-date --no-tablespaces --order-by-primary nextcloud $tables >"$dumpfile"
  ;;
postgres)
  dumpfile=$here/dumps/$major-postgres.sql
  args=""
  for t in $tables; do args="$args -t $t"; done
  # shellcheck disable=SC2086
  docker exec "$db_c" pg_dump -U nextcloud --inserts --no-owner --no-privileges --no-comments $args nextcloud |
    grep -v -E '^\\(un)?restrict ' >"$dumpfile"
  ;;
sqlite)
  dumpfile=$here/dumps/$major-sqlite.db
  work=$(mktemp -d)
  docker exec -u www-data "$app_c" rm -f /tmp/fixture.db
  docker exec -u www-data "$app_c" php -r '(new PDO("sqlite:/var/www/html/data/nextcloud.db"))->exec("VACUUM INTO \"/tmp/fixture.db\"");'
  docker cp "$app_c:/tmp/fixture.db" "$work/fixture.db"
  docker exec "$app_c" rm -f /tmp/fixture.db
  # keep only the tables the migration reads, so the file stays small
  for t in $(sqlite3 "$work/fixture.db" "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'"); do
    grep -qx "$t" < <(tr ' ' '\n' <<<"$tables") || sqlite3 "$work/fixture.db" "DROP TABLE \"$t\""
  done
  sqlite3 "$work/fixture.db" "VACUUM"
  mv "$work/fixture.db" "$dumpfile"
  rmdir "$work"
  sqlite_work=$dumpfile
  ;;
esac

# row counts and the calendars, read from what was just dumped
rows=""
for t in $tables; do
  n=$(sql "SELECT count(*) FROM $t" | tr -d '[:space:]')
  rows="$rows${rows:+,}
    \"$t\": $n"
done
cals=""
while IFS='|' read -r principal uri objects trashed in_trash; do
  [ -n "$uri" ] || continue
  cals="$cals${cals:+,}
    \"$principal/$uri\": {\"objects\": $objects, \"trashed_objects\": $trashed, \"in_trash\": $in_trash}"
done < <(sql "SELECT c.principaluri, c.uri, (SELECT count(*) FROM oc_calendarobjects o WHERE o.calendarid = c.id AND o.calendartype = 0 AND o.deleted_at IS NULL), (SELECT count(*) FROM oc_calendarobjects o WHERE o.calendarid = c.id AND o.calendartype = 0 AND o.deleted_at IS NOT NULL), CASE WHEN c.deleted_at IS NULL THEN 0 ELSE 1 END FROM oc_calendars c ORDER BY c.principaluri, c.uri")

# App passwords are random, so each dump has its own description.
cat >"${dumpfile%.*}.json" <<JSON
{
  "version": "$version",
  "database": "$kind",
  "secret": "$secret",
  "users": [
    {"name": "alice", "password": "$(pw alice)", "groups": ["staff"], "enabled": true},
    {"name": "bob", "password": "$(pw bob)", "groups": ["staff"], "enabled": true},
    {"name": "carol", "password": "$(pw carol)", "groups": ["team"], "enabled": true},
    {"name": "dave", "password": "$(pw dave)", "groups": ["team"], "enabled": false}
  ],
  "app_tokens": [$tokens
  ],
  "rows": {$rows
  },
  "calendars": {$cals
  }
}
JSON
echo "wrote $dumpfile and ${dumpfile%.*}.json"
