package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"mpn/internal/distro"
	"mpn/internal/firewall"
	"mpn/internal/localdns"
	"mpn/internal/resourceprofile"
	"mpn/internal/store"
)

const dnsUnit = "mpn-local-dns.service"
const dnsUnitPath = "/etc/systemd/system/" + dnsUnit

type primaryDNSPlatform struct {
	account, dir, cache, pidFile string
	install                      []string
	restoreLabels                bool
	openRC                       bool
}

func primaryDNSFor(el bool) primaryDNSPlatform {
	if el {
		return primaryDNSPlatform{
			account: "named", dir: "/etc/named/mpn", cache: "/var/named/slaves/mpn",
			pidFile: "/run/named/named.pid", restoreLabels: true,
			install: []string{"dnf", "install", "-y", "bind", "bind-utils", "policycoreutils"},
		}
	}
	return primaryDNSPlatform{
		account: "bind", dir: "/etc/bind/mpn", cache: "/var/cache/bind",
		install: []string{"apt-get", "install", "-y", "--no-install-recommends", "bind9", "bind9-utils"},
	}
}

func primaryDNSHost() primaryDNSPlatform {
	if distro.HostFamily() == distro.Alpine {
		return primaryDNSPlatform{account: "named", dir: "/etc/bind/mpn", cache: "/var/cache/bind/mpn", install: []string{"apk", "add", "--no-cache", "bind", "bind-tools", "bind-openrc"}, openRC: true}
	}
	return primaryDNSFor(distro.IsEL())
}

func (p primaryDNSPlatform) unit() string {
	if p.openRC {
		return `#!/sbin/openrc-run
description="Mini Panel authoritative DNS"
command="/usr/sbin/named"
command_args="-f -u named -c /etc/bind/mpn/current/named.conf"
command_background=true
pidfile="/run/mpn-local-dns.pid"
depend() { need net; }
start_pre() { named-checkconf -z /etc/bind/mpn/current/named.conf; }
`
	}
	serviceType := "Type=notify"
	command := "/usr/sbin/named -f -u " + p.account
	if p.pidFile != "" {
		serviceType = "Type=forking\nPIDFile=" + p.pidFile +
			"\nExecStartPre=/usr/bin/install -d -m 0770 -o named -g named /run/named" +
			"\nExecStartPre=/usr/sbin/restorecon /run/named"
		command = "/usr/sbin/named -u " + p.account
	}
	return fmt.Sprintf(`[Unit]
Description=Mini Panel authoritative DNS
After=network.target
[Service]
%s
ExecStart=%s -c %s/current/named.conf
TimeoutStartSec=30
Restart=on-failure
[Install]
WantedBy=multi-user.target
`, serviceType, command, p.dir)
}

func (p primaryDNSPlatform) restore(paths ...string) error {
	if !p.restoreLabels {
		return nil
	}
	return dnsCommand("restorecon", append([]string{"-R"}, paths...)...)
}

func dnsCommand(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Ensure that the distribution's default DNS service and the standalone
// secondary agent cannot compete with this authoritative service.
var distroDNSUnits = []string{"named.service", "bind9.service", "named-chroot.service"}

func (p primaryDNSPlatform) prepare() (retErr error) {
	if p.openRC {
		return p.prepareOpenRC()
	}
	for _, unit := range append(append([]string{}, distroDNSUnits...), "mpn-dns-agent.service") {
		if exec.Command("systemctl", "is-active", "--quiet", unit).Run() == nil ||
			exec.Command("systemctl", "is-enabled", "--quiet", unit).Run() == nil {
			return fmt.Errorf("%s is active or enabled; migrate the existing DNS service and free port 53 before starting Local DNS", unit)
		}
	}
	_, namedErr := os.Stat("/usr/sbin/named")
	if namedErr != nil && !errors.Is(namedErr, os.ErrNotExist) {
		return namedErr
	}
	_, checkErr := exec.LookPath("named-checkconf")
	_, labelsErr := exec.LookPath("restorecon")
	if namedErr != nil || checkErr != nil || (p.restoreLabels && labelsErr != nil) {
		if _, err := exec.LookPath(p.install[0]); err != nil {
			return fmt.Errorf("BIND9 installation requires %s: %w", p.install[0], err)
		}
		// Mask the default units only while installing; do not remove masks
		// that were already present before this invocation.
		defer func() { retErr = errors.Join(retErr, dnsCommand("systemctl", "daemon-reload")) }()
		for _, unit := range distroDNSUnits {
			mask := filepath.Join("/run/systemd/system", unit)
			if err := os.Symlink("/dev/null", mask); err != nil {
				if target, readErr := os.Readlink(mask); readErr == nil && target == "/dev/null" {
					continue
				}
				return fmt.Errorf("prevent %s from starting: %w", unit, err)
			}
			defer func() { retErr = errors.Join(retErr, os.Remove(mask)) }()
		}
		if err := dnsCommand("systemctl", "daemon-reload"); err != nil {
			return err
		}
		install := exec.Command(p.install[0], p.install[1:]...)
		if p.install[0] == "apt-get" {
			install.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		}
		output, err := install.CombinedOutput()
		var disableErr error
		if _, statErr := os.Stat("/usr/sbin/named"); statErr == nil {
			disableErr = dnsCommand("systemctl", "disable", "named.service")
		}
		if err != nil {
			return errors.Join(fmt.Errorf("install BIND9: %w: %s", err, strings.TrimSpace(string(output))), disableErr)
		}
		if disableErr != nil {
			return disableErr
		}
	}
	if _, err := os.Stat("/usr/sbin/named"); err != nil {
		return fmt.Errorf("BIND9 binary missing: %w", err)
	}
	if _, err := exec.LookPath("named-checkconf"); err != nil {
		return fmt.Errorf("BIND9 configuration checker missing: %w", err)
	}
	if err := os.Chmod(p.dir, 0755); err != nil {
		return err
	}
	if p.restoreLabels {
		if err := dnsCommand("install", "-d", "-m", "0750", "-o", p.account, "-g", p.account, p.cache); err != nil {
			return err
		}
		if err := p.restore(p.dir, p.cache); err != nil {
			return err
		}
	}
	return nil
}

func runLocalDNS(args []string) {
	p := primaryDNSHost()
	if len(args) == 0 || (args[0] == "agent-enroll" && len(args) != 3) ||
		(args[0] == "agent-revoke" && len(args) != 2) ||
		(args[0] == "status" && len(args) > 2) ||
		(args[0] != "agent-enroll" && args[0] != "agent-revoke" && args[0] != "status" && len(args) != 1) {
		fail(fmt.Errorf("usage: mpn localdns status|enable|disable|change|agent-enroll SECONDARY_IP PRIMARY_IP|agent-revoke SECONDARY_IP"))
	}
	if args[0] == "status" {
		state, err := p.load()
		fail(err)
		for i := range state.Zones {
			if len(args) == 1 || state.Zones[i].Name != args[1] {
				state.Zones[i].Records = nil
			}
		}
		state.Running = p.running()
		for address := range state.Catalogs {
			state.Agents = append(state.Agents, address)
		}
		sort.Strings(state.Agents)
		state.Catalogs = nil
		printJSON(state)
		return
	}
	if p.openRC {
		requireLinuxRoot()
		if resourceprofile.Detect().Limited() && args[0] != "disable" {
			fail(fmt.Errorf("Local DNS requires the full memory profile"))
		}
	}
	fail(os.MkdirAll(p.dir, 0755))
	lock, err := os.OpenFile(filepath.Join(p.dir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	fail(err)
	defer lock.Close()
	fail(syscall.Flock(int(lock.Fd()), syscall.LOCK_EX))
	state, err := p.load()
	fail(err)
	switch args[0] {
	case "enable":
		fail(p.prepare())
		if p.openRC {
			fail(writeDNSFile("/etc/init.d/mpn-local-dns", []byte(p.unit()), 0755))
			fail(dnsCommand("rc-update", "-u"))
		} else {
			fail(os.WriteFile(dnsUnitPath, []byte(p.unit()), 0644))
			fail(dnsCommand("systemctl", "daemon-reload"))
		}
		state.Enabled = true
	case "disable":
		if !state.Enabled {
			return
		}
		state.Enabled = false
	case "agent-enroll":
		if !state.Enabled {
			fail(fmt.Errorf("enable Local DNS first"))
		}
		catalog, created, err := state.EnrollAgent(args[1])
		fail(err)
		enrollment := localdns.Enrollment{Catalog: catalog.Name, Secret: catalog.Secret, Primary: args[2]}
		fail(enrollment.Validate())
		if created {
			fail(p.apply(state))
		}
		printJSON(enrollment)
		return
	case "agent-revoke":
		if !state.RevokeAgent(args[1]) {
			fail(fmt.Errorf("DNS agent not found for %s", args[1]))
		}
	case "change":
		if !state.Enabled {
			fail(fmt.Errorf("enable Local DNS first"))
		}
		var change localdns.Change
		dec := json.NewDecoder(io.LimitReader(os.Stdin, 16<<10))
		dec.DisallowUnknownFields()
		fail(dec.Decode(&change))
		fail(state.Change(change))
	default:
		fail(fmt.Errorf("unknown Local DNS action"))
	}
	fail(p.apply(state))
	if p.openRC && (args[0] == "enable" || args[0] == "disable") && fileExists(defaultDB) {
		st := openStore(defaultDB)
		defer st.Close()
		fail(alpineLocalDNSFirewall(st, state.Enabled))
	}
}

// Only manage rules owned by Local DNS; never remove independent user rules.
func alpineLocalDNSFirewall(st *store.Store, enabled bool) error {
	const tag = "Mini Panel Local DNS"
	if enabled {
		for _, proto := range []string{"tcp", "udp"} {
			if _, err := st.AddFirewallRule(firewall.Rule{Action: firewall.Allow, Proto: proto, Port: "53", Comment: tag}); err != nil && !errors.Is(err, store.ErrExists) {
				return err
			}
		}
	} else {
		rules, err := st.FirewallRules()
		if err != nil {
			return err
		}
		for _, r := range rules {
			if r.Comment == tag {
				if err := st.DeleteFirewallRule(r.ID); err != nil {
					return err
				}
			}
		}
	}
	return mailFirewallReload(st)
}

func (p primaryDNSPlatform) load() (localdns.State, error) {
	var state localdns.State
	data, err := os.ReadFile(filepath.Join(p.dir, "current", "state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	err = json.Unmarshal(data, &state)
	return state, err
}

// BIND reads these public zone files after dropping root privileges. The
// parent is root-owned; set the intended mode explicitly even under umask 077.
func writeDNSFile(path string, data []byte, mode os.FileMode) error {
	if err := os.WriteFile(path, data, mode); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}

func (p primaryDNSPlatform) write(dir string, state localdns.State) (string, error) {
	var conf strings.Builder
	pid := "none"
	if p.pidFile != "" {
		pid = strconv.Quote(p.pidFile)
	}
	fmt.Fprintf(&conf, "options { directory %q; pid-file %s;%s};\ncontrols {};\n", p.cache, pid, localdns.AuthoritativeOptions)
	addresses := make([]string, 0, len(state.Catalogs))
	for ip := range state.Catalogs {
		addresses = append(addresses, ip)
	}
	sort.Strings(addresses)
	for _, ip := range addresses {
		c := state.Catalogs[ip]
		e := localdns.Enrollment{Catalog: c.Name, Secret: c.Secret, Primary: ip}
		if err := e.Validate(); err != nil {
			return "", err
		}
		file := filepath.Join(dir, c.Name+".zone")
		if err := writeDNSFile(file, []byte(state.CatalogText(ip, c)), 0644); err != nil {
			return "", err
		}
		conf.WriteString(e.Key())
		fmt.Fprintf(&conf, "zone %q { type primary; file %q; allow-query { %s; }; allow-transfer { !{ !%s; any; }; key %q; }; notify explicit; also-notify { %s key %q; }; };\n", c.Name, file, ip, ip, c.Name, ip, c.Name)
	}
	for _, z := range state.Zones {
		if err := z.Validate(); err != nil {
			return "", err
		}
		if z.Primary != "" {
			fmt.Fprintf(&conf, "zone %q { type secondary; primaries { %s; }; file %q; };\n", z.Name, z.Primary, fmt.Sprintf("mpn-secondary-%s-%d", z.Name, z.Serial))
			continue
		}
		zone, err := z.Text()
		if err != nil {
			return "", err
		}
		file := filepath.Join(dir, z.Name+".zone")
		if err := writeDNSFile(file, []byte(zone), 0644); err != nil {
			return "", err
		}
		fmt.Fprintf(&conf, "zone %q { type primary; file %q;", z.Name, file)
		if c, ok := state.CatalogFor(z); ok {
			fmt.Fprintf(&conf, " allow-transfer { !{ !%s; any; }; key %q; }; also-notify { %s key %q; };", z.Secondary, c.Name, z.Secondary, c.Name)
		} else if z.Secondary != "" {
			fmt.Fprintf(&conf, " allow-transfer { %s; }; also-notify { %s; };", z.Secondary, z.Secondary)
		}
		conf.WriteString(" };\n")
	}
	configFile := filepath.Join(dir, "named.conf")
	mode := os.FileMode(0644)
	if len(state.Catalogs) != 0 {
		mode = 0600
	}
	if err := writeDNSFile(configFile, []byte(conf.String()), mode); err != nil {
		return "", err
	}
	if len(state.Catalogs) != 0 {
		group, err := user.LookupGroup(p.account)
		if err != nil {
			return "", err
		}
		gid, err := strconv.Atoi(group.Gid)
		if err != nil {
			return "", err
		}
		if err := os.Chown(configFile, -1, gid); err != nil {
			return "", err
		}
		if err := os.Chmod(configFile, 0640); err != nil {
			return "", err
		}
	}
	return configFile, nil
}

func (p primaryDNSPlatform) apply(state localdns.State) error {
	for ip, c := range state.Catalogs {
		c.Serial = max(uint32(time.Now().Unix()), c.Serial+1)
		state.Catalogs[ip] = c
	}
	dir, err := os.MkdirTemp(p.dir, "generation-")
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			os.RemoveAll(dir)
		}
	}()
	if err := os.Chmod(dir, 0755); err != nil {
		return err
	}
	configFile, err := p.write(dir, state)
	if err != nil {
		return err
	}
	if err := p.restore(dir); err != nil {
		return err
	}
	if state.Enabled {
		if err := dnsCommand("named-checkconf", "-z", configFile); err != nil {
			return err
		}
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "state.json"), data, 0600); err != nil {
		return err
	}
	current := filepath.Join(p.dir, "current")
	previous, err := os.Readlink(current)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	setCurrent := func(path string) error {
		if path == "" {
			return os.Remove(current)
		}
		temp := filepath.Join(dir, "next")
		if err := os.Symlink(path, temp); err != nil {
			return err
		}
		return os.Rename(temp, current)
	}
	if err := setCurrent(dir); err != nil {
		return err
	}
	var serviceErr error
	wasEnabled := p.enabled()
	wasRunning := p.running()
	if p.openRC {
		serviceErr = p.setOpenRC(state.Enabled, state.Enabled)
	} else if state.Enabled {
		serviceErr = dnsCommand("systemctl", "restart", dnsUnit)
		if serviceErr == nil {
			serviceErr = dnsCommand("systemctl", "enable", dnsUnit)
		}
	} else {
		serviceErr = dnsCommand("systemctl", "disable", "--now", dnsUnit)
	}
	if serviceErr != nil {
		if err := setCurrent(previous); err != nil {
			keep = true
			return errors.Join(serviceErr, err)
		}
		if p.openRC {
			return errors.Join(serviceErr, p.setOpenRC(wasEnabled, wasRunning))
		}
		enable, run := "disable", "stop"
		if wasEnabled {
			enable = "enable"
		}
		if wasRunning {
			run = "restart"
		}
		return errors.Join(serviceErr, dnsCommand("systemctl", enable, dnsUnit), dnsCommand("systemctl", run, dnsUnit))
	}
	keep = true
	if filepath.Dir(previous) == p.dir && strings.HasPrefix(filepath.Base(previous), "generation-") {
		os.RemoveAll(previous)
	}
	return nil
}

func openRCEnabled(name string) bool {
	out, err := exec.Command("rc-update", "show", "-v").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.SplitN(line, "|", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == name && strings.TrimSpace(parts[1]) != "" {
			return true
		}
	}
	return false
}

func (p primaryDNSPlatform) running() bool {
	if p.openRC {
		return exec.Command("rc-service", "mpn-local-dns", "status").Run() == nil
	}
	return exec.Command("systemctl", "is-active", "--quiet", dnsUnit).Run() == nil
}
func (p primaryDNSPlatform) enabled() bool {
	if p.openRC {
		return openRCEnabled("mpn-local-dns")
	}
	return exec.Command("systemctl", "is-enabled", "--quiet", dnsUnit).Run() == nil
}
func (p primaryDNSPlatform) prepareOpenRC() error {
	for _, name := range []string{"named", "bind", "bind9", "mpn-dns-agent"} {
		if exec.Command("rc-service", name, "status").Run() == nil || openRCEnabled(name) {
			return fmt.Errorf("%s active or enabled; free port 53 before installing Local DNS", name)
		}
	}
	if err := dnsCommand(p.install[0], p.install[1:]...); err != nil {
		return err
	}
	if _, err := exec.LookPath("named-checkconf"); err != nil {
		return err
	}
	if _, err := os.Stat("/usr/sbin/named"); err != nil {
		return err
	}
	if err := os.Chmod(p.dir, 0755); err != nil {
		return err
	}
	return dnsCommand("install", "-d", "-m", "0750", "-o", p.account, "-g", p.account, p.cache)
}
func (p primaryDNSPlatform) setOpenRC(enabled, running bool) error {
	if running {
		action := "start"
		if p.running() {
			action = "restart"
		}
		if err := dnsCommand("rc-service", "mpn-local-dns", action); err != nil {
			return err
		}
		time.Sleep(time.Second)
		if !p.running() {
			return fmt.Errorf("authoritative named did not stay running")
		}
	} else if p.running() {
		if err := dnsCommand("rc-service", "mpn-local-dns", "stop"); err != nil {
			return err
		}
	}
	if enabled && !p.enabled() {
		return dnsCommand("rc-update", "add", "mpn-local-dns", "default")
	}
	if !enabled && p.enabled() {
		return dnsCommand("rc-update", "del", "mpn-local-dns", "default")
	}
	return nil
}
