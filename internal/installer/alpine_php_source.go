package installer

import (
	"fmt"
	"runtime"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

// These are the SHA-256 digests of the immutable candidate assets published
// from successful mpn-packages run 52444123948. Both the executable archive
// and its runtime APK dependency list must pass verification.
const alpinePHPSourceRelease = "https://github.com/marixdev/mpn-packages/releases/download/alpine-php-3.25-rc1/"

type alpinePHPSourcePin struct {
	version, archive, libraries string
}

var alpinePHPSourcePins = map[string]alpinePHPSourcePin{
	"5.6/amd64": {"5.6.40", "87de4e097cacb1a66c6b3aaf9f12bea54dcc5c52a6f2f0764edcb2752c5971ca", "5677b875c3dc17de64918cf1203335d73d792c4e7f01e8b7abb008d161c060b2"},
	"5.6/arm64": {"5.6.40", "fb5f510d46134ffe98ea9415f0659d40e9139b54edde50693fc14f6e8f87a6bb", "903bdee5b57b9f207ca01a86a67249c298ec9edcdde057852efe44d5cce0b11c"},
	"7.0/amd64": {"7.0.33", "49c4513c311307174c515c51852df0d741fa3243d01ef8214464b4d855716bf5", "eac5a1a2d0c321049f901f91bc7367be3d0c5313501053b0557ffb0e9b8e975a"},
	"7.0/arm64": {"7.0.33", "40be9754cf8df0e6b6bfbf6743e178174fccd070a5797b30d88310369372167b", "85b82de746ea57aea8e7bdeadbbf17f8f1a6824f64de0d276fb66415e7bba843"},
	"7.1/amd64": {"7.1.33", "d94ff73f9c6859dbcdee29a40b0f3bc219d9cd089b4a1498d36291004ec627fe", "eac5a1a2d0c321049f901f91bc7367be3d0c5313501053b0557ffb0e9b8e975a"},
	"7.1/arm64": {"7.1.33", "859ec023125f3570b34d8f5e531c68268790df5b3e636d40e087f0085425416d", "85b82de746ea57aea8e7bdeadbbf17f8f1a6824f64de0d276fb66415e7bba843"},
	"7.2/amd64": {"7.2.34", "83a82a1a323dac5d8c22dcd120287672a241d80f0833878ebd050fbade7ee7d8", "eac5a1a2d0c321049f901f91bc7367be3d0c5313501053b0557ffb0e9b8e975a"},
	"7.2/arm64": {"7.2.34", "07f052f92e0efa4924cab620f917e197e83a8efc99a9461c9a937e5c2f803411", "85b82de746ea57aea8e7bdeadbbf17f8f1a6824f64de0d276fb66415e7bba843"},
	"7.3/amd64": {"7.3.33", "2ffd9258a109c560befe07122d4433a74f731be9a29b39a6dcea2f306027a290", "eac5a1a2d0c321049f901f91bc7367be3d0c5313501053b0557ffb0e9b8e975a"},
	"7.3/arm64": {"7.3.33", "7f5aecc490f37a30810c33c53b8c2276d4100f882218fd5ca3e3ca63f3cf7d73", "85b82de746ea57aea8e7bdeadbbf17f8f1a6824f64de0d276fb66415e7bba843"},
	"7.4/amd64": {"7.4.33", "30f3b751e1ee3592544b970fdc39e67e2203a5d5885a2537ce28c00ed1fb9280", "cb7e650e4595381008d6b0b2a2826ab6a20aeacebc3951c61091e61f19026151"},
	"7.4/arm64": {"7.4.33", "06a7175a341e67c9187047c736972f6adc3eeffdde73c66ab99394f84631ae65", "4796736049f4fd7a7487f1a05642743307a8c1a2f784c1abe31bb013b8b07698"},
	"8.0/amd64": {"8.0.30", "aa32365718d50c13338a6ab7f06fb0194b222965b75e10a0ade08ecf2e25f861", "cb7e650e4595381008d6b0b2a2826ab6a20aeacebc3951c61091e61f19026151"},
	"8.0/arm64": {"8.0.30", "c65bfaa6ececd677faa9fb66cd0a04a2d32d9dda92fb297517386808e010bf92", "4796736049f4fd7a7487f1a05642743307a8c1a2f784c1abe31bb013b8b07698"},
	"8.1/amd64": {"8.1.34", "a6e86fae3b152f0c8afd7c1b0425b91fe417c5777ae44990559ce3526c387d99", "28aac01c096f10f24b4f550be335fa4d81ff3f3cfcda159b83a05fb078e8340d"},
	"8.1/arm64": {"8.1.34", "43011856d96811d524f323e2846ca872decb681c1a6d09e1cd110c759446112a", "c923ce812717e4607ca3f7561b16f613f9fd164fb5297425987ff95dd9ab753e"},
	"8.2/amd64": {"8.2.36", "c6941a154ffb4624076d308157d57a82a493e468a1efabee06d33a898e84a28a", "28aac01c096f10f24b4f550be335fa4d81ff3f3cfcda159b83a05fb078e8340d"},
	"8.2/arm64": {"8.2.36", "4ade91729a8422af1d76e60f53cb6a9dc6085d68623b1ae7ee5a0d3b1addabaf", "c923ce812717e4607ca3f7561b16f613f9fd164fb5297425987ff95dd9ab753e"},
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
"$prefix/bin/php" -r 'foreach (array("mysqli","pdo_mysql","pdo_sqlite","sqlite3","curl","openssl","zip","mbstring","gd","xml","Zend OPcache") as $m) {if (!extension_loaded($m)) exit(1);} $db=new SQLite3(":memory:"); exit($db->querySingle("SELECT 42") == 42 ? 0 : 1);'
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
