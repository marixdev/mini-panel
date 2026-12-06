package main

import "mpn/internal/installer"

// Give Nginx access to the deployment listener without allowing connections to
// the default systemd service domain or changing global network permissions.
const deploySELinuxPolicy = `; mpn_deploy 1
(type mpn_deploy_t)
(roletype system_r mpn_deploy_t)
(typeattributeset domain (mpn_deploy_t))
(typeattributeset unconfined_domain_type (mpn_deploy_t))
(typeattributeset corenet_unconfined_type (mpn_deploy_t))
(typeattributeset files_unconfined_type (mpn_deploy_t))
(typeattributeset filesystem_unconfined_type (mpn_deploy_t))
(typeattributeset devices_unconfined_type (mpn_deploy_t))
(typeattributeset kern_unconfined (mpn_deploy_t))
(typeattributeset named_filetrans_domain (mpn_deploy_t))
(allow init_t mpn_deploy_t (process (transition siginh rlimitinh noatsecure)))
(allow init_t mpn_deploy_t (process2 (nnp_transition nosuid_transition)))
(allow mpn_deploy_t init_t (fd (use)))
(allow mpn_deploy_t bin_t (file (entrypoint)))
(allow httpd_t mpn_deploy_t (unix_stream_socket (connectto)))
`

func deploySELinuxActions(unit string) []installer.Action {
	return []installer.Action{
		installer.Run("install", "-d", "-m", "0755", "/etc/mpn/selinux"),
		installer.WriteFile("/etc/mpn/selinux/mpn_deploy.cil", deploySELinuxPolicy, 0o644),
		installer.Run("sh", "-ec", `
command -v getenforce >/dev/null || exit 0
[ "$(getenforce)" != Disabled ] || exit 0
command -v semanage >/dev/null || dnf -y install policycoreutils-python-utils
policy=/etc/mpn/selinux/mpn_deploy.cil
if ! semodule -l | grep -qx mpn_deploy || ! cmp -s "$policy" "$policy.loaded"; then
    semodule -i "$policy"
    cp "$policy" "$policy.loaded"
fi
label() { semanage fcontext -a -t "$1" "$2" 2>/dev/null || semanage fcontext -m -t "$1" "$2"; }
label httpd_sys_content_t '/var/lib/mpn-deploy(/.*)?'
label httpd_var_run_t '/run/mpn-deploy-[a-z0-9-]+(/.*)?' 2>/dev/null ||
    label httpd_var_run_t '/var/run/mpn-deploy-[a-z0-9-]+(/.*)?'
restorecon /var/lib/mpn-deploy
restorecon -R "/var/lib/mpn-deploy/${1#mpn-deploy-}"
install -d -m 0755 "/etc/systemd/system/$1.service.d"
printf '[Service]\nSELinuxContext=system_u:system_r:mpn_deploy_t:s0\nExecStartPre=+/usr/sbin/restorecon -R /run/%s\n' "$1" >"/etc/systemd/system/$1.service.d/10-selinux.conf"
`, "mpn-label-deploy", unit),
	}
}
