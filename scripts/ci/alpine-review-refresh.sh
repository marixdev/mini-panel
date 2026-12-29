#!/bin/sh
# Refresh only the explicitly designated existing Alpine review lab.
# Not the production updater. Never reprovision the server.
set -eu
umask 077
test "$(id -u)" = 0
test "$(cat /etc/mpn-vps-lab)" = 115042217
. /etc/os-release
test "$ID" = alpine
case "${VERSION_ID:-}" in 3.25|3.25.*) ;; *) exit 2;; esac
candidate=/root/mpn-lab/rc.next
old=/usr/local/bin/mpn
expected="${1:?expected candidate SHA256}"
printf "%s\n" "$expected" | grep -Eq "^[a-f0-9]{64}$"
test -f "$candidate" && test ! -L "$candidate" && test "$(stat -c %u "$candidate")" = 0
test -f "$old" && test ! -L "$old"
test -d /var/lib/mpn && test ! -L /var/lib/mpn
test -d /var/lib/mpn-web && test ! -L /var/lib/mpn-web
printf "%s  %s\n" "$expected" "$candidate" | sha256sum -c -
"$candidate" version
lock=/run/mpn-review-refresh.lock
mkdir "$lock"
backup=""
stopped=0
replaced=0
tmp=""
stop_panel() {
  if rc-service mpn-web status >/dev/null 2>&1; then rc-service mpn-web stop || return 1; fi
  if rc-service mpn-root status >/dev/null 2>&1; then rc-service mpn-root stop || return 1; fi
}
start_panel() {
  rc-service mpn-root start && rc-service mpn-web start || return 1
  for i in $(seq 1 15); do
    if rc-service mpn-root status >/dev/null 2>&1 && rc-service mpn-web status >/dev/null 2>&1 && curl --noproxy '*' -kfsS --max-time 5 -o /dev/null https://127.0.0.1:2610/; then return 0; fi
    sleep 1
  done
  return 1
}
cleanup() {
  status=$?
  trap - EXIT
  set +e
  if [ "$status" -ne 0 ] && [ "$stopped" = 1 ]; then
    if [ "$replaced" = 1 ]; then
      echo "Candidate failed; restoring previous review binary and stopped-state data." >&2
      if stop_panel && install -m 0755 "$backup/mpn" "$old" && \
        mv /var/lib/mpn "$backup/failed-mpn" && mv /var/lib/mpn-web "$backup/failed-mpn-web" && \
        cp -a "$backup/mpn-data" /var/lib/mpn && cp -a "$backup/web-data" /var/lib/mpn-web; then
        start_panel || echo "Rollback restored files but requires manual service recovery: $backup" >&2
      else
        echo "Rollback needs manual intervention; original backup preserved at $backup" >&2
      fi
    else
      start_panel || echo "Could not restart unchanged preview services." >&2
    fi
  fi
  [ -z "$tmp" ] || rm -f "$tmp"
  rmdir "$lock"
  exit "$status"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
rc-service mpn-root status
rc-service mpn-web status
nginx -t
backup="$(mktemp -d /root/mpn-lab/refresh-backup.XXXXXXXX)"
stopped=1
stop_panel
# Both panel processes are stopped before copying SQLite/WAL and web state.
cp -a "$old" "$backup/mpn"
cp -a /var/lib/mpn "$backup/mpn-data"
cp -a /var/lib/mpn-web "$backup/web-data"
tmp="$(mktemp /usr/local/bin/.mpn-review.XXXXXXXX)"
install -m 0755 "$candidate" "$tmp"
replaced=1
mv -f "$tmp" "$old"
tmp=""
# Opening the store applies only the database migrations; do not invoke the
# glibc/systemd production migration command on Alpine.
"$old" site list >/dev/null
start_panel
printf "%s\n" "$expected" >/root/mpn-lab/installed-sha256
echo "Review candidate refreshed. Backup retained at $backup"
