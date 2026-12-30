package web

import (
	"runtime"

	"mpn/internal/distro"
)

// These are exclusions for the bundled loader, not restrictions on PHP itself.
func ionCubePlatformLimit(f distro.Family, arch, version string) string {
	if version == "" {
		return ""
	}
	switch {
	case version == "8.0":
		return "ioncube.php80"
	case f == distro.Alpine && arch != "amd64":
		return "ioncube.alpinearm"
	case f == distro.Alpine && (version == "5.6" || version == "7.0"):
		return "ioncube.alpinelegacy"
	case f == distro.EL && arch == "arm64" && (version == "5.6" || version == "7.0" || version == "7.1" || version == "7.2" || version == "7.3" || version == "7.4"):
		return "ioncube.elarm"
	}
	return ""
}

// A real runtime catalog takes precedence over the platform predictions.
func overviewIonCubeLimit(o *overview, f distro.Family, arch string) string {
	known := ionCubePlatformLimit(f, arch, o.PHPVersion)
	for _, m := range o.Extensions {
		if m.ID != "ioncube" {
			continue
		}
		if m.Loaded || m.CanSet {
			return ""
		}
		if known != "" {
			return known
		}
		if m.Reason == "no_compatible_loader" {
			return "ioncube.noloader"
		}
	}
	return known
}

func setIonCubeNotices(v *view) {
	if v.Resource.Limited() {
		return
	}
	f, arch := distro.HostFamily(), runtime.GOARCH
	v.IonCubeLimits = make(map[string]string)
	add := func(version string) {
		if reason := ionCubePlatformLimit(f, arch, version); reason != "" {
			v.IonCubeLimits[version] = reason
		}
	}
	for _, version := range v.PHPVersions {
		add(version)
	}
	if v.Over != nil {
		for _, version := range v.Over.PHPVersions {
			add(version)
		}
		v.Over.IonCubeReason = overviewIonCubeLimit(v.Over, f, arch)
		if v.Over.IonCubeReason == "" {
			delete(v.IonCubeLimits, v.Over.PHPVersion)
		} else if v.Over.PHPVersion != "" {
			v.IonCubeLimits[v.Over.PHPVersion] = v.Over.IonCubeReason
		}
	}
}
