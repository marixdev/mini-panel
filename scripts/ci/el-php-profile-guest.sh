#!/usr/bin/env bash
# Install only in the designated disposable, locally booted QEMU guest.
set -euo pipefail
phase="${1:?}"; major="${2:?}"; version="${3:?}"
case "$version" in 8.3|8.4|8.5) ;; *) exit 2;; esac
series="${version//./}"
test "$(id -u)" = 0
test "$(hostname)" = mpn-qemu-lab
test "$(cat /root/mpn-vm-lab/marker)" = mpn-qemu-disposable
. /etc/os-release
test "$ID" = almalinux
test "${VERSION_ID%%.*}" = "$major"
test "$(getenforce)" = Enforcing
diagnostics() {
  code=$?; if ((code != 0)); then
    systemctl --no-pager --full status nginx "php${series}-php-fpm" mpn-root mpn-web || true
    journalctl --no-pager -b -n 100 || true
    command -v ausearch >/dev/null && ausearch -m avc -ts boot | tail -100 || true
    tail -n 40 /var/log/mpn/sites/elprofile/error.log /var/log/mpn/sites/elprofile/php-profile-error.log || true
  fi
}
trap diagnostics EXIT
probe() {
  local host="$1" expected="$2 $version" got=""
  for i in $(seq 1 20); do
    got="$(curl --noproxy "*" -fsS --max-time 5 -H "Host: $host" http://127.0.0.1/probe.php 2>/dev/null || true)"
    [[ "$got" == "$expected" ]] && return 0
    sleep 1
  done
  echo "HTTP module probe failed: $host expected=$expected actual=$got" >&2
  return 1
}
assert_isolated() {
  local unit pid sock profile
  unit="$(mpn site info -name elprofile | jq -er '.run_detail')"
  [[ "$unit" == mpn-php-site-elprofile-*.service ]]
  systemctl is-enabled --quiet "$unit"
  systemctl is-active --quiet "$unit"
  pid="$(systemctl show -p MainPID --value "$unit")"
  test "$pid" -gt 1
  ps -p "$pid" -o label= | grep -F ":httpd_t:"
  profile="${unit%.service}"
  sock="/run/php/$profile.sock"
  test -S "$sock"
  stat -c %C "$sock" | grep -F ":httpd_var_run_t:"
  stat -c %C "/etc/mpn/php-profiles/$profile/fpm.conf" | grep -F ":httpd_config_t:"
  test "$(getenforce)" = Enforcing
}
php="/opt/remi/php${series}/root/usr/bin/php"
case "$phase" in
  install)
    test ! -e /usr/local/bin/mpn
    dnf -y -q install jq
    /root/mpn-vm-lab/mpn plan -apply -panel -php "$version" -engine none -pma=false
    test "$(getenforce)" = Enforcing
    nginx -t
    "$php" -r 'exit(class_exists("SQLite3") && !function_exists("ioncube_loader_version") ? 0 : 1);'
    test -s "/opt/mpn/ioncube/$version/ioncube_loader.so"
    test "$("$php" -r 'echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;')" = "$version"
    for name in elprofile elpeer; do
      mpn site add -name "$name" -kind php -php "$version" -host "$name.example.test" -user "$name"
      mpn site apply -name "$name" -apply
      printf '%s\n' '<?php echo (class_exists("SQLite3") ? "sqlite-on" : "sqlite-off")." ".(function_exists("ioncube_loader_version") ? "loader-on" : "loader-off")." ".PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;' > "/home/$name/htdocs/probe.php"
      chown "$name:$name" "/home/$name/htdocs/probe.php"
      chmod 0644 "/home/$name/htdocs/probe.php"
      restorecon "/home/$name/htdocs/probe.php"
    done
    probe elprofile.example.test "sqlite-on loader-off"
    probe elpeer.example.test "sqlite-on loader-off"
    mpn site info -name elprofile | jq -e '.php_extensions[] | select(.id=="sqlite3") | .loaded and .can_set'
    mpn site info -name elprofile | jq -e '.php_extensions[] | select(.id=="ioncube") | (.loaded|not) and .can_set'
    if mpn site extensions -name elprofile -php "$version" -extension not-a-module=true -apply; then
      echo "unexpected acceptance of unknown module" >&2; exit 1
    fi
    probe elprofile.example.test "sqlite-on loader-off"
    mpn site extensions -name elprofile -php "$version" -extension sqlite3=false -extension ioncube=true -apply
    probe elprofile.example.test "sqlite-off loader-on"
    probe elpeer.example.test "sqlite-on loader-off"
    "$php" -r 'exit(class_exists("SQLite3") && !function_exists("ioncube_loader_version") ? 0 : 1);'
    assert_isolated
    echo "EL_PROFILE_BEFORE_REBOOT_PASS php=$version"
    ;;
  verify)
    assert_isolated
    probe elprofile.example.test "sqlite-off loader-on"
    probe elpeer.example.test "sqlite-on loader-off"
    unit="$(mpn site info -name elprofile | jq -er '.run_detail')"
    mpn site extensions -name elprofile -php "$version" -apply
    probe elprofile.example.test "sqlite-on loader-off"
    probe elpeer.example.test "sqlite-on loader-off"
    test ! -e "/etc/systemd/system/$unit"
    test ! -e "/etc/mpn/php-profiles/${unit%.service}"
    "$php" -r 'exit(class_exists("SQLite3") && !function_exists("ioncube_loader_version") ? 0 : 1);'
    mpn site remove -name elprofile -purge -apply
    probe elpeer.example.test "sqlite-on loader-off"
    mpn site remove -name elpeer -purge -apply
    test "$(getenforce)" = Enforcing
    echo "EL_PHP_PROFILE_PASS major=$major php=$version selinux=Enforcing"
    ;;
  *) exit 2;;
esac
