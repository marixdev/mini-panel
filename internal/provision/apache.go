package provision

import (
	"fmt"
	"mpn/internal/apache"
	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/site"
	"strings"
)

// PHPPool renders the pool with backend-specific socket permissions.
func PHPPool(s site.Site, o Options) string {
	socket := PHPSocket(s.Name)
	if s.Apache() {
		socket = site.ApachePHPSocket(s.Name)
	}
	text := o.Profile.PHPPoolWith(s.Name, s.User, socket, s.PHPPoolLines(o.Profile.PHPMemoryLimitMB), s.RequestSeconds())
	if s.Apache() {
		text = strings.Replace(text, "listen.owner = "+distro.WebUser(), "listen.owner = "+s.User, 1)
		text = strings.Replace(text, "listen.group = "+distro.WebUser(), "listen.group = "+s.User+"\nlisten.mode = 0600", 1)
	}
	return text
}

func apacheStep(s site.Site) (installer.Step, error) {
	if distro.IsEL() {
		return installer.Step{}, fmt.Errorf("isolated Apache is experimental and currently supports Debian/Ubuntu only")
	}
	conf, err := apache.Config(s)
	if err != nil {
		return installer.Step{}, err
	}
	return installer.Step{Name: "isolated Apache", Actions: []installer.Action{
		// apache2-bin/data do not install or start the distro's apache2.service.
		installer.AptInstall("apache2-bin", "apache2-data", "media-types"),
		installer.Run("test", "-x", "/usr/lib/systemd/systemd-socket-proxyd"),
		installer.Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", "/etc/mpn-apache"),
		installer.WriteFile(apache.ConfigPath(s), conf, 0o644),
		installer.WriteFile("/etc/systemd/system/"+apache.Unit(s), apache.Service(s), 0o644),
		installer.WriteFile("/etc/systemd/system/"+apache.Front(s)+".socket", apache.Socket(s), 0o644),
		installer.WriteFile("/etc/systemd/system/"+apache.Front(s)+".service", apache.ProxyService(s), 0o644),

		installer.Run("systemctl", "daemon-reload"),
		installer.Run("systemctl", "restart", apache.Unit(s)),
		installer.Run("systemctl", "restart", apache.Front(s)+".socket"),
		installer.Run("systemctl", "is-active", "--quiet", apache.Unit(s)),
		installer.Run("systemctl", "enable", apache.Unit(s), apache.Front(s)+".socket"),
	}}, nil
}

func apacheStop(s site.Site) installer.Step {
	return installer.Step{Name: "stop isolated Apache", Actions: []installer.Action{
		installer.Run("systemctl", "daemon-reload"),
		installer.Run("sh", "-ec", `
for unit in "$1" "$2"; do
	load_state=$(systemctl show --property=LoadState --value "$unit")
	if [ "$load_state" != not-found ]; then
		systemctl disable --now "$unit"
	fi
done
load_state=$(systemctl show --property=LoadState --value "$3")
if [ "$load_state" != not-found ]; then
	systemctl stop "$3"
fi
`, "mpn-stop-apache", apache.Front(s)+".socket", apache.Unit(s), apache.Front(s)+".service"),
	}}
}

func apacheRemove(s site.Site) installer.Step {
	step := apacheStop(s)
	step.Name = "remove isolated Apache"
	step.Actions = append(step.Actions,
		installer.Run("rm", "-f", apache.ConfigPath(s), "/etc/systemd/system/"+apache.Unit(s), "/etc/systemd/system/"+apache.Front(s)+".socket", "/etc/systemd/system/"+apache.Front(s)+".service"),
		installer.Run("systemctl", "daemon-reload"))
	return step
}
