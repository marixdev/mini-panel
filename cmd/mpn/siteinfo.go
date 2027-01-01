package main

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"mpn/internal/apache"
	"mpn/internal/backup"
	"mpn/internal/distro"
	"mpn/internal/phpmodules"
	"mpn/internal/provision"
	"mpn/internal/resourceprofile"
	"mpn/internal/site"
	"mpn/internal/tune"
	"mpn/internal/unit"
	"mpn/internal/vhost"
)

// siteInfo is what the overview of a site shows. It is read by the root helper, because the size of a home directory and the
// state of a service are not for the unprivileged web process to look at.
type siteInfo struct {
	Name          string            `json:"name"`
	Kind          string            `json:"kind"`
	User          string            `json:"user"`
	Hostnames     []string          `json:"hostnames"`
	Root          string            `json:"root"`
	RootSub       string            `json:"root_sub"`
	RootOutside   bool              `json:"root_outside"` // the root is not below htdocs (made by hand); it cannot be changed here
	TLS           bool              `json:"tls"`
	CertExpiry    int64             `json:"cert_expiry,omitempty"`
	Running       bool              `json:"running"`
	RunDetail     string            `json:"run_detail,omitempty"`
	DiskBytes     int64             `json:"disk_bytes"`
	DiskCut       bool              `json:"disk_cut,omitempty"`
	LastBackup    string            `json:"last_backup,omitempty"`
	PHPBackend    string            `json:"php_backend"`
	PHPVersion    string            `json:"php_version,omitempty"`
	PHPValues     map[string]string `json:"php_values,omitempty"` // every setting with the value that runs
	PHPExtensions []phpmodules.Item `json:"php_extensions,omitempty"`
	PHPOverrides  map[string]bool   `json:"php_overrides,omitempty"`
	PHPSet        map[string]string `json:"php_set,omitempty"` // the settings the site changed
	PHPMemory     int               `json:"php_memory_default,omitempty"`
	NodeVer       string            `json:"node_version,omitempty"`
	PyVer         string            `json:"python_version,omitempty"`
	Entry         string            `json:"entry,omitempty"`
	Port          int               `json:"port,omitempty"`
	MemMB         int               `json:"mem_mb,omitempty"`
	Upstream      string            `json:"upstream,omitempty"`
	InstalledPHP  []string          `json:"installed_php"`
	InstalledNode []string          `json:"installed_node"`
	InstalledPy   []string          `json:"installed_python"`
	Nginx         string            `json:"nginx"`
}

func sh(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// siteDiskUsage measures apparent bytes with both GNU and BusyBox du. The
// short -b option already implies apparent size; BusyBox rejects --apparent-size.
func siteDiskUsage(home string) (int64, bool) {
	out, err := sh(8*time.Second, "du", "-sb", home)
	if err != nil {
		return 0, true
	}
	fields := strings.Fields(out)
	if len(fields) == 0 {
		return 0, true
	}
	n, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil || n < 0 {
		return 0, true
	}
	return n, false
}

func certExpiry(name string) int64 {
	b, err := os.ReadFile(provision.CertDir(name) + "/fullchain.pem")
	if err != nil {
		return 0
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return 0
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		return 0
	}
	return c.NotAfter.Unix()
}

func lastBackup(name string) string {
	ents, err := os.ReadDir(backup.SiteDir(name))
	if err != nil {
		return ""
	}
	var stamps []string
	for _, e := range ents {
		if e.IsDir() && backup.ValidStamp(e.Name()) {
			stamps = append(stamps, e.Name())
		}
	}
	sort.Strings(stamps)
	if len(stamps) == 0 {
		return ""
	}
	return stamps[len(stamps)-1]
}

// running says whether the site is being served: the PHP pool exists and its master runs, the node unit is active, or (for
// static and proxy sites) its vhost is in place.
func running(s site.Site) (bool, string) {
	if distro.HostFamily() == distro.Alpine {
		if _, err := os.Stat(provision.AlpineVhostPath(s)); err != nil {
			return false, "nginx"
		}
		if _, err := sh(3*time.Second, "rc-service", "nginx", "status"); err != nil {
			return false, "nginx"
		}
		if s.Kind == site.PHP {
			svc := distro.Alpine.PHPService(s.PHPVersion)
			if s.PHPProfileName() != "" {
				svc = s.PHPProfileName()
			}
			fi, err := os.Stat(provision.AlpinePHPSocket(s))
			if err != nil || fi.Mode()&os.ModeSocket == 0 {
				return false, svc
			}
			_, err = sh(3*time.Second, "rc-service", svc, "status")
			if err == nil && s.Apache() {
				front := provision.AlpineApacheService(s)
				if fi, e := os.Stat(site.ApacheSocket(s.Name)); e != nil || fi.Mode()&os.ModeSocket == 0 {
					return false, front
				}
				_, err = sh(3*time.Second, "rc-service", front, "status")
				return err == nil, svc + " + " + front
			}
			return err == nil, svc
		}
		if s.Kind == site.Node || s.Kind == site.Python || s.Kind == site.Go {
			svc := provision.AlpineAppService(s)
			_, err := sh(3*time.Second, "rc-service", svc, "status")
			return err == nil, svc
		}
		return s.Kind == site.Static || s.Kind == site.Proxy, "nginx"
	}
	switch s.Kind {
	case site.PHP:
		svc := distro.PHPService(s.PHPVersion)
		socket := s.NginxPHPSocket()
		if s.PHPProfileName() != "" {
			svc = s.PHPProfileName() + ".service"
		}
		units := []string{svc}
		if s.Apache() {
			socket = site.ApachePHPSocket(s.Name)
			units = append(units, apache.Unit(s), apache.Front(s)+".socket")
		}
		label := strings.Join(units, " + ")
		if info, err := os.Stat(socket); err != nil || info.Mode()&os.ModeSocket == 0 {
			return false, label
		}
		for _, name := range units {
			if out, _ := sh(3*time.Second, "systemctl", "is-active", name); out != "active" {
				return false, label
			}
		}
		return true, label
	case site.Node, site.Python, site.Go:
		out, _ := sh(3*time.Second, "systemctl", "is-active", unit.Name(s))
		return out == "active", unit.Name(s)
	}
	_, err := os.Stat("/etc/nginx/sites-enabled/" + s.Name + ".conf")
	return err == nil, "nginx"
}

func buildInfo(s site.Site, ramMB int) siteInfo {
	p := tune.New(tune.Input{RAMMB: ramMB, CPUs: 1})
	if distro.HostFamily() == distro.Alpine {
		p = p.AlpineLowMemory()
	}
	in := siteInfo{Name: s.Name, Kind: string(s.Kind), User: s.User, Hostnames: s.Hostnames, Root: s.Root, TLS: s.TLS,
		InstalledPHP: site.InstalledPHP(), InstalledNode: site.InstalledNode(unit.NodeRoot), InstalledPy: site.InstalledPython("/usr/bin")}
	if sub, ok := s.RootSub(); ok {
		in.RootSub = sub
	} else {
		in.RootOutside = true
	}
	if s.TLS {
		in.CertExpiry = certExpiry(s.Name)
	}
	in.Running, in.RunDetail = running(s)
	in.LastBackup = lastBackup(s.Name)
	in.DiskBytes, in.DiskCut = siteDiskUsage("/home/" + s.User)
	switch s.Kind {
	case site.PHP:
		in.PHPBackend = s.PHPBackend
		if os.Geteuid() == 0 && !resourceprofile.Detect().Limited() && s.App == "" && !s.Apache() && s.CustomVhost == "" && phpmodules.Supported(distro.HostFamily(), s.PHPVersion) {
			in.PHPExtensions, _ = phpmodules.Discover(context.Background(), distro.HostFamily(), s.PHPVersion)
			in.PHPOverrides = s.PHPExtensions
		}
		in.PHPVersion, in.PHPSet, in.PHPMemory = s.PHPVersion, s.PHPIni, p.PHPMemoryLimitMB
		in.PHPValues = map[string]string{}
		for _, k := range site.PHPSettings("") {
			in.PHPValues[k.Name] = s.PHPValue(k.Name, p.PHPMemoryLimitMB)
		}
	case site.Node:
		in.NodeVer, in.Entry, in.Port, in.MemMB = s.NodeVersion, s.Entry, s.NodePort, s.MemMB
	case site.Python:
		in.PyVer, in.Entry, in.Port, in.MemMB = s.PyVersion, s.Entry, s.NodePort, s.MemMB
	case site.Go:
		in.Entry, in.Port, in.MemMB = s.Entry, s.NodePort, s.MemMB
	case site.Proxy:
		in.Upstream = s.Upstream
	}
	if distro.HostFamily() == distro.Alpine {
		in.Nginx, _ = provision.AlpineVhost(s)
		return in
	}
	if conf, err := vhost.Render(s, vhost.Options{TLS: s.TLS, CertDir: provision.CertDir(s.Name)}); err == nil {
		in.Nginx = conf
	}
	return in
}

func siteInfoCmd(args []string) {
	fs := flag.NewFlagSet("site info", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	name := fs.String("name", "", "site name")
	ram := fs.Int("ram", 0, "host RAM in MB for the default PHP memory; detected when 0")
	_ = fs.Parse(args)
	st := openStore(*db)
	defer st.Close()
	s, err := st.GetSite(*name)
	fail(err)
	if *ram == 0 {
		if m, _ := readMeminfo(); m > 0 {
			*ram = m
		} else {
			*ram = 1024
		}
	}
	printJSON(buildInfo(s, *ram))
	_ = fmt.Sprint
}
