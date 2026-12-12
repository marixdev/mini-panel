package provision

import (
	"fmt"

	"mpn/internal/benix"
	"mpn/internal/installer"
	"mpn/internal/site"
)

const BenixVersion = benix.Version

// Download and write under the website account. The script never runs the
// downloaded executable. systemd starts it with the same unprivileged identity.
func benixInstall(s site.Site) installer.Step {
	const install = `
set -eu
umask 077
root=$1
state=$2
base=$3
mkdir -p -- "$state"
test -x "$root/benix-server" && exit 0
case "$(uname -m)" in
	x86_64) arch=amd64 ;;
	aarch64) arch=arm64 ;;
	*) echo "Benix requires Linux amd64 or arm64" >&2; exit 1 ;;
esac
asset=benix-server-linux-$arch
tmp=$(mktemp -d -- "$root/.benix-download.XXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
curl -fsSL --proto '=https' --proto-redir '=https' --max-time 90 --max-filesize 1048576 -o SHA256SUMS "$base/SHA256SUMS"
curl -fsSL --proto '=https' --proto-redir '=https' --max-time 90 --max-filesize 104857600 -o "$asset" "$base/$asset"
awk -v file="$asset" '$2 == file && length($1) == 64 && $1 !~ /[^0-9a-f]/ {print $1 "  " file; n++} END {if (n != 1) exit 1}' SHA256SUMS > expected
sha256sum --strict -c expected
chmod 0700 "$asset"
mv -T -- "$asset" "$root/benix-server"
`
	return installer.Step{Name: "Install Benix " + BenixVersion, Actions: []installer.Action{
		installer.Run("runuser", "-u", s.User, "--", "/bin/sh", "-c", install, "benix-install", s.Root,
			"/home/"+s.User+"/.benix", "https://github.com/marixdev/benix/releases/download/v"+BenixVersion),
	}}
}

func benixHealth(s site.Site) installer.Action {
	return installer.Run("curl", "-fsS", "--max-time", "5", "--retry", "8", "--retry-connrefused", "--retry-delay", "1",
		fmt.Sprintf("http://127.0.0.1:%d/health", s.NodePort))
}
