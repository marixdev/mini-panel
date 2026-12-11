package installer

import "fmt"

// The fleet (docs/rfc/001-multi-vps-hybrid.md). A machine that joins a hub gets the account of mpn agent and a group, mpn-ctl, that
// owns the socket of the root helper, with the web panel's account and the agent's in it. The hub runs as an account of its own.
const (
	FleetAgentUser = "mpn-agent"
	FleetAgentMark = "mpn fleet agent"
	FleetHubUser   = "mpn-hub"
	FleetHubMark   = "mpn fleet hub"
	CtlGroup       = "mpn-ctl"

	FleetAgentDir    = "/var/lib/mpn-agent"
	FleetHubDir      = "/var/lib/mpn-hub"
	FleetAgentConfig = "/etc/mpn/fleet-agent.json"
)

// accountScript makes a system account, or accepts it again if mpn made it before.
func accountScript(user, mark, home string) string {
	return fmt.Sprintf(`if id -u %[1]s >/dev/null 2>&1; then [ "$(getent passwd %[1]s | cut -d: -f5)" = '%[2]s' ] || { echo 'account %[1]s already exists and was not created by mpn' >&2; exit 1; }; else useradd --system --user-group --no-create-home --home-dir %[3]s --shell /usr/sbin/nologin --comment '%[2]s' %[1]s; fi`, user, mark, home)
}

// ctlGroupScript makes the group of the socket and puts the web panel (when there is one) and the agent in it.
const ctlGroupScript = `getent group ` + CtlGroup + ` >/dev/null || groupadd --system ` + CtlGroup + `
for u in mpn-web ` + FleetAgentUser + `; do id -u "$u" >/dev/null 2>&1 && usermod -aG ` + CtlGroup + ` "$u"; done
true`

// rootFleetService is mpn-root.service on a machine of a fleet: the socket belongs to mpn-ctl, and the agent's requests follow the
// policy. On a machine with no web panel, the root helper still needs an account to serve; mpn-web is made without a panel then, so
// the helper starts as it always did.
const rootFleetService = `[Unit]
Description=mpn root helper for the web panel and the fleet agent
After=network.target

[Service]
ExecStart=` + mpnBinary + ` root -socket-group ` + CtlGroup + ` -agent-user ` + FleetAgentUser + `
Restart=on-failure
RestartSec=2
RuntimeDirectory=mpn
RuntimeDirectoryMode=0755
RuntimeDirectoryPreserve=restart

[Install]
WantedBy=multi-user.target
`

// agentService runs the agent with as little as it needs: the network, its own folder, its key, and the socket of the root helper.
const agentService = `[Unit]
Description=mpn fleet agent
After=network-online.target mpn-root.service
Wants=network-online.target mpn-root.service

[Service]
User=` + FleetAgentUser + `
Group=` + FleetAgentUser + `
SupplementaryGroups=` + CtlGroup + `
ExecStart=` + mpnBinary + ` fleet agent
Restart=always
RestartSec=5
NoNewPrivileges=yes
CapabilityBoundingSet=
PrivateTmp=yes
PrivateDevices=yes
ProtectSystem=strict
ReadWritePaths=` + FleetAgentDir + `
ProtectHome=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
RestrictNamespaces=yes
LockPersonality=yes
SystemCallArchitectures=native
UMask=0077
MemoryMax=48M

[Install]
WantedBy=multi-user.target
`

// rootUnitScript writes mpn-root.service: the fleet's when the machine is in a fleet, the plain one otherwise.
const rootUnitScript = `if [ -e /etc/mpn/fleet-trust.json ]; then
cat > /etc/systemd/system/mpn-root.service <<'MPN_UNIT'
` + rootFleetService + `MPN_UNIT
` + ctlGroupScript + `
else
cat > /etc/systemd/system/mpn-root.service <<'MPN_UNIT'
` + rootService + `MPN_UNIT
fi`

// FleetJoinPlan makes this machine an agent: accounts, group, folders, the files of trust and policy (written before the helper
// restarts, so it never runs with the agent and without a policy), and the two units. The key and the certificate are written by
// mpn fleet join itself, into FleetAgentDir.
func FleetJoinPlan(trust, policy, agentConfig string) Plan {
	return Plan{{"fleet agent", []Action{
		Run("sh", "-c", accountScript(FleetAgentUser, FleetAgentMark, FleetAgentDir)),
		Run("sh", "-c", accountScript("mpn-web", webMark, "/nonexistent")),
		Run("sh", "-c", ctlGroupScript),
		Run("install", "-d", "-o", FleetAgentUser, "-g", FleetAgentUser, "-m", "0700", FleetAgentDir),
		Run("install", "-d", "-m", "0755", "-o", "root", "-g", "root", "/etc/mpn"),
		WriteFile("/etc/mpn/fleet-trust.json", trust, 0o644),
		WriteFile("/etc/mpn/fleet-policy.json", policy, 0o644),
		WriteFile(FleetAgentConfig, agentConfig, 0o644),
		WriteFile("/etc/systemd/system/mpn-root.service", rootFleetService, 0o644),
		WriteFile("/etc/systemd/system/mpn-agent.service", agentService, 0o644),
		Run("systemctl", "daemon-reload"),
		Run("systemctl", "enable", "mpn-root", "mpn-agent"),
		Run("systemctl", "restart", "mpn-root"),
		// After the helper: the agent asks it what this machine allows as soon as it connects.
		Run("systemctl", "restart", "mpn-agent"),
		// The web panel reaches the socket through its group; a restart gives it the new one.
		Run("sh", "-c", "systemctl is-enabled mpn-web >/dev/null 2>&1 && systemctl restart mpn-web || true"),
	}}}
}

// FleetLeavePlan takes the machine out of its fleet. It works with no hub: the hub only learns that the machine is gone.
func FleetLeavePlan() Plan {
	return Plan{{"leave the fleet", []Action{
		Run("sh", "-c", "systemctl disable --now mpn-agent 2>/dev/null; rm -f /etc/systemd/system/mpn-agent.service; true"),
		WriteFile("/etc/systemd/system/mpn-root.service", rootService, 0o644),
		Run("rm", "-f", "/etc/mpn/fleet-trust.json", "/etc/mpn/fleet-policy.json", FleetAgentConfig),
		Run("rm", "-rf", FleetAgentDir),
		Run("systemctl", "daemon-reload"),
		Run("systemctl", "restart", "mpn-root"),
		Run("sh", "-c", fmt.Sprintf(`[ "$(getent passwd %[1]s | cut -d: -f5)" = '%[2]s' ] && userdel %[1]s; true`, FleetAgentUser, FleetAgentMark)),
		Run("sh", "-c", "systemctl is-enabled mpn-web >/dev/null 2>&1 && systemctl restart mpn-web || true"),
	}}}
}

// hubService runs the hub. It listens on its own port with TLS of its own, so the identity of a machine comes from the handshake.
func hubService(listen string) string {
	return fmt.Sprintf(`[Unit]
Description=mpn fleet hub
After=network-online.target
Wants=network-online.target

[Service]
User=`+FleetHubUser+`
Group=`+FleetHubUser+`
ExecStart=%s fleet hub serve -listen %s -web :2621
Restart=on-failure
RestartSec=2
AmbientCapabilities=
NoNewPrivileges=yes
CapabilityBoundingSet=
PrivateTmp=yes
PrivateDevices=yes
ProtectSystem=strict
ReadWritePaths=`+FleetHubDir+`
ProtectHome=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
RestrictNamespaces=yes
LockPersonality=yes
SystemCallArchitectures=native
UMask=0077
MemoryMax=512M

[Install]
WantedBy=multi-user.target
`, mpnBinary, listen)
}

// FleetHubPlan installs the hub: its account, its folder and its unit. The hub makes its authority and keys at its first start.
func FleetHubPlan(listen string) Plan {
	return Plan{{"fleet hub", []Action{
		Run("sh", "-c", accountScript(FleetHubUser, FleetHubMark, FleetHubDir)),
		Run("install", "-d", "-o", FleetHubUser, "-g", FleetHubUser, "-m", "0700", FleetHubDir),
		WriteFile("/etc/systemd/system/mpn-hub.service", hubService(listen), 0o644),
		Run("systemctl", "daemon-reload"),
		Run("systemctl", "enable", "--now", "mpn-hub"),
	}}}
}
