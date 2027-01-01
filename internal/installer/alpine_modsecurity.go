package installer

import "fmt"

const AlpineWAFBase = "https://github.com/marixdev/mpn-packages/releases/download/alpine-modsecurity-1.30.9-r1/"
const AlpineWAFCRSSHA256 = "a3ecf5d5b0f8001e2eaf2006448fc8e22d6b645d7fc1c71268be5b99a7395a2d"

// AlpineWAFDownloadPlan downloads only native, checksum-pinned artifacts into
// a private directory owned by root. No input is accepted from the web user.
func AlpineWAFDownloadPlan(arch, dir string) (Plan, string, error) {
	var file, digest string
	switch arch {
	case "amd64":
		file, digest = "ngx_http_modsecurity_module-alpine3.25-nginx1.30.9.so", "324d4970234d7b6c1a75833f28bbcfc31852caf85adbef1ca53a2b07cd7e36ee"
	case "arm64":
		file, digest = "ngx_http_modsecurity_module-alpine3.25-nginx1.30.9-arm64.so", "4848a17bffcb3001c9f68103fd114734b1442d7029fdc920e3a7c65efc8e6b11"
	default:
		return nil, "", fmt.Errorf("native ModSecurity unavailable on %s", arch)
	}
	if AlpineNginxCandidate != "1.30.9" {
		return nil, "", fmt.Errorf("native ModSecurity requires nginx 1.30.9")
	}
	return Plan{{Name: "Download verified Alpine ModSecurity and OWASP CRS", Actions: []Action{
		Run("apk", "info", "-e", "nginx="+alpineNginxAPKVersion),
		alpineNginxVersionCheck(),
		Run("sh", "-ec", fetchScript(AlpineWAFBase+file, digest, dir+"/module.so")),
		Run("sh", "-ec", fetchScript(AlpineWAFBase+"coreruleset-"+CRSVersion+".tar.gz", AlpineWAFCRSSHA256, dir+"/crs.tgz")),
	}}}, digest, nil
}
