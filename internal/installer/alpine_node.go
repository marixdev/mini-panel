package installer

import (
	"fmt"
	"runtime"

	"mpn/internal/distro"
)

// Immutable candidate package assets from mpn-packages run 52788815277.
// Archives and included licenses are independently pinned; no runtime fetch of
// an untrusted checksum list, no glibc compatibility shim, no obsolete APK repo.
const alpineNodeRelease = "https://github.com/marixdev/mpn-packages/releases/download/alpine-node-3.25-rc1/"

type alpineNodePin struct{ version, archive, license string }

var alpineNodePins = map[string]alpineNodePin{
	"18/amd64": {"v18.20.8", "7f2dae2c88064c10df24a076cd923dd5dafa315e7847e26084b1976aef041af3", "66233b87054d6bca9b0c2f23b027bb2caf1ebd961a6f981616d098dade33af34"},
	"18/arm64": {"v18.20.8", "04ab76d8b6b5ff7b4699ce446beffcc8ea6f7140032c98cfc6f8f9cfd70a1112", "66233b87054d6bca9b0c2f23b027bb2caf1ebd961a6f981616d098dade33af34"},
	"20/amd64": {"v20.20.2", "8c9f5d4719384189c5434b494db99dd62f465d4a2bf29e2a539636cae9849f9e", "70c7a59521f41ccfe5bb0193677b77a44ed43ad4fe59203fa408afa538214949"},
	"20/arm64": {"v20.20.2", "9fa3a9463fa78a1f2e0c9e9ef228f2801caed547aac712a75eb1d1bc14021bb0", "70c7a59521f41ccfe5bb0193677b77a44ed43ad4fe59203fa408afa538214949"},
	"22/amd64": {"v22.24.0", "ab0d352b81fc893d831a9fd66ac0c372b3e6a5ebde0b5a354c54b52ecc4c6eed", "c738ae413cf561f174e34f6961f8ca458aae2369a73640dda6234c629b98bcc4"},
	"22/arm64": {"v22.24.0", "e2b871ab42583408cf78777c134b0fb8b07006852410112b13f585fa36a8ccfa", "c738ae413cf561f174e34f6961f8ca458aae2369a73640dda6234c629b98bcc4"},
	"24/amd64": {"v24.24.0", "8a3ab2bfac73dcd587abb73d1a13875bbade17814b0293b24b91eb62de550015", "0d3371e921ea91519c5fb046f169eb2fb3ac3a9cee53d06a7e87604425dc491b"},
	"24/arm64": {"v24.24.0", "c95d4cd64d0e0e70ae4e815dc4ac280b94d14963c19c65dbfd5017f01dc74725", "0d3371e921ea91519c5fb046f169eb2fb3ac3a9cee53d06a7e87604425dc491b"},
	"26/amd64": {"v26.15.1", "2a0fb51b50a0297bb583d1b2a0a51a69cac70870c533ffa850f10896a281d6f7", "1566d3e45ef9276ddbf693d9eb7e4fa60d25261c13f9feebb800158294d88cc8"},
	"26/arm64": {"v26.15.1", "60bb94aa6dc08244d6426acc71554f1c8c0c7f31265e62ec91d898e758687f4d", "1566d3e45ef9276ddbf693d9eb7e4fa60d25261c13f9feebb800158294d88cc8"},
}

func AlpineNodeAvailable(major string) bool {
	_, ok := alpineNodePins[major+"/"+runtime.GOARCH]
	return ok
}

func AlpineNodePlan(major string) (Plan, error) {
	pin, ok := alpineNodePins[major+"/"+runtime.GOARCH]
	if !ok {
		return nil, fmt.Errorf("no verified Alpine Node.js %s package for %s", major, runtime.GOARCH)
	}
	name := "node-" + major + "-alpine3.25-" + runtime.GOARCH
	return Plan{{Name: "Node.js " + major + " (native Alpine musl)", Actions: []Action{
		Run(distro.Alpine.InstallCommand("ca-certificates", "curl", "libstdc++", "libgcc", "libatomic")...),
		Run("sh", "-ec", alpineNodeInstall, "mpn-node-install", major, alpineNodeRelease+name, pin.archive, pin.license, pin.version),
	}}}, nil
}

const alpineNodeInstall = `set -eu
major=$1; base=$2; archive_sha=$3; license_sha=$4; expected=$5
root=/opt/node
if [ ! -e "$root" ] && [ ! -L "$root" ]; then
  install -d -o root -g root -m 0755 "$root"
fi
[ -d "$root" ] && [ ! -L "$root" ] && [ "$(stat -c %u "$root")" = 0 ] || exit 1
mode=$(stat -c %a "$root")
[ "$((0$mode & 022))" = 0 ] || { echo "Node.js directory must not be group/world writable" >&2; exit 1; }
lock="$root/.mpn-install-$major"
mkdir -m 0700 "$lock" || { echo "Node.js installation is already running" >&2; exit 1; }
tmp=
trap '[ -z "$tmp" ] || rm -rf -- "$tmp"; rmdir "$lock"' EXIT
[ ! -e "$root/$major" ] && [ ! -L "$root/$major" ] || { echo "Node.js major is already installed" >&2; exit 1; }
tmp=$(mktemp -d "$root/.mpn-node-$major.XXXXXX")
curl --proto '=https' --proto-redir '=https' -fLSs --retry 3 "$base.tar.gz" -o "$tmp/archive"
curl --proto '=https' --proto-redir '=https' -fLSs --retry 3 "$base-LICENSE.txt" -o "$tmp/LICENSE"
printf '%s  %s\n' "$archive_sha" "$tmp/archive" | sha256sum -c -
printf '%s  %s\n' "$license_sha" "$tmp/LICENSE" | sha256sum -c -
mkdir -m 0755 "$tmp/runtime"
tar -xzf "$tmp/archive" -C "$tmp/runtime" --no-same-owner
test -x "$tmp/runtime/bin/node"
test -f "$tmp/runtime/include/node/node.h"
version=$("$tmp/runtime/bin/node" --version)
test "$version" = "$expected"
printf '%s\n' "$version" | grep -Eq "^v$major\\.[0-9]+\\.[0-9]+$"
PATH="$tmp/runtime/bin:/usr/bin:/bin" "$tmp/runtime/bin/npm" --version
install -m 0644 "$tmp/LICENSE" "$tmp/runtime/LICENSE"
chmod -R go-w "$tmp/runtime"
dest="$root/$version-musl"
[ ! -e "$dest" ] && [ ! -L "$dest" ] || { echo "Node.js release directory already exists" >&2; exit 1; }
mv "$tmp/runtime" "$dest"
ln -s "$dest" "$root/$major"
`
