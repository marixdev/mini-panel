package ctl

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"

	"mpn/internal/approval"
	"mpn/internal/audit"
)

// The fleet (docs/rfc/001-multi-vps-hybrid.md): a hub manages this machine through mpn agent, which runs as its own account and
// sends the same requests as the web panel to the same socket. What the agent may ask for is decided here, on this machine, by a
// policy file that belongs to root; the hub cannot change it.

// Groups of operations, by what a hub that was broken into could do with them.
const (
	GroupRead    = "read"    // R: only reads
	GroupSite    = "site"    // S: runs the websites; can break one, and it can be put right again
	GroupSecret  = "secret"  // K: carries a password, a key or a certificate for this machine
	GroupOutside = "outside" // K': carries a secret that also works outside this machine (Cloudflare, cloud storage)
	GroupDestroy = "destroy" // D: deletes what cannot be got back
	GroupOpen    = "open"    // E: opens a way in or lowers a protection
	GroupPort    = "port"    // E': moves a port; its check needs a browser that reaches this machine directly
	GroupPanel   = "panel"   // P: the program itself
	GroupSelf    = "self"    // the panel's own business: the activity log, the Telegram alerts, the database browser
)

// What the agent may do with a group.
const (
	Allow   = "allow"   // with the agent's account alone
	Approve = "approve" // with an approval signed by a trusted key (see internal/approval)
	Local   = "local"   // never from the hub; only the panel of this machine
)

var opGroup = map[string]string{
	"site.add": GroupSite, "site.apply": GroupSite, "site.set": GroupSite, "site.domain": GroupSite,
	"site.ssl": GroupSite, "site.csr": GroupSite, "site.ssloff": GroupSite, "site.sslredirect": GroupSite,
	"site.vhostreset": GroupSite, "site.speed": GroupSite,
	"site.cronadd": GroupSite, "site.cronset": GroupSite, "site.crondel": GroupSite,
	"site.pm2action": GroupSite, "site.deploysetup": GroupSite, "site.deployrollback": GroupSite,
	"site.bgadd": GroupSite, "site.bgset": GroupSite, "site.bgdel": GroupSite, "site.bgrestart": GroupSite,
	"site.cache": GroupSite, "site.webmail": GroupSite, "app.install": GroupSite, "wp.run": GroupSite,
	"scan.enable": GroupSite, "scan.run": GroupSite, "scan.ignore": GroupSite,
	"mail.enable": GroupSite, "mail.ssl": GroupSite, "mail.webmail": GroupSite, "mail.domainadd": GroupSite,
	"mail.boxquota": GroupSite, "mail.aliasset": GroupSite, "mail.aliasdel": GroupSite,
	"db.add": GroupSite, "services.control": GroupSite, "services.install": GroupSite,
	"backup.create": GroupSite, "backup.keep": GroupSite, "backup.local": GroupSite,
	"cloud.enable": GroupSite, "cloud.sync": GroupSite, "cloud.fetch": GroupSite,

	"site.access": GroupSecret, "site.sslcustom": GroupSecret, "mail.boxadd": GroupSecret, "mail.boxpasswd": GroupSecret,
	"db.passwd": GroupSecret, "db.settings": GroupSecret,

	"mail.cfadd": GroupOutside, "cloud.connect": GroupOutside, "cloud.configure": GroupOutside,
	"cloud.oauthstart": GroupOutside, "cloud.oauthfinish": GroupOutside, "cloud.finish": GroupOutside,

	"site.remove": GroupDestroy, "db.remove": GroupDestroy, "mail.boxdel": GroupDestroy, "mail.domaindel": GroupDestroy,
	"mail.disable": GroupDestroy, "backup.restore": GroupDestroy, "backup.prune": GroupDestroy,
	"services.remove": GroupDestroy, "cloud.disconnect": GroupDestroy,

	"firewall.enable": GroupOpen, "firewall.disable": GroupOpen, "firewall.add": GroupOpen, "firewall.del": GroupOpen,
	"security.waf": GroupOpen, "security.f2b": GroupOpen, "security.unban": GroupOpen, "security.cloudflare": GroupOpen,
	"scan.disable": GroupOpen, "db.remote": GroupOpen, "site.vhostset": GroupOpen, "site.panelkey": GroupOpen,
	"panel.ssl": GroupOpen, "panel.sslcustom": GroupOpen, "panel.ssloff": GroupOpen,
	"panel.proxyhost": GroupOpen, "panel.tunnelip": GroupOpen,

	"port.set": GroupPort, "port.finish": GroupPort, "port.cancel": GroupPort,

	"panel.update": GroupPanel, "panel.uninstall": GroupPanel,

	"notify.test": GroupSelf, "notify.off": GroupSelf, "notify.hub": GroupSelf, "notify.chat": GroupSelf,
	"notify.rules": GroupSelf, "notify.noderules": GroupSelf, "notify.pair": GroupSelf, "notify.noderemove": GroupSelf,
	"notify.agent": GroupSelf, "notify.status": GroupSelf,
	"db.pma": GroupSelf, "db.pmadrop": GroupSelf, "db.pmaclean": GroupSelf, "db.adminer": GroupSelf, "db.adminerdrop": GroupSelf,
	"audit.note": GroupSelf,
}

// fleetOnly are the operations only the agent sends; the web panel has no use for them.
var fleetOnly = map[string]bool{"approval.nonce": true, "fleet.ops": true}

// opLocal are single operations that stay on this machine whatever their group allows.
var opLocal = map[string]bool{
	"panel.proxyhost": true, // proxy access is configured at the panel itself
	"panel.tunnelip":  true,
	"panel.uninstall": true, // removes everything; a person at this machine decides that
}

// GroupOf is the group of an operation; every read that is not listed is GroupRead.
func GroupOf(op string) string {
	if g, ok := opGroup[op]; ok {
		return g
	}
	if reads[op] {
		return GroupRead
	}
	return ""
}

// Groups lists every group, for the policy file and the pages.
var Groups = []string{GroupRead, GroupSite, GroupSecret, GroupOutside, GroupDestroy, GroupOpen, GroupPort, GroupPanel, GroupSelf}

// DefaultPolicy is what a machine that joins a fleet starts with.
func DefaultPolicy() map[string]string {
	return map[string]string{
		GroupRead: Allow, GroupSite: Allow,
		GroupSecret: Approve, GroupDestroy: Approve, GroupOpen: Approve, GroupPanel: Approve,
		GroupOutside: Local, GroupPort: Local, GroupSelf: Local,
	}
}

// strongest is how far a group may be opened up. A port change can never be checked from the hub, and the panel's own business
// is not the hub's.
var strongest = map[string]string{GroupPort: Local, GroupSelf: Local}

// Policy is the policy file of this machine (/etc/mpn/fleet-policy.json) and the trust file it goes with.
type Policy struct {
	Groups map[string]string
	Trust  *approval.Trust
}

// DefaultPolicyPath is where the policy file is.
const DefaultPolicyPath = "/etc/mpn/fleet-policy.json"

type policyFile struct {
	Version int               `json:"version"`
	Groups  map[string]string `json:"groups"`
}

// ParsePolicy checks a policy file. A group that is missing takes its default; a group may never be opened beyond what strongest
// allows.
func ParsePolicy(b []byte) (map[string]string, error) {
	var pf policyFile
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&pf); err != nil {
		return nil, errors.New("the policy file is not valid")
	}
	if pf.Version != 1 {
		return nil, fmt.Errorf("unknown version %d of the policy file", pf.Version)
	}
	out := DefaultPolicy()
	for g, mode := range pf.Groups {
		if _, ok := out[g]; !ok {
			return nil, fmt.Errorf("unknown group %q in the policy file", g)
		}
		if mode != Allow && mode != Approve && mode != Local {
			return nil, fmt.Errorf("group %s: unknown mode %q", g, mode)
		}
		if strongest[g] == Local && mode != Local {
			return nil, fmt.Errorf("group %s can only be %s", g, Local)
		}
		out[g] = mode
	}
	return out, nil
}

// MarshalPolicy writes a policy file, its groups in a fixed order.
func MarshalPolicy(groups map[string]string) []byte {
	b, _ := json.MarshalIndent(policyFile{Version: 1, Groups: groups}, "", "  ")
	return append(b, '\n')
}

// LoadPolicy reads the policy and the trust file. Both must belong to root.
func LoadPolicy(policyPath, trustPath string) (*Policy, error) {
	f, err := os.Open(policyPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := approval.CheckRootFile(f); err != nil {
		return nil, fmt.Errorf("%s: %w", policyPath, err)
	}
	b, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil {
		return nil, err
	}
	groups, err := ParsePolicy(b)
	if err != nil {
		return nil, err
	}
	trust, err := approval.LoadTrust(trustPath)
	if err != nil {
		return nil, err
	}
	return &Policy{Groups: groups, Trust: trust}, nil
}

// Mode says what the agent needs for an operation.
func (p *Policy) Mode(op string) string {
	if opLocal[op] {
		return Local
	}
	g := GroupOf(op)
	if g == "" {
		return Local
	}
	if m, ok := p.Groups[g]; ok {
		return m
	}
	return Local
}

// agentGate decides on a request of mpn agent. It returns the request to run (the signed one, opened, when there is one) and the
// approval key that signed it, or the answer to send instead. Every refusal reads "not allowed" to the agent; the reason goes to the
// log of this machine, where a person can see it and the hub cannot use it to guess.
func (s *Server) agentGate(req Request) (Request, string, *Response) {
	deny := func(op, why string) (Request, string, *Response) {
		if s.Log != nil {
			s.Log([]string{"fleet", op}, errors.New(why))
		}
		if s.Audit != nil {
			job := req.Job
			if audit.ValidJob(job) != nil {
				job = "" // what the agent sent is not written unchecked
			}
			if !Known(op) {
				op = "?"
			}
			s.Audit(audit.Entry{Op: "fleet.denied", Kind: "security", Detail: audit.CleanDetail(op + ": " + why), Job: job, Danger: true})
		}
		return Request{}, "", &Response{Error: "not allowed"}
	}
	if s.Policy == nil {
		return deny(req.Op, "no policy")
	}
	p, err := s.Policy()
	if err != nil {
		return deny(req.Op, "the policy cannot be read: "+err.Error())
	}
	keyID := ""
	if req.Signed != nil {
		outer := req
		if outer.Op != "" || outer.Job != "" || outer.Actor != "" {
			return deny(outer.Op, "a signed request carries nothing beside it")
		}
		sg := outer.Signed
		if err := audit.ValidJob(sg.Job); err != nil || sg.Job == "" {
			return deny("", "a signed request needs a job")
		}
		if s.Nonces == nil || !s.Nonces.Take(sg.Approval.Nonce) {
			return deny("", "unknown, expired or used nonce")
		}
		if keyID, err = p.Trust.Verify(sg.Approval, sg.Job, sg.Request); err != nil {
			return deny("", err.Error())
		}
		inner, err := readRequest(bytes.NewReader(sg.Request))
		if err != nil || inner.Signed != nil {
			return deny("", "the signed request is not valid")
		}
		if inner.Job != "" && inner.Job != sg.Job {
			return deny(inner.Op, "the job inside differs from the signed job")
		}
		inner.Job = sg.Job
		req = inner
	}
	if req.Op == "panel.ssl" && req.CFToken != "" {
		return deny(req.Op, "a Cloudflare token for panel TLS must be entered locally")
	}
	switch p.Mode(req.Op) {
	case Allow:
	case Approve:
		if keyID == "" {
			return deny(req.Op, "needs an approval")
		}
	default:
		return deny(req.Op, "only from the panel of this machine")
	}
	return req, keyID, nil
}

// answerFleet answers the operations the helper does itself.
func (s *Server) answerFleet(req Request) Response {
	switch req.Op {
	case "approval.nonce":
		if s.Nonces == nil {
			return Response{Error: "not allowed"}
		}
		n, err := s.Nonces.New()
		if err != nil {
			return Response{Error: err.Error()}
		}
		return Response{OK: true, Output: n}
	case "fleet.ops":
		var p *Policy
		if s.Policy != nil {
			p, _ = s.Policy()
		}
		b, _ := json.Marshal(Ops(p))
		return Response{OK: true, Output: string(b)}
	}
	return Response{Error: "unknown operation"}
}

// OpInfo describes an operation to the hub, so it offers only what this machine knows and says beforehand what needs an approval.
type OpInfo struct {
	Op    string `json:"op"`
	Write bool   `json:"write"`
	Group string `json:"group"`
	Mode  string `json:"mode,omitempty"` // only when a policy is given
}

// Ops lists every operation of the helper, sorted.
func Ops(p *Policy) []OpInfo {
	var out []OpInfo
	for op := range writes {
		out = append(out, OpInfo{Op: op, Write: true, Group: GroupOf(op)})
	}
	for op := range reads {
		out = append(out, OpInfo{Op: op, Group: GroupOf(op)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Op < out[j].Op })
	if p != nil {
		for i := range out {
			out[i].Mode = p.Mode(out[i].Op)
		}
	}
	return out
}
