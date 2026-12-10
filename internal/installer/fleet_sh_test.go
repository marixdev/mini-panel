package installer

import (
	"os/exec"
	"strings"
	"testing"
)

// The scripts of the fleet run with sh on the server; a syntax error would show only there. sh -n reads them without running them.
func TestFleetScriptsAreValidShell(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh here")
	}
	scripts := map[string]string{"root unit": rootUnitScript, "ctl group": ctlGroupScript,
		"agent account": accountScript(FleetAgentUser, FleetAgentMark, FleetAgentDir), "accounts": mpnAccountsScript()}
	for _, st := range append(FleetJoinPlan("{}", "{}", "{}"), FleetLeavePlan()...) {
		for i, a := range st.Actions {
			if len(a.Args) == 3 && a.Args[0] == "sh" && a.Args[1] == "-c" {
				scripts[st.Name+"#"+string(rune('0'+i))] = a.Args[2]
			}
		}
	}
	for name, s := range scripts {
		cmd := exec.Command(sh, "-n")
		cmd.Stdin = strings.NewReader(s)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
}
