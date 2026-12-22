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

	"mpn/internal/localdns"
)

const dnsDir = "/etc/bind/mpn"
const dnsUnit = "mpn-local-dns.service"
const dnsUnitPath = "/etc/systemd/system/" + dnsUnit

const dnsService = `[Unit]
Description=Mini Panel authoritative DNS
After=network.target
[Service]
Type=notify
ExecStart=/usr/sbin/named -f -u bind -c /etc/bind/mpn/current/named.conf
TimeoutStartSec=30
Restart=on-failure
[Install]
WantedBy=multi-user.target
`

func dnsCommand(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// prepareLocalDNS installs the Debian/Ubuntu packages on a fresh host. The
// distribution unit stays masked during installation so it cannot bind :53
// with the distribution's recursive configuration.
func prepareLocalDNS() (retErr error) {
	if _, err := os.Stat("/usr/sbin/named"); err == nil {
		for _, unit := range []string{"named.service", "bind9.service"} {
			if exec.Command("systemctl", "is-active", "--quiet", unit).Run() == nil ||
				exec.Command("systemctl", "is-enabled", "--quiet", unit).Run() == nil {
				return fmt.Errorf("the distribution BIND9 service is active or enabled; free port 53 before starting Local DNS")
			}
		}
		if _, err := exec.LookPath("named-checkconf"); err != nil {
			return fmt.Errorf("install bind9-utils or bind9utils before starting Local DNS")
		}
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := exec.LookPath("apt-get"); err != nil {
		return fmt.Errorf("install BIND9 and its utilities before starting Local DNS")
	}
	const mask = "/run/systemd/system/named.service"
	if err := os.Symlink("/dev/null", mask); err != nil {
		return fmt.Errorf("prevent the distribution BIND9 service from starting: %w", err)
	}
	defer func() {
		retErr = errors.Join(retErr, os.Remove(mask), dnsCommand("systemctl", "daemon-reload"))
	}()
	if err := dnsCommand("systemctl", "daemon-reload"); err != nil {
		return err
	}
	apt := exec.Command("apt-get", "install", "-y", "--no-install-recommends", "bind9")
	apt.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	output, err := apt.CombinedOutput()
	var disableErr error
	if _, statErr := os.Stat("/usr/sbin/named"); statErr == nil {
		disableErr = dnsCommand("systemctl", "disable", "named.service")
	}
	if err != nil {
		return errors.Join(fmt.Errorf("install BIND9: %w: %s", err, strings.TrimSpace(string(output))), disableErr)
	}
	if _, err := exec.LookPath("named-checkconf"); err != nil {
		return errors.Join(fmt.Errorf("install the BIND9 utilities before starting Local DNS"), disableErr)
	}
	return disableErr
}

func runLocalDNS(args []string) {
	if len(args) == 0 || (args[0] == "agent-enroll" && len(args) != 3) ||
		(args[0] == "agent-revoke" && len(args) != 2) ||
		(args[0] == "status" && len(args) > 2) ||
		(args[0] != "agent-enroll" && args[0] != "agent-revoke" && args[0] != "status" && len(args) != 1) {
		fail(fmt.Errorf("usage: mpn localdns status|enable|disable|change|agent-enroll SECONDARY_IP PRIMARY_IP|agent-revoke SECONDARY_IP"))
	}
	if args[0] == "status" {
		state, err := loadLocalDNS()
		fail(err)
		for i := range state.Zones {
			if len(args) == 1 || state.Zones[i].Name != args[1] {
				state.Zones[i].Records = nil
			}
		}
		state.Running = exec.Command("systemctl", "is-active", "--quiet", dnsUnit).Run() == nil
		for address := range state.Catalogs {
			state.Agents = append(state.Agents, address)
		}
		sort.Strings(state.Agents)
		state.Catalogs = nil
		printJSON(state)
		return
	}
	fail(os.MkdirAll(dnsDir, 0755))
	lock, err := os.OpenFile(filepath.Join(dnsDir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	fail(err)
	defer lock.Close()
	fail(syscall.Flock(int(lock.Fd()), syscall.LOCK_EX))
	state, err := loadLocalDNS()
	fail(err)
	switch args[0] {
	case "enable":
		fail(prepareLocalDNS())
		fail(os.WriteFile(dnsUnitPath, []byte(dnsService), 0644))
		fail(dnsCommand("systemctl", "daemon-reload"))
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
			fail(applyLocalDNS(state))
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
	fail(applyLocalDNS(state))
}

func loadLocalDNS() (localdns.State, error) {
	var state localdns.State
	data, err := os.ReadFile(filepath.Join(dnsDir, "current", "state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	err = json.Unmarshal(data, &state)
	return state, err
}

func writeLocalDNS(dir string, state localdns.State) (string, error) {
	var conf strings.Builder
	conf.WriteString("options { directory \"/var/cache/bind\"; pid-file none;" +
		localdns.AuthoritativeOptions + "};\ncontrols {};\n")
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
		if err := os.WriteFile(file, []byte(state.CatalogText(ip, c)), 0644); err != nil {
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
		if err := os.WriteFile(file, []byte(zone), 0644); err != nil {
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
	if err := os.WriteFile(configFile, []byte(conf.String()), mode); err != nil {
		return "", err
	}
	if len(state.Catalogs) != 0 {
		group, err := user.LookupGroup("bind")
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

func applyLocalDNS(state localdns.State) error {
	for ip, c := range state.Catalogs {
		c.Serial = max(uint32(time.Now().Unix()), c.Serial+1)
		state.Catalogs[ip] = c
	}
	dir, err := os.MkdirTemp(dnsDir, "generation-")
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
	configFile, err := writeLocalDNS(dir, state)
	if err != nil {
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
	current := filepath.Join(dnsDir, "current")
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
	wasEnabled := exec.Command("systemctl", "is-enabled", "--quiet", dnsUnit).Run() == nil
	wasRunning := exec.Command("systemctl", "is-active", "--quiet", dnsUnit).Run() == nil
	if state.Enabled {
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
	if filepath.Dir(previous) == dnsDir && strings.HasPrefix(filepath.Base(previous), "generation-") {
		os.RemoveAll(previous)
	}
	return nil
}
