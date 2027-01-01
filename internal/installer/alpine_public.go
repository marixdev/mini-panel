package installer

// AlpinePublicDefault is the managed default server for public website listeners.
const AlpinePublicDefault = "/etc/nginx/http.d/00-mpn-public-default.conf"
const AlpinePublicDefaultText = `# Managed by Mini Panel; public website listeners only.
server {
    listen 80 default_server;
    listen [::]:80 default_server;
    server_name _;
    return 444;
}
server {
    listen 443 ssl default_server;
    listen [::]:443 ssl default_server;
    server_name _;
    ssl_reject_handshake on;
    return 444;
}
`

const AlpineSSLRenew = "#!/bin/sh\nexec nice -n 10 /usr/local/bin/mpn site ssl-renew -apply\n"

// AlpineRenewalStep installs daily certificate renewal on all RAM profiles.
func AlpineRenewalStep() Step {
	return Step{Name: "Daily certificate renewal", Actions: []Action{
		Run("apk", "add", "--no-cache", "busybox-openrc"),
		Run("sh", "-ec", "grep -Eq '^[^#].*run-parts[[:space:]]+/etc/periodic/daily([[:space:]]|$)' /etc/crontabs/root"),
		WriteFile("/etc/periodic/daily/mpn-ssl-renew", AlpineSSLRenew, 0755),
		Run("rc-update", "add", "crond", "default"),
		Run("rc-service", "crond", "start"),
	}}
}
