package installer

import (
	"fmt"
	"runtime"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

// These are the SHA-256 digests of the immutable candidate assets published
// from successful mpn-packages run 52801556127. Both the executable archive
// and its runtime APK dependency list must pass verification.
const alpinePHPSourceRelease = "https://github.com/marixdev/mpn-packages/releases/download/alpine-php-3.25-pg-rc2/"

type alpinePHPSourcePin struct {
	version, archive, libraries string
}

var alpinePHPSourcePins = map[string]alpinePHPSourcePin{
	"5.6/amd64": {"5.6.40", "b902d0479671259f4295fa0ca575ac84985ba00fc3491f0c46281c1c720dd6c5", "32cfd6b8150f4a371824461472eb1bbd6cf63edf63024d4c8dcdf9a154977b50"},
	"5.6/arm64": {"5.6.40", "a2cb74992fd273d14d114de161f535995903597c3290b318494e7cf998fc7c89", "40fe5574fffaea48122ebfd41124e89d1ce53934cd0e907d5dc4355a56fa6c83"},
	"7.0/amd64": {"7.0.33", "69a5e999a424158f32512694f7e99ba23c8196749329fe8c0e4e5e3d1ca78fb3", "3f880e5638a6b4398b5b26cd0be1ededad03a86322712d4c5e4f390200bf19c4"},
	"7.0/arm64": {"7.0.33", "1c596bbad6f2818b9b0146d0945be6135eec608d9efc2bdf36285449d9e07e7b", "e1f026626f31b33ebb760dab2f4e0cc72819f3b90357477df750a92a06d37cef"},
	"7.1/amd64": {"7.1.33", "60eefbf0047d52bd6070a17641a639ddc8a21687b3f0bd4b17ed1376e2a2bddc", "3f880e5638a6b4398b5b26cd0be1ededad03a86322712d4c5e4f390200bf19c4"},
	"7.1/arm64": {"7.1.33", "6bac5025301d80958c2c293fccadea4f9e3a300ae7f80a92904f575dd1fe0471", "e1f026626f31b33ebb760dab2f4e0cc72819f3b90357477df750a92a06d37cef"},
	"7.2/amd64": {"7.2.34", "da232398416c9ca9c6ee1a6774844b01578f05e0422130bc6c54bb9520c4e70e", "3f880e5638a6b4398b5b26cd0be1ededad03a86322712d4c5e4f390200bf19c4"},
	"7.2/arm64": {"7.2.34", "37da74946f7a5874048b7f2edaaecc23ffc428181199384d6cf7b70ab3b11f16", "e1f026626f31b33ebb760dab2f4e0cc72819f3b90357477df750a92a06d37cef"},
	"7.3/amd64": {"7.3.33", "5c4ccda0317af4980289e260ebc14c7cc6f1b856d3c561ee20cd6d3f74140241", "3f880e5638a6b4398b5b26cd0be1ededad03a86322712d4c5e4f390200bf19c4"},
	"7.3/arm64": {"7.3.33", "b6433f491d593df24f3195d75e880c63068009904c72e5ffedff684045627d1a", "e1f026626f31b33ebb760dab2f4e0cc72819f3b90357477df750a92a06d37cef"},
	"7.4/amd64": {"7.4.33", "6b932a027cd33986d23f70607f0967edbad29de5d595f2ae2423e0c51a15f4eb", "7803050778d2f39b16cf7919aaa8429017314261f866ac4df552f1ca73a602a9"},
	"7.4/arm64": {"7.4.33", "375729fa8c7b490f991c41035fc0bc8432121d96f2438caa0f5c2289510e199d", "0525e01b1d68bfc6505389fe4ced4b98d1a513c94f354285126c3afc4ea6f9d1"},
	"8.0/amd64": {"8.0.30", "7a7c6004fca2d8fc9b4ead044856adcdf9f02884a1e896e3b16c5cfb0a6b8ca8", "7803050778d2f39b16cf7919aaa8429017314261f866ac4df552f1ca73a602a9"},
	"8.0/arm64": {"8.0.30", "6f1794ab008300ff46e870923d962d7d5a56b48c5d23f9f1047979eb254a1f0a", "0525e01b1d68bfc6505389fe4ced4b98d1a513c94f354285126c3afc4ea6f9d1"},
	"8.1/amd64": {"8.1.34", "e576d34120e939f8d062ba297c95d4f2037e46117ee909b29991e06ac278509e", "7646edc5e00d9c119f357fec3f8a66d52e69c89bb7491f1128a76041f10a40fb"},
	"8.1/arm64": {"8.1.34", "0e69ea6e163346a8b986f22a09b8d139548b84ece1e57c405ea7dbfd3f67b048", "5bf6a3fc9042fdd4a6dabd0ce101cf0ea8a85bafb6eb73435a51de34fff34769"},
	"8.2/amd64": {"8.2.36", "7fc602b9537929972f8620b627c7aabb130e925bc56cb2174d89365c3fb95682", "7646edc5e00d9c119f357fec3f8a66d52e69c89bb7491f1128a76041f10a40fb"},
	"8.2/arm64": {"8.2.36", "4d77bf46e98c40e7c7ed0eafa198e11d5b85949d794655848003ff96184713d9", "5bf6a3fc9042fdd4a6dabd0ce101cf0ea8a85bafb6eb73435a51de34fff34769"},
}

// No FPM master is started or enabled on installation: each active site
// gets a pool and uses its own account. Legacy modules compiled into the
// binary are not presented as individually unloadable shared extensions.
func alpineSourcePHPPlan(v string, p tune.Profile) (Plan, error) {
	pin, ok := alpinePHPSourcePins[v+"/"+runtime.GOARCH]
	if !ok || !distro.AlpineSourcePHP(v) {
		return nil, fmt.Errorf("no tested source PHP %s build for Alpine %s", v, runtime.GOARCH)
	}
	f := distro.Alpine
	p = p.AlpineLowMemory()
	name := "php-" + pin.version + "-alpine3.25-" + runtime.GOARCH
	prefix := "/opt/mpn/php/" + v
	service := f.PHPService(v)
	acts := []Action{
		Run("sh", "-ec", alpineSourcePHPInstall, "mpn-alpine-php", alpinePHPSourceRelease+name, pin.archive, pin.libraries, v, pin.version),
		WriteFile(f.PHPConfDir(v)+"99-mpn-opcache.ini", p.OpcacheINIFor(v), 0644),
		WriteFile("/etc/init.d/"+service, fmt.Sprintf(alpineSourcePHPService, prefix, service), 0755),
		Run("rc-update", "-u"),
	}
	acts = append(acts, ionCubeStageActions(f, v)...)
	return Plan{{Name: "PHP " + v + " source runtime on Alpine (legacy candidate)", Actions: acts}}, nil
}

const alpineSourcePHPInstall = `set -eu
base=$1; archive_sha=$2; libraries_sha=$3; version=$4; full_version=$5
prefix="/opt/mpn/php/$version"
[ ! -e "$prefix" ] && [ ! -L "$prefix" ] || { echo "PHP runtime slot already exists" >&2; exit 1; }
install -d -m 0755 -o root -g root /opt/mpn/php
work=$(mktemp -d /opt/mpn/php/.stage.XXXXXXXX)
moved=0
success=0
cleanup() {
  if [ "$moved" -eq 1 ] && [ "$success" -eq 0 ]; then rm -rf "$prefix"; fi
  rm -rf "$work"
}
trap cleanup EXIT
curl -fsSL --retry 3 --proto '=https' --proto-redir '=https' "$base.tar.xz" -o "$work/runtime.tar.xz"
curl -fsSL --retry 3 --proto '=https' --proto-redir '=https' "$base-runtime-libraries.txt" -o "$work/libraries.txt"
printf '%s  %s\n' "$archive_sha" "$work/runtime.tar.xz" | sha256sum -c -
printf '%s  %s\n' "$libraries_sha" "$work/libraries.txt" | sha256sum -c -
test -s "$work/libraries.txt"
set -- ca-certificates xz tar
while IFS= read -r lib; do
  printf '%s\n' "$lib" | grep -Eq '^[A-Za-z0-9_.+-]+[.]so([.][0-9]+)*$'
  set -- "$@" "so:$lib"
done < "$work/libraries.txt"
apk add --no-cache "$@"
tar -xJf "$work/runtime.tar.xz" -C "$work"
test -d "$work$prefix" && test ! -L "$work$prefix"
# Recheck before moving: never replace another runtime or its configuration.
test ! -e "$prefix" && test ! -L "$prefix"
mv "$work$prefix" "$prefix"
moved=1
test "$("$prefix/bin/php" -r 'echo PHP_VERSION;')" = "$full_version"
"$prefix/bin/php" -r 'foreach (array("mysqli","pdo_mysql","pgsql","pdo_pgsql","pdo_sqlite","sqlite3","curl","openssl","zip","mbstring","gd","xml","Zend OPcache") as $m) {if (!extension_loaded($m)) exit(1);} $db=new SQLite3(":memory:"); exit($db->querySingle("SELECT 42") == 42 ? 0 : 1);'
# Use a temporary pool for configuration validation only; never leave a
# default pool that could start before a managed website exists.
cat >"$work/check.conf" <<EOF
[global]
error_log = /dev/stderr
[verification]
user = nobody
group = nobody
listen = $work/check.sock
pm = ondemand
pm.max_children = 1
EOF
"$prefix/sbin/php-fpm" -t -y "$work/check.conf"
success=1
`

const alpineSourcePHPService = `#!/sbin/openrc-run
description="Mini Panel source PHP-FPM"
command=%[1]s/sbin/php-fpm
command_args="-F"
command_background=true
pidfile="/run/%[2]s-supervisor.pid"
extra_started_commands="reload"
depend() { need localmount; before nginx; }
start_pre() {
    checkpath -d -m 0755 -o root:root /run/%[2]s
    "$command" -t || return 1
}
reload() {
    "$command" -t || return 1
    pid="$(cat "$pidfile")" || return 1
    case "$pid" in ''|*[!0-9]*) return 1;; esac
    [ "$(readlink "/proc/$pid/exe")" = "$command" ] || return 1
    kill -USR2 "$pid"
}
`
