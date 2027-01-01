// mpn-dns-agent provisions a dedicated secondary BIND instance. DNS catalog
// transfers are handled by named itself, so the agent needs no web server,
// Fleet connection, or persistent process of its own.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"mpn/internal/distro"
	"mpn/internal/localdns"
)

var version = "dev"

const service = "mpn-dns-agent.service"
const unitPath = "/etc/systemd/system/" + service

type platform struct {
	account, dir, cache, pidFile string
	install                      []string
	restoreLabels                bool
	openRC                       bool
}

func dnsPlatform(el bool) platform {
	if el {
		return platform{
			account: "named", dir: "/etc/named/mpn-dns-agent", cache: "/var/named/slaves",
			pidFile: "/run/named/named.pid", install: []string{"dnf", "install", "-y", "bind", "bind-utils"},
			restoreLabels: true,
		}
	}
	return platform{
		account: "bind", dir: "/etc/bind/mpn-dns-agent", cache: "/var/cache/bind",
		install: []string{"apt-get", "install", "-y", "--no-install-recommends", "bind9"},
	}
}

func dnsHost() platform {
	if distro.HostFamily() == distro.Alpine {
		return platform{account: "named", dir: "/etc/bind/mpn-dns-agent", cache: "/var/cache", install: []string{"apk", "add", "--no-cache", "bind", "bind-tools", "bind-openrc"}, openRC: true}
	}
	return dnsPlatform(distro.IsEL())
}

func (p platform) unit() string {
	if p.openRC {
		return `#!/sbin/openrc-run
description="Mini Panel DNS secondary agent"
command="/usr/sbin/named"
command_args="-g -n 1 -U 1 -u named -c /etc/bind/mpn-dns-agent/named.conf"
output_log="/var/log/mpn-dns-agent.log"
error_log="/var/log/mpn-dns-agent.log"
command_background=true
pidfile="/run/mpn-dns-agent.pid"
depend() { need net; }
start_pre() { named-checkconf /etc/bind/mpn-dns-agent/named.conf; }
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
Description=Mini Panel DNS secondary agent
After=network.target
[Service]
%s
ExecStart=%s -c %s/named.conf
TimeoutStartSec=30
Restart=on-failure
[Install]
WantedBy=multi-user.target
`, serviceType, command, p.dir)
}

func command(name string, args ...string) error {
	c := exec.Command(name, args...)
	if name == "apt-get" {
		c.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	}
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func systemctl(action, unit string) bool {
	return exec.Command("systemctl", action, "--quiet", unit).Run() == nil
}

var foreignUnits = []string{"named.service", "bind9.service", "named-chroot.service", "mpn-local-dns.service"}

func (p platform) ensureBIND() (result error) {
	if p.openRC {
		return p.ensureOpenRC()
	}
	for _, unit := range foreignUnits {
		if systemctl("is-active", unit) || systemctl("is-enabled", unit) {
			return fmt.Errorf("%s is active or enabled; migrate the existing DNS service before joining", unit)
		}
	}
	if _, err := os.Stat("/usr/sbin/named"); err == nil {
		if _, err := exec.LookPath("named-checkconf"); err != nil {
			return fmt.Errorf("install the BIND utilities: %w", err)
		}
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if p.install[0] == "apt-get" {
		if err := command("apt-get", "update"); err != nil {
			return err
		}
	}
	// The distro must not start its default configuration while installing the package.
	// Only remove masks created by this invocation.
	defer func() { result = errors.Join(result, command("systemctl", "daemon-reload")) }()
	for _, unit := range foreignUnits[:3] {
		path := filepath.Join("/run/systemd/system", unit)
		if err := os.Symlink("/dev/null", path); err != nil {
			if target, readErr := os.Readlink(path); readErr == nil && target == "/dev/null" {
				continue
			}
			return err
		}
		defer func() { result = errors.Join(result, os.Remove(path)) }()
	}
	result = command("systemctl", "daemon-reload")
	if result == nil {
		result = command(p.install[0], p.install[1:]...)
	}
	if _, err := os.Stat("/usr/sbin/named"); err == nil {
		result = errors.Join(result, command("systemctl", "disable", "named.service"))
	}
	return result
}

// replaceFile makes updates atomic and keeps private keys readable only by
// root and the named account.
func replaceFile(dest string, data []byte, mode os.FileMode, gid int) (err error) {
	f, err := os.CreateTemp(filepath.Dir(dest), ".mpn-dns-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err := f.Chown(-1, gid); err != nil {
		return err
	}
	if err := f.Chmod(mode); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), dest)
}

// Apply the final mode explicitly because the caller may use a restrictive umask.
func prepareDir(path string, uid, gid int) error {
	if err := os.MkdirAll(path, 0750); err != nil {
		return err
	}
	if err := os.Chown(path, uid, gid); err != nil {
		return err
	}
	return os.Chmod(path, 0750)
}

func (p platform) join(e localdns.Enrollment) error {
	if err := e.Validate(); err != nil {
		return err
	}
	// A new primary gets its own cache, including BIND's dynamic zone database.
	cacheRoot := filepath.Join(p.cache, "mpn-dns-agent")
	catalogDir := filepath.Join(cacheRoot, e.Catalog)
	p.cache = filepath.Join(catalogDir, e.Primary)
	config, err := e.AgentConfig(p.cache, p.pidFile)
	if err != nil {
		return err
	}
	if err := p.ensureBIND(); err != nil {
		return err
	}
	// The staging config contains the TSIG key and must stay private even on errors.
	if err := os.MkdirAll(p.dir, 0750); err != nil {
		return err
	}
	group, err := user.LookupGroup(p.account)
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(group.Gid)
	if err != nil {
		return err
	}
	for _, dir := range []string{p.dir, cacheRoot, catalogDir} {
		if err := prepareDir(dir, 0, gid); err != nil {
			return err
		}
	}
	account, err := user.Lookup(p.account)
	if err != nil {
		return err
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return err
	}
	if err := prepareDir(p.cache, uid, gid); err != nil {
		return err
	}
	final := filepath.Join(p.dir, "named.conf")
	stage := filepath.Join(p.dir, ".named.conf.check")
	if err := replaceFile(stage, []byte(config), 0640, gid); err != nil {
		return err
	}
	defer os.Remove(stage)
	if p.restoreLabels {
		if err := command("restorecon", "-R", p.dir, p.cache); err != nil {
			return err
		}
	}
	if err := command("named-checkconf", stage); err != nil {
		return err
	}
	previous, err := os.ReadFile(final)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	unit, mode := unitPath, os.FileMode(0644)
	if p.openRC {
		unit, mode = "/etc/init.d/mpn-dns-agent", 0755
	}
	if err := replaceFile(unit, []byte(p.unit()), mode, 0); err != nil {
		return err
	}
	wasEnabled := p.enabled()
	wasRunning := p.running()
	if err := os.Rename(stage, final); err != nil {
		return err
	}
	apply := func() error {
		if p.openRC {
			if err := command("rc-update", "-u"); err != nil {
				return err
			}
			return p.setOpenRC(true, true)
		}
		if err := command("systemctl", "daemon-reload"); err != nil {
			return err
		}
		if err := command("systemctl", "restart", service); err != nil {
			return err
		}
		return command("systemctl", "enable", service)
	}
	if err := apply(); err != nil {
		var rollback error
		if previous != nil {
			rollback = replaceFile(final, previous, 0640, gid)
			if rollback == nil && p.restoreLabels {
				rollback = command("restorecon", final)
			}
		} else {
			rollback = os.Remove(final)
		}
		if p.openRC {
			return errors.Join(err, rollback, p.setOpenRC(wasEnabled, wasRunning && rollback == nil))
		}
		action := "stop"
		if wasRunning && rollback == nil {
			action = "restart"
		}
		boot := "disable"
		if wasEnabled {
			boot = "enable"
		}
		return errors.Join(err, rollback, command("systemctl", action, service), command("systemctl", boot, service))
	}
	return nil
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: mpn-dns-agent join|status|stop|version")
	}
	if args[0] == "version" {
		fmt.Println(version)
		return nil
	}
	if args[0] == "status" {
		if !dnsHost().running() {
			return fmt.Errorf("DNS agent is inactive")
		}
		fmt.Println("DNS agent is active")
		return nil
	}
	if os.Geteuid() != 0 {
		return fmt.Errorf("run this command as root")
	}
	const lockDir = "/run/mpn-dns-agent-admin"
	if err := os.MkdirAll(lockDir, 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(lockDir, "lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	switch args[0] {
	case "join":
		dec := json.NewDecoder(io.LimitReader(os.Stdin, 8193))
		dec.DisallowUnknownFields()
		var e localdns.Enrollment
		if err := dec.Decode(&e); err != nil {
			return err
		}
		if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
			return fmt.Errorf("expected one DNS agent enrollment")
		}
		if err := dnsHost().join(e); err != nil {
			return err
		}
		fmt.Printf("DNS agent started for catalog %s at %s\n", e.Catalog, e.Primary)
	case "stop":
		p := dnsHost()
		if p.openRC {
			return p.setOpenRC(false, false)
		}
		return command("systemctl", "disable", "--now", service)
	default:
		return fmt.Errorf("usage: mpn-dns-agent join|status|stop|version")
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func openRCEnabled(name string) bool {
	data, err := exec.Command("rc-update", "show", "-v").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(line, "|", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == name && strings.TrimSpace(parts[1]) != "" {
			return true
		}
	}
	return false
}
func (p platform) running() bool {
	if p.openRC {
		return exec.Command("rc-service", "mpn-dns-agent", "status").Run() == nil
	}
	return systemctl("is-active", service)
}
func (p platform) enabled() bool {
	if p.openRC {
		return openRCEnabled("mpn-dns-agent")
	}
	return systemctl("is-enabled", service)
}

// Refuse to replace the primary or a pre-existing DNS service. Package
// installation on Alpine does not enable the distribution's default service.
func (p platform) ensureOpenRC() error {
	for _, name := range []string{"named", "bind", "bind9", "mpn-local-dns"} {
		if exec.Command("rc-service", name, "status").Run() == nil || openRCEnabled(name) {
			return fmt.Errorf("%s is active or enabled; free port 53 before joining", name)
		}
	}
	if !p.running() {
		l, err := net.Listen("tcp4", ":53")
		if err != nil {
			return fmt.Errorf("TCP port 53 unavailable: %w", err)
		}
		defer l.Close()
		udp, err := net.ListenPacket("udp4", ":53")
		if err != nil {
			return fmt.Errorf("UDP port 53 unavailable: %w", err)
		}
		defer udp.Close()
	}
	if err := command(p.install[0], p.install[1:]...); err != nil {
		return err
	}
	if _, err := exec.LookPath("named-checkconf"); err != nil {
		return err
	}
	if _, err := os.Stat("/usr/sbin/named"); err != nil {
		return err
	}
	return nil
}
func (p platform) setOpenRC(enabled, running bool) error {
	const name = "mpn-dns-agent"
	if running {
		action := "start"
		if p.running() {
			action = "restart"
		}
		if err := command("rc-service", name, action); err != nil {
			return err
		}
		time.Sleep(time.Second)
		if !p.running() {
			return fmt.Errorf("secondary named did not stay running; see /var/log/mpn-dns-agent.log")
		}
	} else if p.running() {
		if err := command("rc-service", name, "stop"); err != nil {
			return err
		}
	}
	if enabled && !p.enabled() {
		return command("rc-update", "add", name, "default")
	}
	if !enabled && p.enabled() {
		return command("rc-update", "del", name, "default")
	}
	return nil
}
