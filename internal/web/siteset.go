package web

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/distro"
	"mpn/internal/phpmodules"
	"mpn/internal/site"
	"mpn/internal/webauth"
)

// siteInfo is the answer of "mpn site info": what the overview of a site shows.
type siteInfo struct {
	Name          string            `json:"name"`
	Kind          string            `json:"kind"`
	User          string            `json:"user"`
	Hostnames     []string          `json:"hostnames"`
	Root          string            `json:"root"`
	RootSub       string            `json:"root_sub"`
	RootOutside   bool              `json:"root_outside"`
	TLS           bool              `json:"tls"`
	CertExpiry    int64             `json:"cert_expiry"`
	Running       bool              `json:"running"`
	RunDetail     string            `json:"run_detail"`
	DiskBytes     int64             `json:"disk_bytes"`
	DiskCut       bool              `json:"disk_cut"`
	LastBackup    string            `json:"last_backup"`
	PHPBackend    string            `json:"php_backend"`
	PHPVersion    string            `json:"php_version"`
	PHPValues     map[string]string `json:"php_values"`
	PHPExtensions []phpmodules.Item `json:"php_extensions"`
	PHPOverrides  map[string]bool   `json:"php_overrides"`
	PHPSet        map[string]string `json:"php_set"`
	PHPMemory     int               `json:"php_memory_default"`
	NodeVer       string            `json:"node_version"`
	PyVer         string            `json:"python_version"`
	Entry         string            `json:"entry"`
	Port          int               `json:"port"`
	MemMB         int               `json:"mem_mb"`
	Upstream      string            `json:"upstream"`
	InstalledPHP  []string          `json:"installed_php"`
	InstalledNode []string          `json:"installed_node"`
	InstalledPy   []string          `json:"installed_python"`
	Nginx         string            `json:"nginx"`
}

// phpField is one PHP setting as the form shows it.
type phpField struct {
	Name, Value, Default, Hint string
	Common, Changed            bool
	Choices                    []string
}

// overview is what the overview tab draws, worked out from the answer of the helper.
type overview struct {
	siteInfo
	DiskText, CertText, BackupText string
	CertSoon                       bool // fewer than 14 days left
	PHPVersions, NodeVersions      []string
	PyVersions                     []string
	Fields                         []phpField
	More                           []phpField // settings that are not one of the six common ones
	Extensions                     []extensionField
	Home                           string // the folder every web root lies in
}

func humanBytes(n int64) string { return humanSize(n) }
func (s *Server) loadOverview(row siteRow) (*overview,
	string) {
	return s.loadOverviewText(T, row)
}

func (s *Server) loadOverviewText(T translator, row siteRow) (*overview, string) {
	var in siteInfo
	if e := s.listText(T, ctl.Request{Op: "site.info", Site: row.Name}, &in); e != "" {
		return nil, e
	}
	o := &overview{siteInfo: in, Home: site.HtdocsOf(row.User) + "/"}
	if in.DiskCut {
		o.DiskText = T("ov.disk.big")
	} else {
		o.DiskText = humanBytes(in.DiskBytes)
	}
	if in.CertExpiry > 0 {
		exp := time.Unix(in.CertExpiry, 0)
		days := int(time.Until(exp).Hours() / 24)
		o.CertText, o.CertSoon = T("ov.cert.until", exp.Local().Format("02/01/2006"), days), days < 14
	}
	if in.LastBackup != "" {
		o.BackupText = stampText(in.LastBackup)
	}
	// Only versions that are installed are offered, and the one in use is always among them.
	o.PHPVersions = withCurrent(in.InstalledPHP, in.PHPVersion)
	o.NodeVersions = withCurrent(in.InstalledNode, in.NodeVer)
	o.PyVersions = withCurrent(in.InstalledPy, in.PyVer)
	if row.Kind == string(site.PHP) {
		for _, m := range in.PHPExtensions {
			f := extensionField{Item: m, Choice: "inherit", Effective: m.Loaded}
			if val, ok := in.PHPOverrides[m.ID]; ok {
				f.Effective = val
				if val {
					f.Choice = "on"
				} else {
					f.Choice = "off"
				}
			}
			o.Extensions = append(o.Extensions, f)
		}
		for _, d := range site.PHPSettings(strconv.Itoa(in.PHPMemory) + "M") {
			f := phpField{Name: d.Name, Default: d.Default, Hint: hintFor(T, d.Name, d.Hint), Common: d.Common, Choices: d.Choices, Value: in.PHPValues[d.Name]}
			_, f.Changed = in.PHPSet[d.Name]
			if f.Common {
				o.Fields = append(o.Fields, f)
			} else {
				o.More = append(o.More, f)
			}
		}
	}
	return o, ""
}

// hintFor is the description of a PHP setting in the request's language; the English one of the site package is the
// fallback.
func hintFor(T translator, name, fallback string) string {
	if s := T("ph." + name); s != "ph."+name {
		return s
	}
	return fallback
}

func withCurrent(installed []string, cur string) []string {
	out := slices.Clone(installed)
	if cur != "" && !slices.Contains(out, cur) {
		out = append(out, cur)
	}
	return out
}

// settingsRequest reads the settings form of a site into a request for the helper. The kind comes from the stored site, never
// from the form. Every value is checked here too, so that a mistake is explained in Vietnamese next to its name.
func (s *Server) settingsRequest(r *http.Request, row siteRow, info siteInfo) (ctl.Request, string) {
	return s.siteSettingsRequest(r, ctl.Request{Op: "site.set", Site: row.Name, Kind: row.Kind}, info)
}

func (s *Server) siteSettingsRequest(r *http.Request, req ctl.Request, info siteInfo) (ctl.Request, string) {
	T := translatorForRequest(r)
	get := func(k string) string { return strings.TrimSpace(r.PostFormValue(k)) }
	kind := site.Kind(req.Kind)
	if distro.HostFamily() == distro.Alpine && (kind != site.Static && kind != site.PHP && kind != site.Proxy || get("php_backend") == "apache" || strings.Trim(get("root_sub"), "/") != "") {
		return req, "Alpine supports static, reverse proxy and Nginx PHP sites with the existing htdocs root only."
	}
	if kind != site.Proxy {
		if info.RootOutside {
			if req.Op != "site.kind" {
				return req, T("set.err.rootoutside")
			}
			req.KeepRoot = true
		}
		req.RootSub = strings.Trim(get("root_sub"), "/")
		if !site.ValidSubdir(req.RootSub) {
			return req, T("set.err.root")
		}
	}
	switch kind {
	case site.PHP:
		req.PHPBackend = get("php_backend")
		if !site.ValidPHPBackend(req.PHPBackend) {
			return req, T("set.err.backend")
		}
		req.PHP = get("php")
		if !site.ValidPHPVersion(req.PHP) || !slices.Contains(withCurrent(info.InstalledPHP, info.PHPVersion), req.PHP) {
			return req, T("set.err.php", req.PHP)
		}
		req.PHPIni = map[string]string{}
		for _, d := range site.PHPSettings(strconv.Itoa(info.PHPMemory) + "M") {
			v := get("ini_" + d.Name)
			if v == "" || v == d.Default {
				continue // what the machine does anyway is not stored
			}
			if hint, ok := site.CheckPHPSetting(d.Name, v); !ok {
				return req, T("set.err.ini", d.Name, v, hintFor(T, d.Name, hint))
			}
			req.PHPIni[d.Name] = v
		}
		if site.UploadLargerThanPost(req.PHPIni) {
			return req, T("set.err.upload")
		}
	case site.Node:
		req.Node, req.Entry = get("node"), get("entry")
		if !site.ValidNodeVersion(req.Node) || !slices.Contains(withCurrent(info.InstalledNode, info.NodeVer), req.Node) {
			return req, T("set.err.node", req.Node)
		}
		if !site.ValidEntry(req.Entry) {
			return req, T("set.err.entry")
		}
		var err error
		if req.Port, err = appPortField(get("port")); err != nil {
			return req, T("set.err.port")
		}
		if m := get("mem"); m != "" {
			if req.Mem, err = strconv.Atoi(m); err != nil || !site.ValidMemMB(req.Mem) {
				return req, T("set.err.mem")
			}
		}
	case site.Python:
		req.Python, req.Entry = get("python"), get("entry")
		if !site.ValidPythonVersion(req.Python) || !slices.Contains(withCurrent(info.InstalledPy, info.PyVer), req.Python) {
			return req, T("set.err.python", req.Python)
		}
		if !site.ValidPythonEntry(req.Entry) {
			return req, T("set.err.pyentry")
		}
		var err error
		if req.Port, err = appPortField(get("port")); err != nil {
			return req, T("set.err.port")
		}
		if m := get("mem"); m != "" {
			if req.Mem, err = strconv.Atoi(m); err != nil || !site.ValidMemMB(req.Mem) {
				return req, T("set.err.mem")
			}
		}
	case site.Go:
		req.Entry, req.Port = get("entry"), info.Port
		if req.Op == "site.kind" {
			var err error
			if req.Port, err = appPortField(get("port")); err != nil {
				return req, T("set.err.port")
			}
		}
		if !site.ValidEntry(req.Entry) {
			return req, T("set.err.entry")
		}
		if m := get("mem"); m != "" {
			v, err := strconv.Atoi(m)
			if err != nil || !site.ValidMemMB(v) {
				return req, T("set.err.mem")
			}
			req.Mem = v
		}
	case site.Proxy:
		req.Upstream = get("upstream")
		if !site.ValidUpstream(req.Upstream) {
			return req, T("set.err.upstream")
		}
	}
	return req, ""
}

// appPortField reads the port of an app from the form: empty means a Unix socket (0), a number must be a port an app may use.
func appPortField(v string) (int, error) {
	if strings.TrimSpace(v) == "" {
		return 0, nil
	}
	p, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || !site.ValidAppPort(p) {
		return 0, fmt.Errorf("invalid port %q", v)
	}
	return p, nil
}

func (s *Server) saveSettings(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	row, status, msg := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	if distro.HostFamily() == distro.Alpine && row.Kind == "proxy" && !s.isAdmin(ss) {
		http.Error(w, T("err.forbidden"), http.StatusForbidden)
		return
	}
	back := siteTab(row.Name, "")
	o, e := s.loadOverviewText(T, row)
	if e != "" {
		s.refuseTo(w, ss, back, T("set.fail"), e)
		return
	}
	req, problem := s.settingsRequest(r, row, o.siteInfo)
	if problem != "" {
		s.refuseTo(w, ss, back, T("set.fail"), problem)
		return
	}
	res := s.runText(r, T, T("act.site.set", row.Name), req)
	res.Back = back
	if !res.OK {
		switch {
		case strings.Contains(res.Output, "is already used by site"):
			res.Error = T("set.err.portused")
		case strings.Contains(res.Output, "is not installed on this machine"):
			res.Error = T("set.err.notinstalled")
		}
		res.Error = fmt.Sprintf("%s %s", res.Error, T("set.restored"))
	}
	s.finish(w, r, res)
}

func (s *Server) changeSiteKind(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	row, status, message := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, message, status)
		return
	}
	target := r.PostFormValue("kind")
	if r.PostFormValue("from_kind") != row.Kind || target == row.Kind || !slices.Contains(s.Resource.Kinds(siteKinds), target) ||
		(distro.HostFamily() == distro.Alpine && (row.App != "" || (target != "static" && target != "php" && target != "proxy"))) {
		http.Error(w, T("err.kind"), http.StatusBadRequest)
		return
	}
	back := siteTab(row.Name, "")
	o, problem := s.loadOverviewText(T, row)
	if problem != "" {
		s.refuseTo(w, ss, back, T("kind.change"), problem)
		return
	}
	req, problem := s.siteSettingsRequest(r, ctl.Request{Op: "site.kind", Site: row.Name, Kind: target, FromKind: row.Kind}, o.siteInfo)
	if problem != "" {
		s.refuseTo(w, ss, back+"?change_kind="+target+"#change-kind", T("kind.change"), problem)
		return
	}
	result := s.runText(r, T, T("kind.change"), req)
	result.Back = back
	if !result.OK {
		result.Back += "?change_kind=" + target + "#change-kind"
	}
	s.finish(w, r, result)
}

type extensionField struct {
	phpmodules.Item
	Choice    string
	Effective bool
}

func (s *Server) saveExtensions(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	row, status, msg := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	back := siteTab(row.Name, "")
	if row.Kind != "php" || row.App != "" || s.Resource.Limited() {
		http.Error(w, T("ext.unavailable"), http.StatusForbidden)
		return
	}
	php := r.PostFormValue("php")
	if !site.ValidPHPVersion(php) {
		http.Error(w, T("ext.invalid"), http.StatusBadRequest)
		return
	}
	overrides := map[string]bool{}
	for key, vals := range r.PostForm {
		if !strings.HasPrefix(key, "ext_") {
			continue
		}
		id := strings.TrimPrefix(key, "ext_")
		if !site.ValidPHPExtension(id) || len(vals) != 1 {
			http.Error(w, T("ext.invalid"), http.StatusBadRequest)
			return
		}
		switch vals[0] {
		case "inherit":
		case "on":
			overrides[id] = true
		case "off":
			overrides[id] = false
		default:
			http.Error(w, T("ext.invalid"), http.StatusBadRequest)
			return
		}
	}
	if r.PostFormValue("reset") == "1" {
		overrides = map[string]bool{}
	}
	res := s.runText(r, T, T("ext.title"), ctl.Request{Op: "site.extensions", Site: row.Name, PHP: php, PHPExtensions: overrides})
	res.Back = back
	s.finish(w, r, res)
}
