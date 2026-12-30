#!/usr/bin/env bash
# Only marked, locally booted disposable guests. Three versions per guest
# allow native package coexistence and one genuine reboot per test group.
set -euo pipefail
phase="${1:?}"; os="${2:?}"; release="${3:?}"; machine="${4:?}"; version="${5:?}"
test "$(id -u)" = 0
test "$(hostname)" = mpn-qemu-lab
test "$(cat /root/mpn-vm-lab/marker)" = mpn-qemu-disposable
test ! -e /.dockerenv
test "$(uname -m)" = "$machine"
. /etc/os-release
test "$ID" = "$os"
if [[ "$ID" == almalinux ]]; then
  test "${VERSION_ID%%.*}" = "$release"
  test "$(getenforce)" = Enforcing
else
  test "$VERSION_ID" = "$release"
fi
if [[ "$phase" == prepare ]]; then
  case "$version" in 5.6,7.0,7.1|7.2,7.3,7.4|8.0,8.1,8.2) ;; *) exit 2;; esac
  test ! -e /usr/local/bin/mpn
  if [[ "$ID" == almalinux ]]; then
    dnf -y -q install jq audit setools-console binutils
    systemctl enable --now auditd
    # Diagnostic only in this disposable VM: emit normally suppressed
    # AVCs without changing access decisions or disabling enforcing mode.
    semodule -DB
    test "$(getenforce)" = Enforcing
  else
    apt-get update -q
    DEBIAN_FRONTEND=noninteractive apt-get install -y -q jq
  fi
  /root/mpn-vm-lab/mpn plan -apply -panel -php "$version" -engine none -pma=false
  nginx -t
  exit 0
fi
case "$version" in 5.6|7.0|7.1|7.2|7.3|7.4|8.0|8.1|8.2) ;; *) exit 2;; esac
series="${version//./}"
name="profile$series"; peer="peer$series"
expected_file="/root/mpn-vm-lab/expected-$series"
catalog="/root/mpn-vm-lab/catalog-$series.json"
isolated_file="/root/mpn-vm-lab/isolated-$series"
php="/usr/bin/php$version"
shared="php$version-fpm"
if [[ "$ID" == almalinux ]]; then
  php="/opt/remi/php${series}/root/usr/bin/php"
  shared="php${series}-php-fpm"
  case "$version" in 5.6|7.0|7.1|7.2|7.3) php="/opt/mpn/php/$version/bin/php"; shared="mpn-php${series}-fpm";; esac
fi
diagnostics() {
  rc=$?
  if ((rc != 0)); then
    systemctl --no-pager --full status nginx "$shared" mpn-root mpn-web || true
    journalctl --no-pager -b -n 100 || true
    if [[ "$ID" == almalinux ]]; then
      echo SELINUX_DIAGNOSTICS
      getenforce
      systemctl status auditd --no-pager || true
      auditctl -s || true
      ausearch -m AVC,USER_AVC,SELINUX_ERR -ts boot -i | tail -150 || true
      journalctl -k --no-pager -b | grep -Ei 'avc:.*denied|SELinux' | tail -100 || true
      getsebool httpd_execmem || true
      sesearch -A -s httpd_t -t textrel_shlib_t -c file -p execmod || true
      ls -lZd "/opt/mpn/ioncube/$version" "/opt/mpn/ioncube/$version/ioncube_loader.so" "/var/opt/remi/php$series/log/php-fpm" "/var/opt/remi/php$series/log/php-fpm/error.log" || true
      ls -ldZ "/var/opt/remi/php$series/run/php-fpm" "/var/opt/remi/php$series/run/php-fpm/php-fpm.pid" || true
      matchpathcon "/var/opt/remi/php$series/run/php-fpm" "/var/opt/remi/php$series/run/php-fpm/php-fpm.pid" || true
      if [[ -f "/opt/mpn/ioncube/$version/ioncube_loader.so" ]]; then
        readelf -d -lW "/opt/mpn/ioncube/$version/ioncube_loader.so" || true
      fi
      systemctl cat "$shared" || true
      systemctl show -p MemoryDenyWriteExecute -p NoNewPrivileges "$shared" || true
    fi
    tail -n 40 "/var/log/mpn/sites/$name/error.log" "/var/log/mpn/sites/$name/php-profile-error.log" || true
  fi
}
trap diagnostics EXIT
probe() {
  local site="$1" expected="$2 $version" got=""
  for i in $(seq 1 20); do
    got="$(curl --noproxy "*" -fsS --max-time 5 -H "Host: $site.example.test" http://127.0.0.1/probe.php 2>/dev/null || true)"
    [[ "$got" == "$expected" ]] && return 0
    sleep 1
  done
  echo "HTTP module probe failed: site=$site expected=$expected actual=$got" >&2
  return 1
}
baseline() {
  "$php" -r 'exit(class_exists("SQLite3") && !function_exists("ioncube_loader_version") ? 0 : 1);'
  test "$("$php" -r 'echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;')" = "$version"
}
assert_isolated() {
  local unit pid profile sock
  unit="$(mpn site info -name "$name" | jq -er '.run_detail')"
  [[ "$unit" == "mpn-php-site-$name-"*.service ]]
  systemctl is-enabled --quiet "$unit"
  profile="${unit%.service}"
  sock="/run/php/$profile.sock"
  # Type=simple becoming active does not guarantee the FPM socket is
  # already bound, especially on an emulated boot. Never start it here.
  for i in $(seq 1 60); do
    pid="$(systemctl show -p MainPID --value "$unit")"
    if systemctl is-active --quiet "$unit" && [[ "$pid" =~ ^[0-9]+$ ]] && (( pid > 1 )) && test -S "$sock"; then
      break
    fi
    sleep 2
  done
  systemctl is-active --quiet "$unit"
  test "$pid" -gt 1
  test -S "$sock"
  test "$(stat -c %U:%a "/etc/mpn/php-profiles/$profile/fpm.conf")" = root:600
  test "$(stat -c %U:%a "/etc/mpn/php-profiles/$profile/conf.d")" = root:700
  if [[ "$ID" == almalinux ]]; then
    ps -p "$pid" -o label= | grep -F ":httpd_t:"
    stat -c %C "$sock" | grep -F ":httpd_var_run_t:"
    stat -c %C "/etc/mpn/php-profiles/$profile/fpm.conf" | grep -F ":httpd_config_t:"
    test "$(getenforce)" = Enforcing
  fi
}
case "$phase" in
  configure)
    baseline
    for site in "$name" "$peer"; do
      mpn site add -name "$site" -kind php -php "$version" -host "$site.example.test" -user "$site"
      mpn site apply -name "$site" -apply
      printf '%s\n' '<?php echo (class_exists("SQLite3") ? "sqlite-on" : "sqlite-off")." ".(function_exists("ioncube_loader_version") ? "loader-on" : "loader-off")." ".PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;' > "/home/$site/htdocs/probe.php"
      chown "$site:$site" "/home/$site/htdocs/probe.php"
      chmod 0644 "/home/$site/htdocs/probe.php"
      if [[ "$ID" == almalinux ]]; then restorecon "/home/$site/htdocs/probe.php"; fi
      probe "$site" "sqlite-on loader-off"
    done
    mpn site info -name "$name" > "$catalog"
    jq '.php_extensions' "$catalog"
    flags=()
    sqlite=sqlite-on; loader=loader-off
    if jq -e '.php_extensions[] | select(.id=="sqlite3") | .loaded and .can_set' "$catalog" >/dev/null; then
      flags+=(-extension sqlite3=false)
      sqlite=sqlite-off
    fi
    if jq -e '.php_extensions[] | select(.id=="ioncube") | (.loaded|not) and .can_set' "$catalog" >/dev/null; then
      test -s "/opt/mpn/ioncube/$version/ioncube_loader.so"
      flags+=(-extension ioncube=true)
      loader=loader-on
    elif [[ -s "/opt/mpn/ioncube/$version/ioncube_loader.so" ]]; then
      # This is a verified capability limitation, not a successful loader
      # test. Match the exact ELF condition independently, check rejection,
      # and prove the two sites continue serving with SELinux enforcing.
      test "$ID" = almalinux
      test "$machine" = aarch64
      readelf -d "/opt/mpn/ioncube/$version/ioncube_loader.so" | grep -Eq '\(TEXTREL\)|\(FLAGS\).*TEXTREL'
      jq -e '.php_extensions[] | select(.id=="ioncube") | (.loaded|not) and (.can_set|not) and .reason=="no_compatible_loader"' "$catalog" >/dev/null
      if mpn site extensions -name "$name" -php "$version" -extension ioncube=true -apply; then
        echo "unexpected acceptance of incompatible ARM64 ionCube" >&2; exit 1
      fi
      test "$(getenforce)" = Enforcing
      getsebool httpd_execmem | grep -Fx 'httpd_execmem --> off'
      probe "$name" "sqlite-on loader-off"
      probe "$peer" "sqlite-on loader-off"
      echo "IONCUBE_UNSUPPORTED_TEXTREL os=$os release=$release arch=$machine php=$version"
      touch "$isolated_file.incompatible"
    fi
    if (( ${#flags[@]} == 0 )); then
      # The old custom EL runtime can compile SQLite into PHP itself.
      # Only that independently verified incompatibility permits a
      # baseline-only lifecycle test; do not report an extension pass.
      test -f "$isolated_file.incompatible"
      echo "LEGACY_PHP_BASELINE_ONLY php=$version"
    fi
    if mpn site extensions -name "$name" -php "$version" -extension not-a-module=true -apply; then
      echo "unexpected acceptance of unknown module" >&2; exit 1
    fi
    probe "$name" "sqlite-on loader-off"
    if (( ${#flags[@]} > 0 )); then
      mpn site extensions -name "$name" -php "$version" "${flags[@]}" -apply
      assert_isolated
      touch "$isolated_file"
    fi
    printf '%s %s\n' "$sqlite" "$loader" > "$expected_file"
    probe "$name" "$sqlite $loader"
    probe "$peer" "sqlite-on loader-off"
    baseline
    echo "LEGACY_PHP_BEFORE_REBOOT_PASS php=$version"
    ;;
  verify)
    if [[ -f "$isolated_file" ]]; then
      assert_isolated
    else
      test -f "$isolated_file.incompatible"
      systemctl is-active --quiet "$shared"
      test -z "$(find /etc/systemd/system -maxdepth 1 -name "mpn-php-site-$name-*.service" -print -quit)"
    fi
    probe "$name" "$(cat "$expected_file")"
    probe "$peer" "sqlite-on loader-off"
    if [[ -f "$isolated_file" ]]; then
      unit="$(mpn site info -name "$name" | jq -er '.run_detail')"
      mpn site extensions -name "$name" -php "$version" -apply
      probe "$name" "sqlite-on loader-off"
      probe "$peer" "sqlite-on loader-off"
      test ! -e "/etc/systemd/system/$unit"
      test ! -e "/etc/mpn/php-profiles/${unit%.service}"
      echo "LEGACY_PHP_EXTENSION_PROFILE_PASS php=$version"
    else
      echo "LEGACY_PHP_BASELINE_REBOOT_PASS php=$version"
    fi
    baseline
    mpn site remove -name "$name" -purge -apply
    probe "$peer" "sqlite-on loader-off"
    mpn site remove -name "$peer" -purge -apply
    if [[ "$ID" == almalinux ]]; then test "$(getenforce)" = Enforcing; fi
    echo "LEGACY_PHP_PLATFORM_PASS os=$os release=$release arch=$machine php=$version"
    ;;
  *) exit 2;;
esac
