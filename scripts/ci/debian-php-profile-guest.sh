#!/usr/bin/env bash
# Install only in the designated disposable, locally booted QEMU guest.
set -euo pipefail
phase="${1:?}"; major="${2:?}"; version="${3:?}"
case "$version" in 5.6|7.0|7.1|7.2|7.3|7.4|8.0|8.1|8.2|8.3|8.4|8.5) ;; *) exit 2;; esac
test "$(id -u)" = 0
test "$(hostname)" = mpn-qemu-lab
test "$(cat /root/mpn-vm-lab/marker)" = mpn-qemu-disposable
. /etc/os-release
test "$ID" = debian
test "${VERSION_ID%%.*}" = "$major"
diagnostics() {
  code=$?; if ((code != 0)); then
    systemctl --no-pager --full status nginx "php${version}-fpm" mpn-root mpn-web || true
    journalctl --no-pager -b -n 100 || true
    tail -n 40 /var/log/mpn/sites/debprofile/error.log /var/log/mpn/sites/debprofile/php-profile-error.log || true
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
  unit="$(mpn site info -name debprofile | jq -er '.run_detail')"
  [[ "$unit" == mpn-php-site-debprofile-*.service ]]
  systemctl is-enabled --quiet "$unit"
  systemctl is-active --quiet "$unit"
  pid="$(systemctl show -p MainPID --value "$unit")"
  test "$pid" -gt 1
  profile="${unit%.service}"
  sock="/run/php/$profile.sock"
  test -S "$sock"
  test "$(stat -c %U:%a "/etc/mpn/php-profiles/$profile/fpm.conf")" = root:600
  test "$(stat -c %U:%a "/etc/mpn/php-profiles/$profile/conf.d")" = root:700
  }
php="/usr/bin/php$version"
expected_file=/root/mpn-vm-lab/expected-profile
case "$phase" in
  install)
    test ! -e /usr/local/bin/mpn
    apt-get update -q
    DEBIAN_FRONTEND=noninteractive apt-get install -y -q jq
    /root/mpn-vm-lab/mpn plan -apply -panel -php "$version" -engine none -pma=false
        nginx -t
    "$php" -r 'exit(class_exists("SQLite3") && !function_exists("ioncube_loader_version") ? 0 : 1);'
    test "$("$php" -r 'echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;')" = "$version"
    for name in debprofile debpeer; do
      mpn site add -name "$name" -kind php -php "$version" -host "$name.example.test" -user "$name"
      mpn site apply -name "$name" -apply
      printf '%s\n' '<?php echo (class_exists("SQLite3") ? "sqlite-on" : "sqlite-off")." ".(function_exists("ioncube_loader_version") ? "loader-on" : "loader-off")." ".PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;' > "/home/$name/htdocs/probe.php"
      chown "$name:$name" "/home/$name/htdocs/probe.php"
      chmod 0644 "/home/$name/htdocs/probe.php"
    done
    probe debprofile.example.test "sqlite-on loader-off"
    probe debpeer.example.test "sqlite-on loader-off"
    # Only modules actually reported toggleable by the installed runtime may
    # be changed. Old source builds can compile SQLite into the binary, and
    # not every vendor/version combination provides an ionCube loader.
    mpn site info -name debprofile > /root/mpn-vm-lab/catalog.json
    jq '.php_extensions' /root/mpn-vm-lab/catalog.json
    flags=()
    sqlite=sqlite-on
    loader=loader-off
    if jq -e '.php_extensions[] | select(.id=="sqlite3") | .loaded and .can_set' /root/mpn-vm-lab/catalog.json >/dev/null; then
      flags+=(-extension sqlite3=false)
      sqlite=sqlite-off
    fi
    if jq -e '.php_extensions[] | select(.id=="ioncube") | (.loaded|not) and .can_set' /root/mpn-vm-lab/catalog.json >/dev/null; then
      test -s "/opt/mpn/ioncube/$version/ioncube_loader.so"
      flags+=(-extension ioncube=true)
      loader=loader-on
    fi
    if (( ${#flags[@]} == 0 )); then
      echo "No tested optional module is controllable on this runtime" >&2
      exit 1
    fi
    if mpn site extensions -name debprofile -php "$version" -extension not-a-module=true -apply; then
      echo "unexpected acceptance of unknown module" >&2; exit 1
    fi
    probe debprofile.example.test "sqlite-on loader-off"
    mpn site extensions -name debprofile -php "$version" "${flags[@]}" -apply
    printf '%s %s\n' "$sqlite" "$loader" > "$expected_file"
    probe debprofile.example.test "$sqlite $loader"
    probe debpeer.example.test "sqlite-on loader-off"
    "$php" -r 'exit(class_exists("SQLite3") && !function_exists("ioncube_loader_version") ? 0 : 1);'
    assert_isolated
    echo "DEBIAN_PROFILE_BEFORE_REBOOT_PASS php=$version"
    ;;
  verify)
    assert_isolated
    probe debprofile.example.test "$(cat "$expected_file")"
    probe debpeer.example.test "sqlite-on loader-off"
    unit="$(mpn site info -name debprofile | jq -er '.run_detail')"
    mpn site extensions -name debprofile -php "$version" -apply
    probe debprofile.example.test "sqlite-on loader-off"
    probe debpeer.example.test "sqlite-on loader-off"
    test ! -e "/etc/systemd/system/$unit"
    test ! -e "/etc/mpn/php-profiles/${unit%.service}"
    "$php" -r 'exit(class_exists("SQLite3") && !function_exists("ioncube_loader_version") ? 0 : 1);'
    mpn site remove -name debprofile -purge -apply
    probe debpeer.example.test "sqlite-on loader-off"
    mpn site remove -name debpeer -purge -apply
        echo "DEBIAN_PHP_PROFILE_PASS major=$major php=$version"
    ;;
  *) exit 2;;
esac
