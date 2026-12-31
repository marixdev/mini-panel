package installer

import (
	"fmt"
	"runtime"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

// These are the SHA-256 digests of the immutable candidate assets published
// from successful mpn-packages runs 52891661727 and 52892857465. Both the executable archive
// and its runtime APK dependency list must pass verification.
const alpinePHPSourceRelease = "https://github.com/marixdev/mpn-packages/releases/download/alpine-php-3.25-optional-rc1/"

type alpinePHPSourcePin struct {
	version, archive, libraries string
}

var alpinePHPSourcePins = map[string]alpinePHPSourcePin{
	"5.6/amd64": {"5.6.40", "b346c6b373af71002f072aeb100afc47cfba24c855df8d6be7bb50a59946cabf", "32cfd6b8150f4a371824461472eb1bbd6cf63edf63024d4c8dcdf9a154977b50"},
	"5.6/arm64": {"5.6.40", "307b6e075c524ee16dea142105110e15732925e05d4e2170080ef962ee78a525", "40fe5574fffaea48122ebfd41124e89d1ce53934cd0e907d5dc4355a56fa6c83"},
	"7.0/amd64": {"7.0.33", "35821a155bbcac99f548c201ed56619c27875695b90408ec1e88baf85f4af1f8", "3f880e5638a6b4398b5b26cd0be1ededad03a86322712d4c5e4f390200bf19c4"},
	"7.0/arm64": {"7.0.33", "f261ba00b5820f2167dc6be9a0f1a6ac54cc9b9efe24740615767eb1f090f2aa", "e1f026626f31b33ebb760dab2f4e0cc72819f3b90357477df750a92a06d37cef"},
	"7.1/amd64": {"7.1.33", "67338988c43d8cd29a38112d07439551ab213110851e6df636213a397d403c58", "3f880e5638a6b4398b5b26cd0be1ededad03a86322712d4c5e4f390200bf19c4"},
	"7.1/arm64": {"7.1.33", "2e29796dcb6f7ea69c80c5d459b3a3cbaac4141976832ad1f4e8c90c5e655946", "e1f026626f31b33ebb760dab2f4e0cc72819f3b90357477df750a92a06d37cef"},
	"7.2/amd64": {"7.2.34", "30241e56a171123138a3a3d2bb8249f290692c757e9a71cd94d357510472c599", "3f880e5638a6b4398b5b26cd0be1ededad03a86322712d4c5e4f390200bf19c4"},
	"7.2/arm64": {"7.2.34", "9ef4366b9bf41f42a16ff4ee01f4b3bf9d035d2e789840f0fe0019f50732573c", "e1f026626f31b33ebb760dab2f4e0cc72819f3b90357477df750a92a06d37cef"},
	"7.3/amd64": {"7.3.33", "02875cab450393a89a1720f756301b16ab2a1ad7e687d10b863d3578f65b4a77", "3f880e5638a6b4398b5b26cd0be1ededad03a86322712d4c5e4f390200bf19c4"},
	"7.3/arm64": {"7.3.33", "f7034987d7bf0b4e9e9538848cd8136aa0ce177f74f29239b6af5e38053f934b", "e1f026626f31b33ebb760dab2f4e0cc72819f3b90357477df750a92a06d37cef"},
	"7.4/amd64": {"7.4.33", "e9ac0d4fff980da25e0b780fce003f7ebaf2402d1723e72beb5339b8f22fa265", "7803050778d2f39b16cf7919aaa8429017314261f866ac4df552f1ca73a602a9"},
	"7.4/arm64": {"7.4.33", "a9e63b49fbe3e096fc118f434e56770f27fbe696783e07f6760de08f598f73a9", "0525e01b1d68bfc6505389fe4ced4b98d1a513c94f354285126c3afc4ea6f9d1"},
	"8.0/amd64": {"8.0.30", "a7822f7cdc86c7fc66257377f62967f41fdc51f48c3dcb4bc5d2bc2672d2c62c", "7803050778d2f39b16cf7919aaa8429017314261f866ac4df552f1ca73a602a9"},
	"8.0/arm64": {"8.0.30", "d2f96246d4887e46ffe8164726b43d0f8374cb624e55de94b3667c9b7146caa6", "0525e01b1d68bfc6505389fe4ced4b98d1a513c94f354285126c3afc4ea6f9d1"},
	"8.1/amd64": {"8.1.34", "5dd5333c2e2020007bc8a158060138e8d94d4892bc2aa3c25130084961f9506e", "7646edc5e00d9c119f357fec3f8a66d52e69c89bb7491f1128a76041f10a40fb"},
	"8.1/arm64": {"8.1.34", "8b6ff6807e2f8557c329b40ed2730a9123f8d238f41a1a3fcd8dd184d9130093", "5bf6a3fc9042fdd4a6dabd0ce101cf0ea8a85bafb6eb73435a51de34fff34769"},
	"8.2/amd64": {"8.2.36", "7d4df29407a0b4e3e39aacd74a1823b4e4e82e252fa6d25792e771d29f95b7db", "7646edc5e00d9c119f357fec3f8a66d52e69c89bb7491f1128a76041f10a40fb"},
	"8.2/arm64": {"8.2.36", "86fbfe81b79d5ca335e5ad3e0dd969057e0857f954f69243ab183128fbcb31e0", "5bf6a3fc9042fdd4a6dabd0ce101cf0ea8a85bafb6eb73435a51de34fff34769"},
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
"$prefix/bin/php" -r 'foreach (array("mysqli","pdo_mysql","pgsql","pdo_pgsql","pdo_sqlite","sqlite3","curl","openssl","zip","mbstring","gd","xml","Zend OPcache","bcmath","exif","ftp","soap","sockets") as $m) {if (!extension_loaded($m)) exit(1);} $db=new SQLite3(":memory:"); exit($db->querySingle("SELECT 42") == 42 ? 0 : 1);'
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
