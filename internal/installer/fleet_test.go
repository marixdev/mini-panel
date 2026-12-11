package installer

import (
	"strings"
	"testing"
)

func TestJoiningWritesTrustAndPolicyBeforeTheHelperRestarts(t *testing.T) {
	p := FleetJoinPlan("{trust}", "{policy}", "{agent}")
	pos := map[string]int{}
	for i, a := range p[0].Actions {
		key := a.Path
		if a.Args != nil {
			key = strings.Join(a.Args, " ")
		}
		if _, seen := pos[key]; !seen {
			pos[key] = i
		}
	}
	restart := pos["systemctl restart mpn-root"]
	if agent, ok := pos["systemctl restart mpn-agent"]; !ok || agent < restart {
		t.Error("the agent must be started, after the root helper")
	}
	for _, f := range []string{"/etc/mpn/fleet-trust.json", "/etc/mpn/fleet-policy.json", "/etc/systemd/system/mpn-root.service"} {
		if i, ok := pos[f]; !ok || i > restart {
			t.Errorf("%s must be written before mpn-root restarts", f)
		}
	}
	if !strings.Contains(rootFleetService, "-agent-user "+FleetAgentUser) || !strings.Contains(rootFleetService, "-socket-group "+CtlGroup) {
		t.Error("the root helper of a fleet machine serves the agent through mpn-ctl")
	}
	for _, want := range []string{"User=" + FleetAgentUser, "SupplementaryGroups=" + CtlGroup, "NoNewPrivileges=yes", "ProtectSystem=strict", "ReadWritePaths=" + FleetAgentDir} {
		if !strings.Contains(agentService, want) {
			t.Errorf("agent unit lacks %s", want)
		}
	}
	if strings.Contains(agentService, "User=root") {
		t.Error("the agent never runs as root")
	}
}

func TestInstallingThePanelAgainKeepsTheAgentConnected(t *testing.T) {
	for _, want := range []string{"if [ -e /etc/mpn/fleet-trust.json ]", "-agent-user " + FleetAgentUser, "ExecStart=" + mpnBinary + " root\n"} {
		if !strings.Contains(rootUnitScript, want) {
			t.Errorf("the unit script lacks %q", want)
		}
	}
}

func TestLeavingPutsTheHelperBackAsItWas(t *testing.T) {
	var wroteRoot bool
	for _, a := range FleetLeavePlan()[0].Actions {
		if a.Path == "/etc/systemd/system/mpn-root.service" {
			wroteRoot = a.Content == rootService
		}
	}
	if !wroteRoot {
		t.Error("leaving must write back the plain mpn-root.service")
	}
}

func TestUninstallRemovesTheFleetAccounts(t *testing.T) {
	s := mpnAccountsScript()
	for _, want := range []string{FleetAgentUser, FleetHubUser, CtlGroup, FleetAgentMark, FleetHubMark} {
		if !strings.Contains(s, want) {
			t.Errorf("uninstall does not know %s", want)
		}
	}
}

func TestTheHubRunsAsItsOwnAccount(t *testing.T) {
	u := hubService(":2620")
	for _, want := range []string{"User=" + FleetHubUser, "fleet hub serve -listen :2620 -web :2621", "ReadWritePaths=" + FleetHubDir, "NoNewPrivileges=yes"} {
		if !strings.Contains(u, want) {
			t.Errorf("hub unit lacks %s", want)
		}
	}
}
