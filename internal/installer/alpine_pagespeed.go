package installer

import "fmt"

const AlpinePageSpeedModule = "/usr/lib/nginx/modules/mpn-ngx_pagespeed_module.so"
const alpinePageSpeedBase = "https://github.com/marixdev/mpn-packages/releases/download/alpine-pagespeed-1.30.9-rc1/"

// AlpinePageSpeedStagePlan uses the native musl binaries already tested on
// Alpine 3.25, never glibc compatibility libraries or a user-supplied URL.
func AlpinePageSpeedStagePlan(arch string) (Plan, error) {
	var file, sum string
	switch arch {
	case "amd64":
		file, sum = "ngx_pagespeed_module-alpine3.25-nginx1.30.9.so", "462a3c1efad08e853180e43733c28fce5471335e0306dc8a63e51f6a7e34ee63"
	case "arm64":
		file, sum = "ngx_pagespeed_module-alpine3.25-nginx1.30.9-arm64.so", "6a4ff0366afa89394af0af6b976a6f0081d94e704646c60ccf95caa331f0de86"
	default:
		return nil, fmt.Errorf("native PageSpeed unavailable on %s", arch)
	}
	if AlpineNginxCandidate != "1.30.9" {
		return nil, fmt.Errorf("native PageSpeed requires nginx 1.30.9")
	}
	return Plan{{Name: "Stage native Alpine PageSpeed", Actions: []Action{
		Run("apk", "info", "-e", "nginx="+alpineNginxAPKVersion),
		alpineNginxVersionCheck(),
		Run("apk", "add", "--no-cache", "libstdc++", "libgcc", "brotli-libs", "zstd-libs", "libidn2", "nghttp2-libs", "zlib"),
		Run("apk", "info", "-e", "nginx="+alpineNginxAPKVersion),
		alpineNginxVersionCheck(),
		Run("sh", "-ec", fetchScript(alpinePageSpeedBase+file, sum, AlpinePageSpeedModule)),
		Run("install", "-d", "-o", "nginx", "-g", "nginx", "-m", "0755", "/var/cache/ngx_pagespeed"),
	}}}, nil
}
