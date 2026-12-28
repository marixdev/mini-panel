package installer

import (
	"runtime"

	"mpn/internal/distro"
	"mpn/internal/site"
)

// Official 15.5-series archives observed in the disposable CI compatibility
// probe. Fail closed on changed bytes; refresh pins after upstream updates.
// Staging does not edit php.ini or enable the extension for any website.
func ionCubeArchive(f distro.Family, arch, v string) (archive, sha, member string) {
	if !site.ValidPHPVersion(v) || v == "8.0" {
		return "", "", ""
	}
	if f == distro.Alpine {
		if arch != "amd64" || v < "7.1" {
			return "", "", ""
		}
		return "ioncube_loaders_lin-musl_x86-64.tar.gz", "5c7d7913ceca745253d4bf99df3e7d11b16db34fca4fd6dc16feccd642ecdf8b", "ioncube/ioncube_loader_lin-musl_" + v + ".so"
	}
	if f != distro.Debian && f != distro.EL {
		return "", "", ""
	}
	switch arch {
	case "amd64":
		return "ioncube_loaders_lin_x86-64.tar.gz", "739962bd012e77ee82bf01f77a9641f050e4be057f0a5d1a95fe59ce11fd62ba", "ioncube/ioncube_loader_lin_" + v + ".so"
	case "arm64":
		return "ioncube_loaders_lin_aarch64.tar.gz", "b091974aa80a76bd798d71fd5209797d93749b0be13eaff978a3dbe0106b9e1f", "ioncube/ioncube_loader_lin_" + v + ".so"
	}
	return "", "", ""
}

func ionCubeStageActions(f distro.Family, v string) []Action {
	archive, sha, member := ionCubeArchive(f, runtime.GOARCH, v)
	if archive == "" {
		return nil
	}
	return []Action{Run("sh", "-c", ionCubeStageScript, "mpn-ioncube", archive, sha, member, f.PHPCLIBinary(v), "/opt/mpn/ioncube/"+v+"/ioncube_loader.so")}
}

const ionCubeStageScript = `set -eu
archive=$1; sha=$2; member=$3; php=$4; dest=$5
work=$(mktemp -d) || { echo "warning: could not create ionCube staging directory" >&2; exit 0; }
trap 'rm -rf "$work"' EXIT
stage() {
  curl -fLSs --retry 2 --connect-timeout 15 --max-time 90 --proto '=https' --proto-redir '=https' "https://downloads.ioncube.com/loader_downloads/$archive" -o "$work/loader.tar.gz" || return 1
  printf '%s  %s\n' "$sha" "$work/loader.tar.gz" | sha256sum -c - || return 1
  tar -xOzf "$work/loader.tar.gz" "$member" > "$work/loader.so" || return 1
  [ -s "$work/loader.so" ] || return 1
  "$php" -n -d "zend_extension=$work/loader.so" -r 'exit(function_exists("ioncube_loader_version") ? 0 : 1);' || return 1
  install -d -m 0755 -o root -g root "$(dirname "$dest")" || return 1
  staged=$(mktemp "$(dirname "$dest")/.ioncube.XXXXXXXX") || return 1
  if ! install -m 0644 -o root -g root "$work/loader.so" "$staged" || ! mv -f "$staged" "$dest"; then
    rm -f "$staged"
    return 1
  fi
}
if stage; then
  echo "ionCube Loader staged (disabled): $dest"
else
  echo "warning: ionCube Loader unavailable or incompatible; PHP remains installed and the loader is not enabled" >&2
fi
`
