package provision

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"mpn/internal/installer"
	"mpn/internal/site"
	"mpn/internal/unit"
)

// CheckKindEntry checks the target entry using the account that will run it.
func CheckKindEntry(s site.Site) error {
	if !appKind(s.Kind) || (s.Kind == site.Python && strings.HasPrefix(s.Entry, "-m ")) {
		return nil
	}
	flag := "-r"
	if s.Kind == site.Go {
		flag = "-x"
	}
	entry := filepath.Join(s.Root, s.Entry)
	for _, check := range []string{"-f", flag} {
		if err := exec.Command("runuser", "-u", s.User, "--", "test", check, entry).Run(); err != nil {
			return fmt.Errorf("website account cannot use entry %q: %w", entry, err)
		}
	}
	return nil
}

func appKind(k site.Kind) bool { return k == site.Node || k == site.Python || k == site.Go }

func changeKindPlan(old, cur site.Site, plan installer.Plan, recovery bool) installer.Plan {
	var steps installer.Plan
	for _, step := range plan {
		if step.Name == "welcome page" {
			continue
		}
		if step.Name == "nginx vhost" && appKind(cur.Kind) && !recovery {
			args := []string{"curl", "--noproxy", "*", "--silent", "--show-error", "--output", "/dev/null", "--max-time", "2", "--write-out", "%{http_code}"}
			if cur.UsesSocket() {
				args = append(args, "--unix-socket", site.AppSocket(cur.Name), "http://localhost/")
			} else {
				args = append(args, fmt.Sprintf("http://127.0.0.1:%d/", cur.NodePort))
			}
			check := []string{"sh", "-ec", `app=$1; shift
for attempt in $(seq 1 15); do
  if systemctl is-active --quiet "$app" && code=$("$@"); then
    case "$code" in [234][0-9][0-9]) exit 0;; esac
  fi
  sleep 1
done
echo "The application did not answer HTTP requests" >&2
exit 1`, "mpn-check-app", unit.Name(cur)}
			steps = append(steps, installer.Step{Name: "Check target application", Actions: []installer.Action{installer.Run(append(check, args...)...)}})
		}
		steps = append(steps, step)
	}
	if old.Kind == site.PHP && cur.Kind != site.PHP {
		steps = append(steps, installer.Step{Name: "Retire PHP pool", Actions: dropPHPPoolActions(old, old.PHPVersion)})
	}
	if appKind(old.Kind) && !appKind(cur.Kind) {
		steps = append(steps, installer.Step{Name: "Retire application service", Actions: []installer.Action{
			installer.Run("sh", "-ec", `unit=$1
if systemctl is-active --quiet "$unit"; then systemctl stop "$unit"; fi
file="/etc/systemd/system/$unit"
if [ -f "$file" ]; then
  systemctl disable "$unit"
  rm -f -- "$file"
fi
systemctl daemon-reload`, "mpn-retire-app", unit.Name(old)),
		}})
	}
	return steps
}
