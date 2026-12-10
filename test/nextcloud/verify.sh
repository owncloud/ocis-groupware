#!/usr/bin/env bash
# Loads every dump in dumps/ into a fresh database (throwaway MariaDB and
# PostgreSQL containers, the SQLite files are opened read-only) and checks with
# SQL that the seeded data is there. Needs docker and sqlite3.
#
#   test/nextcloud/verify.sh
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
started=()
cleanup() {
  local c
  for c in ${started[@]+"${started[@]}"}; do docker rm -f -v "$c" >/dev/null 2>&1 || true; done
}
trap cleanup EXIT

fail=0
# label|sql|expected, all in plain SQL that the three databases share
checks=(
  "users alice, bob, carol, dave|SELECT count(*) FROM oc_users WHERE uid IN ('alice','bob','carol','dave')|4"
  "dave is disabled|SELECT configvalue FROM oc_preferences WHERE userid = 'dave' AND appid = 'core' AND configkey = 'enabled'|false"
  "the other users are not|SELECT count(*) FROM oc_preferences WHERE appid = 'core' AND configkey = 'enabled' AND userid <> 'dave'|0"
  "group team has carol|SELECT count(*) FROM oc_group_user WHERE gid = 'team' AND uid = 'carol'|1"
  "alice has personal, tasks, work, archive|SELECT count(*) FROM oc_calendars WHERE principaluri = 'principals/users/alice' AND deleted_at IS NULL AND uri IN ('personal','tasks','work','archive')|4"
  "alice has her birthday calendar|SELECT count(*) FROM oc_calendars WHERE principaluri = 'principals/users/alice' AND uri = 'contact_birthdays'|1"
  "the birthday calendar has events|SELECT count(*) FROM oc_calendarobjects o JOIN oc_calendars c ON c.id = o.calendarid WHERE c.principaluri = 'principals/users/alice' AND c.uri = 'contact_birthdays' AND o.calendartype = 0|4"
  "alice/personal has her 4 events|SELECT count(*) FROM oc_calendarobjects o JOIN oc_calendars c ON c.id = o.calendarid WHERE c.principaluri = 'principals/users/alice' AND c.uri = 'personal' AND o.deleted_at IS NULL AND o.uri IN ('standup.ics','holiday.ics','dentist.ics','besprechung.ics')|4"
  "an event is in the trash bin|SELECT count(*) FROM oc_calendarobjects o JOIN oc_calendars c ON c.id = o.calendarid WHERE c.principaluri = 'principals/users/alice' AND c.uri = 'personal' AND o.uri LIKE 'cancelled%' AND o.deleted_at IS NOT NULL|1"
  "one calendar is in the trash bin|SELECT count(*) FROM oc_calendars WHERE principaluri = 'principals/users/alice' AND deleted_at IS NOT NULL|1"
  "one VTODO|SELECT count(*) FROM oc_calendarobjects WHERE componenttype = 'VTODO'|1"
  "share read-write to bob (access 2)|SELECT count(*) FROM oc_dav_shares WHERE type = 'calendar' AND access = 2 AND principaluri = 'principals/users/bob'|1"
  "share read to group team (access 3)|SELECT count(*) FROM oc_dav_shares WHERE type = 'calendar' AND access = 3 AND principaluri = 'principals/groups/team'|1"
  "carol's removal of the group share (access 5)|SELECT count(*) FROM oc_dav_shares WHERE type = 'calendar' AND access = 5 AND principaluri = 'principals/users/carol'|1"
  "a public link|SELECT count(*) FROM oc_dav_shares WHERE type = 'calendar' AND publicuri IS NOT NULL|1"
  "an address book share to bob|SELECT count(*) FROM oc_dav_shares WHERE type = 'addressbook' AND access = 2 AND principaluri = 'principals/users/bob'|1"
  "a subscription|SELECT count(*) FROM oc_calendarsubscriptions WHERE principaluri = 'principals/users/alice'|1"
  "a delegation row|SELECT count(*) FROM oc_dav_cal_proxy WHERE owner_id = 'principals/users/alice' AND proxy_id = 'principals/users/bob'|1"
  "alice's cards|SELECT count(*) FROM oc_cards k JOIN oc_addressbooks a ON a.id = k.addressbookid WHERE a.principaluri = 'principals/users/alice'|17"
  "alice's address books|SELECT count(*) FROM oc_addressbooks WHERE principaluri = 'principals/users/alice'|2"
  "the system address book|SELECT count(*) FROM oc_addressbooks WHERE principaluri = 'principals/system/system'|1"
  "app passwords of alice (type 1)|SELECT count(*) FROM oc_authtoken WHERE uid = 'alice' AND type = 1|2"
  "app passwords of bob (type 1)|SELECT count(*) FROM oc_authtoken WHERE uid = 'bob' AND type = 1|1"
)

check() { # label query expected runner...
  local label=$1 query=$2 want=$3 got
  shift 3
  got=$("$@" "$query" | tr -d '[:space:]')
  if [ "$got" = "$want" ]; then
    printf '  ok    %s\n' "$label"
  else
    printf '  FAIL  %s: got "%s", want "%s"\n' "$label" "$got" "$want"
    fail=1
  fi
}
run_checks() { # runner...
  local c label rest query want
  for c in "${checks[@]}"; do
    label=${c%%|*}
    rest=${c#*|}
    want=${rest##*|}
    query=${rest%|*}
    check "$label" "$query" "$want" "$@"
  done
}

# fresh databases for the dumps
my=nc-verify-mariadb-$$
pg=nc-verify-postgres-$$
need_my=$(ls "$here"/dumps/*-mariadb.sql 2>/dev/null || true)
need_pg=$(ls "$here"/dumps/*-postgres.sql 2>/dev/null || true)
if [ -n "$need_my" ]; then
  started+=("$my")
  docker run -d --name "$my" -e MARIADB_ROOT_PASSWORD=verify mariadb:10.11 >/dev/null
fi
if [ -n "$need_pg" ]; then
  started+=("$pg")
  docker run -d --name "$pg" -e POSTGRES_PASSWORD=verify postgres:16-alpine >/dev/null
fi
if [ -n "$need_my" ]; then
  for _ in $(seq 60); do docker exec "$my" mariadb -uroot -pverify -e 'SELECT 1' >/dev/null 2>&1 && break; sleep 2; done
fi
if [ -n "$need_pg" ]; then
  # the server restarts once during initialisation
  for _ in $(seq 60); do
    [ "$(docker exec "$pg" psql -U postgres -tAc 'SELECT 1' 2>/dev/null || true)" = 1 ] && sleep 3 && docker exec "$pg" psql -U postgres -tAc 'SELECT 1' >/dev/null 2>&1 && break
    sleep 2
  done
fi

n=0
for dump in "$here"/dumps/*; do
  case $dump in *.json) continue ;; esac
  name=$(basename "$dump")
  n=$((n + 1))
  echo "$name"
  case $name in
  *-mariadb.sql)
    dbname=db$n
    docker exec "$my" mariadb -uroot -pverify -e "CREATE DATABASE $dbname"
    docker exec -i "$my" mariadb -uroot -pverify "$dbname" <"$dump"
    q() { docker exec -i "$my" mariadb -N -B -uroot -pverify "$dbname" -e "$1"; }
    ;;
  *-postgres.sql)
    dbname=db$n
    docker exec "$pg" createdb -U postgres "$dbname"
    docker exec -i "$pg" psql -q -v ON_ERROR_STOP=1 -U postgres "$dbname" <"$dump" >/dev/null
    q() { docker exec -i "$pg" psql -t -A -U postgres "$dbname" -c "$1"; }
    ;;
  *-sqlite.db)
    q() { sqlite3 -readonly "$dump" "$1"; }
    ;;
  *) continue ;;
  esac
  run_checks q
done

if [ "$fail" = 0 ]; then echo "all checks passed"; else echo "some checks failed" >&2; exit 1; fi
