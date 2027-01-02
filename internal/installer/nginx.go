package installer

import (
	"fmt"
	"runtime"
	"strings"

	"mpn/internal/distro"
	"mpn/internal/osinfo"
)

// One nginx version on every system. A dynamic module only loads into the exact nginx it was built for, and each distribution ships a
// different nginx (1.18 to 1.28), so the panel uses nginx 1.30.9 from nginx.org and loads two modules built for that version by
// github.com/marixdev/mpn-packages. Ubuntu 26.04 kept the nginx and the packaged modules of the distribution until 1.2.2, when
// nginx.org had no package for it (see osinfo.Target.NginxOrg and NginxUpgradeActions).
const (
	NginxVersion = "1.30.9"
	// nginxSigningFPR is a fingerprint in the signing key nginx.org publishes; the key is refused when it is not there.
	nginxSigningFPR = "573BFD6B3D8FBC641079A6ABABF5BD827BD9BF62"

	modulesRelease = "nginx-1.30.9-glibc-rc1"
	// The repository was called mpn-nginx-modules until 2026-11-13; GitHub sends the old address to this one.
	modulesBase = "https://github.com/marixdev/mpn-packages/releases/download/" + modulesRelease

	nginxModulesEnabled = "/etc/nginx/modules-enabled"
	nginxKeyring        = "/usr/share/keyrings/nginx-archive-keyring.gpg"
)

// moduleRelease holds both matching modules for Debian, Ubuntu and the RHEL family.
// Alpine uses the same Nginx version but its experimental modules are built separately.
func moduleRelease(t osinfo.Target) string {
	return modulesBase
}

// Module kinds.
const (
	ModPageSpeed   = "pagespeed"
	ModModSecurity = "modsecurity"
)

// moduleSums are the SHA-256 of the files of the release above, by system and CPU (see moduleKey). A file that does not match is never
// installed.
var moduleSums = map[string]map[string]string{
	ModPageSpeed: {
		"jammy":          "0f7a8b0ba2bc48377eadaed41d1c859f2f26c5f0022fb841723aed8472fff1e3",
		"jammy-arm64":    "18f9fe79d1bdb68cd57280112a71d7117e02a5b9dfc2c6a1ab88fa54a5cd0243",
		"noble":          "6974b8e99f2fce25cab37656ae5af7bf11c6839a24d58a9bc76ebeea9fc1afb9",
		"noble-arm64":    "5e9842db5f0b3625d9622a3420250fdce65a9f1f1791c5d2830a4434203f0f5d",
		"resolute":       "edbe45bd4ccf2a6a09f09fa2a94c973455c723d662e3f9db7636251d72f41d3d",
		"resolute-arm64": "54036b3a54622dfb86e6b5d803dea2324e3a97be6001896dec9662b9a9dbd245",
		"bookworm":       "4bdfffcd7bff09ac52a14178becbeec160cfa594d6a89340d19f1f7e8669741c",
		"bookworm-arm64": "0c402ce346638a8f703763096ade253fc6ae9af25394b54651cf700a061a483a",
		"trixie":         "7cbf30d63ea81914fff9ba0660994c737da38044f47224c3f1ea9f457d87f32e",
		"trixie-arm64":   "effdd423b9634373696f03a7be35fb427e3a926ffd47f5caf91f6a36f8775a49",
		"el9":            "117af5cedce51d620208f17abe96b6b33fec1bd532717c689bd4b33bb1a9a964",
		"el9-arm64":      "70918742ac6e07859948409abc72698932de1d489c40eab758c849c3044509c6",
		"el10":           "aca5545c6ac84644844156d9cd1b05f0c292131432c28db9085833873edcd415",
		"el10-arm64":     "46ae407277366a3dbe633c7d0ec0a8bb27e045c394268b457a3bb015c20e483d",
	},
	ModModSecurity: {
		"jammy":          "89b775e79caf38888fe3d8f80df890e4ea43747f6fcf6016b91c975a78eed349",
		"jammy-arm64":    "c84333d5dd573587515cdb7619aa122deb24cb835f52322e1341a1f2b9855f59",
		"noble":          "fc91387dacd0f7a55171da2d1d74e6a14058a924dddef04a67362943e644c199",
		"noble-arm64":    "ca686015bc454fc3bddf2cc9a15d7679b989bfb7130b99afc2c066cd6642d813",
		"resolute":       "39a62490507a63651ebefde884a9affd1013ff6b8c54a69259d4810f58c505a5",
		"resolute-arm64": "f265ff5106ce1aad71068def2d4e236abcd705d86c0d50f9166c97c5fa1a4204",
		"bookworm":       "6e0b479f4164475ceaef6d0d0f242f7f43f11bfd98ff5534816d9feccfaf767d",
		"bookworm-arm64": "0af386e482f160cc5d65049466b70520408699373a460bc531358c4deeb46a20",
		"trixie":         "3bc4718219ba783f0d949ad88d02c0348174919bb5c961e88cd41c74423019dd",
		"trixie-arm64":   "2143707b451582d44e610375e13058227a82cb528847feb08f3626873bd902f3",
		"el9":            "62435c122d1b4eca52fea52d116eba490866fadd5eb37fe340270d53b30f91b4",
		"el9-arm64":      "5851976bdbf5b1234f7f7114777e75f2efc28d7cc0078ad0c47ebe2312410f33",
		"el10":           "f319fe6e08ad7088e69c72f514852fd80a1c84721c862f9f18b348ec398b94b8",
		"el10-arm64":     "261cf744c199749ea71dc61a2082b0b406f921d341fb4507bd395ba260e8e13b",
	},
}

var moduleNames = map[string]struct{ file, so, snippet string }{
	ModPageSpeed:   {"ngx_pagespeed_module", "ngx_pagespeed_module.so", "50-mod-pagespeed.conf"},
	ModModSecurity: {"ngx_http_modsecurity_module", "ngx_http_modsecurity_module.so", "50-mod-http-modsecurity.conf"},
}

// moduleKey is the key of moduleSums for a system and a CPU: the codename on x86-64, and the codename with -arm64 on arm64.
func moduleKey(codename, arch string) string {
	if arch == "arm64" {
		return codename + "-arm64"
	}
	return codename
}

// ModuleFile is the name of the release file of a module for a system and a CPU ("amd64" or "arm64", as runtime.GOARCH says):
// ngx_pagespeed_module-trixie-nginx1.30.9.so on x86-64, ngx_pagespeed_module-trixie-nginx1.30.9-arm64.so on arm64.
func ModuleFile(kind, codename, arch string) string {
	suffix := ""
	if arch == "arm64" {
		suffix = "-arm64"
	}
	return fmt.Sprintf("%s-%s-nginx%s%s.so", moduleNames[kind].file, codename, NginxVersion, suffix)
}

// fetchScript downloads a file, compares it with a checksum fixed in this program and only then puts it in place. A file that is
// already there with that checksum is left alone, so running the plan again changes nothing.
func fetchScript(url, sum, dest string) string {
	return `set -e
url='` + url + `'; want='` + sum + `'; dest='` + dest + `'
if [ -f "$dest" ] && [ "$(sha256sum "$dest" | cut -d' ' -f1)" = "$want" ]; then exit 0; fi
t=$(mktemp); trap 'rm -f "$t"' EXIT
curl -fsSL --retry 3 --proto '=https' -o "$t" "$url" || { echo "nginx-module-download: $url could not be downloaded" >&2; exit 1; }
[ "$(sha256sum "$t" | cut -d' ' -f1)" = "$want" ] || { echo "nginx-module-checksum: the file from $url does not match its checksum; not installed" >&2; exit 1; }
install -d -m 0755 "$(dirname "$dest")"
install -m 0644 -o root -g root "$t" "$dest"`
}

// moduleActions puts a module for the pinned nginx in place and makes nginx load it. The caller runs nginx -t and the reload. The file
// is the one built for the CPU of this program, which is the CPU of the machine it runs on.
func moduleActions(t osinfo.Target, kind string) ([]Action, error) {
	sum, ok := moduleSums[kind][moduleKey(t.Codename, runtime.GOARCH)]
	if !ok {
		return nil, fmt.Errorf("there is no %s module for nginx %s on %s %s (%s)", kind, NginxVersion, t.ID, t.Version, runtime.GOARCH)
	}
	n := moduleNames[kind]
	dest := distro.NginxModuleDir() + "/" + n.so
	return []Action{
		Run("sh", "-c", fetchScript(moduleRelease(t)+"/"+ModuleFile(kind, t.Codename, runtime.GOARCH), sum, dest)),
		Run("install", "-d", "-m", "0755", nginxModulesEnabled),
		WriteFile(nginxModulesEnabled+"/"+n.snippet, "# Written by mpn.\nload_module "+dest+";\n", 0o644),
	}, nil
}

// nginxOrgKeyScript fetches the signing key of nginx.org and keeps it only when it holds the fingerprint above.
const nginxOrgKeyScript = `set -eu
t=$(mktemp); trap 'rm -f "$t" ` + nginxKeyring + `.tmp' EXIT
curl -fsSL --retry 3 --proto '=https' https://nginx.org/keys/nginx_signing.key -o "$t"
gpg --batch --with-colons --show-keys "$t" | awk -F: '$1=="fpr"{print $10}' | grep -qx ` + nginxSigningFPR + ` \
  || { echo "the nginx.org signing key is not the one this installer expects" >&2; exit 1; }
gpg --batch --dearmor < "$t" > ` + nginxKeyring + `.tmp
# APT verifies this public key as _apt; the caller may have umask 077.
chmod 0644 ` + nginxKeyring + `.tmp
mv ` + nginxKeyring + `.tmp ` + nginxKeyring

// nginxOrgSources are the apt files that make apt take nginx 1.30.9 from nginx.org and no other version. The pin has a priority above
// 1000, so apt installs that version even over a newer one, and the hold keeps it from moving at all.
func nginxOrgSources(t osinfo.Target) (list, prefs string) {
	c := nginxOrgCodename(t)
	list = "# Written by mpn.\ndeb [signed-by=" + nginxKeyring + "] https://nginx.org/packages/" + t.ID + " " + c + " nginx\n"
	prefs = "# Written by mpn.\nPackage: *\nPin: origin nginx.org\nPin-Priority: 900\n\n" +
		"Package: nginx\nPin: version " + NginxVersion + "-1~" + c + "\nPin-Priority: 1001\n"
	return list, prefs
}

// nginxInstallActions installs nginx, from nginx.org at the fixed version or from the distribution, and holds it there.
func nginxInstallActions(t osinfo.Target) []Action {
	if !t.NginxOrg() {
		return []Action{aptInstall("nginx"), Run("apt-mark", "hold", "nginx")}
	}
	list, prefs := nginxOrgSources(t)
	return []Action{
		aptInstall("gnupg"),
		Run("sh", "-c", nginxOrgKeyScript),
		WriteFile("/etc/apt/sources.list.d/nginx.list", list, 0o644),
		WriteFile("/etc/apt/preferences.d/99-mpn-nginx", prefs, 0o644),
		aptUpdate(),
		aptInstall("nginx=" + NginxVersion + "-1~" + nginxOrgCodename(t)),
		Run("apt-mark", "hold", "nginx"),
		// The modules of the panel load only into this exact build, so any other nginx stops the install here, not later when a module
		// fails to load.
		Run("sh", "-c", `v=$(nginx -v 2>&1); case "$v" in "nginx version: nginx/`+NginxVersion+`"|"nginx version: nginx/`+NginxVersion+` "*) ;; *) echo "nginx `+NginxVersion+` was expected, this machine has: $v" >&2; exit 1;; esac`),
		// The panel's nginx.conf includes both folders, which this package does not make.
		Run("install", "-d", "-m", "0755", nginxModulesEnabled, "/etc/nginx/sites-enabled"),
		Run("rm", "-f", "/etc/nginx/conf.d/default.conf"),
	}
}

// pageSpeedStep makes the PageSpeed module available to nginx: from the build of this project on the systems with nginx.org, and
// from the repository of We-Amp (built for the distribution's own nginx) on a system that keeps its distribution's nginx.
func pageSpeedStep(t osinfo.Target) (Step, error) {
	if !t.NginxOrg() {
		return Step{"nginx pagespeed", []Action{
			Run("sh", "-c", pagespdAptScript),
			aptUpdate(),
			aptInstall("nginx-module-pagespeed"),
			Run("nginx", "-t"),
			ReloadNginx(),
			pageSpeedCacheDir(),
		}}, nil
	}
	acts, err := moduleActions(t, ModPageSpeed)
	if err != nil {
		return Step{}, err
	}
	acts = append(acts,
		Run("nginx", "-t"),
		ReloadNginx(),
		pageSpeedCacheDir(),
	)
	return Step{"nginx pagespeed", acts}, nil
}

// pageSpeedCacheDir is the cache of PageSpeed, which nginx's workers write.
func pageSpeedCacheDir() Action {
	u := distro.WebUser()
	return Run("install", "-d", "-o", u, "-g", u, "-m", "0755", "/var/cache/ngx_pagespeed")
}

// ModsecBaseline is /etc/nginx/modsecurity.conf for a system whose nginx comes from nginx.org: the settings the OWASP rules assume,
// which the Debian package of the connector ships as a file of its own and the library does not. Without SecRequestBodyAccess the
// body of a POST is never looked at, and the other limits are the ones ModSecurity recommends.
const ModsecBaseline = `# Written by mpn: the base settings ModSecurity recommends, which the rules of the OWASP Core Rule Set assume.
SecRequestBodyAccess On
SecRequestBodyLimit 13107200
SecRequestBodyNoFilesLimit 131072
SecRequestBodyLimitAction Reject
SecResponseBodyAccess Off
SecTmpDir /tmp/
SecDataDir /tmp/
SecPcreMatchLimit 1000
SecPcreMatchLimitRecursion 1000
SecArgumentSeparator "&"
SecCookieFormat 0
SecStatusEngine Off
`

// WAFPackagesPlan installs what the web application firewall needs. nginxVersion is the version of the nginx that is installed now
// ("" when unknown): the module built for nginx.org is used only on a machine that really runs that version, so a machine installed
// before the version was fixed keeps getting the module of its distribution.
func WAFPackagesPlan(t osinfo.Target, nginxV string) (Plan, error) {
	// nginxV is the whole output of "nginx -v": a distribution's nginx at the pinned version (Ubuntu 26.04 before 1.2.3 could have
	// had one) still needs the distribution's module.
	nginxVersion, distroNginx := NginxVersionOf(nginxV), DistroNginx(nginxV)
	if t.EL() {
		if nginxVersion != NginxVersion || distroNginx {
			return nil, fmt.Errorf("upgrade nginx to %s before enabling ModSecurity", NginxVersion)
		}
		acts, err := elWAFActions(t)
		if err != nil {
			return nil, err
		}
		return Plan{{Name: "ModSecurity packages", Actions: acts}}, nil
	}
	update := Run("sh", "-c", "apt-get -o DPkg::Lock::Timeout=300 update || true")
	if t.NginxOrg() && !distroNginx && nginxVersion != NginxVersion {
		return nil, fmt.Errorf("upgrade nginx to %s before enabling ModSecurity", NginxVersion)
	}
	if !t.NginxOrg() || distroNginx {
		return Plan{{Name: "ModSecurity packages", Actions: []Action{update, AptInstall("libnginx-mod-http-modsecurity", "modsecurity-crs")}}}, nil
	}
	mod, err := moduleActions(t, ModModSecurity)
	if err != nil {
		return nil, err
	}
	// The library is called libmodsecurity3t64 on the newer systems and libmodsecurity3 on the older ones.
	apt := "DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=300 install -y "
	lib := Run("sh", "-c", apt+"libmodsecurity3t64 modsecurity-crs || "+apt+"libmodsecurity3 modsecurity-crs")
	acts := append([]Action{update, lib}, mod...)
	acts = append(acts, WriteFile("/etc/nginx/modsecurity.conf", ModsecBaseline, 0o644))
	return Plan{{Name: "ModSecurity packages", Actions: acts}}, nil
}

// NginxVersionOf reads the version out of the output of "nginx -v" ("nginx version: nginx/1.30.9"), or "".
func NginxVersionOf(out string) string {
	_, v, ok := strings.Cut(out, "nginx/")
	if !ok {
		return ""
	}
	if i := strings.IndexAny(v, " \r\n"); i >= 0 {
		v = v[:i]
	}
	return v
}
