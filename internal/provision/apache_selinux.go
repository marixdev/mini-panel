package provision

import (
	"mpn/internal/apache"
	"mpn/internal/installer"
	"mpn/internal/site"
)

// The proxy needs its own domain so confined nginx can connect to it without
// gaining access to other systemd services. Its unit limits it to the site's
// private network and a read-only filesystem.
const apacheProxyPolicy = `; mpn_apache_proxy 1
(type mpn_apache_proxy_t)
(roletype system_r mpn_apache_proxy_t)
(typeattributeset domain (mpn_apache_proxy_t))
(typeattributeset unconfined_domain_type (mpn_apache_proxy_t))
(typeattributeset corenet_unconfined_type (mpn_apache_proxy_t))
(typeattributeset files_unconfined_type (mpn_apache_proxy_t))
(typeattributeset filesystem_unconfined_type (mpn_apache_proxy_t))
(typeattributeset devices_unconfined_type (mpn_apache_proxy_t))
(typeattributeset kern_unconfined (mpn_apache_proxy_t))
(typeattributeset named_filetrans_domain (mpn_apache_proxy_t))
(allow init_t mpn_apache_proxy_t (process (transition siginh rlimitinh noatsecure)))
(allow init_t mpn_apache_proxy_t (process2 (nnp_transition nosuid_transition)))
(allow init_t mpn_apache_proxy_t (unix_stream_socket (create bind listen setopt getopt getattr setattr accept read write ioctl shutdown)))
(allow mpn_apache_proxy_t init_t (unix_stream_socket (accept read write getattr getopt setopt ioctl shutdown)))
(allow mpn_apache_proxy_t init_t (fd (use)))
(allow mpn_apache_proxy_t systemd_socket_proxyd_exec_t (file (entrypoint)))
(allow httpd_t mpn_apache_proxy_t (unix_stream_socket (connectto)))
`

func apacheSELinuxActions(s site.Site) []installer.Action {
	return []installer.Action{
		installer.Run("install", "-d", "-m", "0755", "/etc/mpn/selinux"),
		installer.WriteFile("/etc/mpn/selinux/mpn_apache_proxy.cil", apacheProxyPolicy, 0o644),
		installer.Run("sh", "-ec", `
command -v getenforce >/dev/null || exit 0
[ "$(getenforce)" != Disabled ] || exit 0
command -v semanage >/dev/null || dnf -y install policycoreutils-python-utils
policy=/etc/mpn/selinux/mpn_apache_proxy.cil
if ! semodule -l | grep -qx mpn_apache_proxy || ! cmp -s "$policy" "$policy.loaded"; then
    semodule -i "$policy"
    cp "$policy" "$policy.loaded"
fi
label() { semanage fcontext -a -t "$1" "$2" 2>/dev/null || semanage fcontext -m -t "$1" "$2"; }
label httpd_config_t '/etc/mpn-apache(/.*)?'
label httpd_var_run_t '/run/mpn-apache-[a-z0-9-]+(/.*)?' 2>/dev/null ||
    label httpd_var_run_t '/var/run/mpn-apache-[a-z0-9-]+(/.*)?'
install -d -o root -g root -m 0755 /run/mpn-apache-front
restorecon -R /etc/mpn-apache /run/mpn-apache-front
install -d -m 0755 "/etc/systemd/system/$1.service.d"
printf '[Service]\nSELinuxContext=system_u:system_r:mpn_apache_proxy_t:s0\n' >"/etc/systemd/system/$1.service.d/10-selinux.conf"
`, "mpn-label-apache", apache.Front(s)),
	}
}
