package ctl

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"mpn/internal/approval"
	"mpn/internal/audit"
)

const (
	webUID   = 997
	agentUID = 996
	node     = "node-1234-abcd"
)

func TestEveryOperationHasAGroup(t *testing.T) {
	for op := range writes {
		if g := GroupOf(op); g == "" || g == GroupRead {
			t.Errorf("write %s has group %q", op, g)
		}
	}
	for op := range reads {
		if GroupOf(op) == "" {
			t.Errorf("read %s has no group", op)
		}
	}
	for op := range opGroup {
		if !Known(op) {
			t.Errorf("%s is in a group but is not an operation", op)
		}
	}
	for g, mode := range DefaultPolicy() {
		if mode != Allow && mode != Approve && mode != Local {
			t.Errorf("group %s: mode %q", g, mode)
		}
	}
	if len(DefaultPolicy()) != len(Groups) {
		t.Error("the default policy must name every group")
	}
}

func TestThePolicyFileIsChecked(t *testing.T) {
	if g, err := ParsePolicy([]byte(`{"version":1,"groups":{"destroy":"local"}}`)); err != nil || g[GroupDestroy] != Local || g[GroupSite] != Allow {
		t.Fatalf("%v %v", g, err)
	}
	for name, raw := range map[string]string{
		"version":       `{"version":2,"groups":{}}`,
		"unknown group": `{"version":1,"groups":{"everything":"allow"}}`,
		"unknown mode":  `{"version":1,"groups":{"site":"yes"}}`,
		"port opened":   `{"version":1,"groups":{"port":"approve"}}`,
		"self opened":   `{"version":1,"groups":{"self":"allow"}}`,
		"unknown field": `{"version":1,"groups":{},"trust_hub":true}`,
		"not json":      `allow`,
	} {
		if _, err := ParsePolicy([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	back, err := ParsePolicy(MarshalPolicy(DefaultPolicy()))
	if err != nil || len(back) != len(Groups) {
		t.Errorf("a written policy must read back: %v %v", back, err)
	}
}

type fleetEnv struct {
	s    *Server
	f    *fakeRunner
	log  *auditLog
	priv ed25519.PrivateKey
}

func newFleet(t *testing.T, groups map[string]string) *fleetEnv {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	tb, _ := json.Marshal(approval.TrustFile{Version: 1, Node: node, Keys: []approval.Key{{Role: approval.RoleOwner, Pub: base64.StdEncoding.EncodeToString(pub)}}})
	trust, err := approval.ParseTrust(tb)
	if err != nil {
		t.Fatal(err)
	}
	if groups == nil {
		groups = DefaultPolicy()
	}
	f, l := &fakeRunner{}, &auditLog{}
	s := &Server{Runner: f, Allow: AllowUIDs(webUID, agentUID), Timeout: 5 * time.Second, AgentUID: agentUID, Audit: l.add,
		Policy: func() (*Policy, error) { return &Policy{Groups: groups, Trust: trust}, nil }, Nonces: &approval.Nonces{}}
	return &fleetEnv{s: s, f: f, log: l, priv: priv}
}

func (e *fleetEnv) nonce(t *testing.T) string {
	t.Helper()
	resp := ask(t, e.s, agentUID, `{"op":"approval.nonce"}`)
	if !resp.OK || resp.Output == "" {
		t.Fatalf("nonce: %+v", resp)
	}
	return resp.Output
}

func (e *fleetEnv) signed(t *testing.T, inner, job, nonce string, priv ed25519.PrivateKey) string {
	t.Helper()
	a := approval.Approval{Key: approval.KeyID(priv.Public().(ed25519.PublicKey)), Nonce: nonce,
		Sig: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, approval.Message(node, nonce, job, []byte(inner))))}
	b, _ := json.Marshal(Request{Signed: &Signed{Request: []byte(inner), Job: job, Approval: a}})
	return string(b)
}

func TestTheWebPanelIsUnchangedAndCannotSpeakForTheFleet(t *testing.T) {
	e := newFleet(t, nil)
	if resp := ask(t, e.s, webUID, `{"op":"site.remove","site":"shop"}`); !resp.OK {
		t.Fatalf("the web panel must still do everything: %+v", resp)
	}
	for name, raw := range map[string]string{
		"nonce":  `{"op":"approval.nonce"}`,
		"ops":    `{"op":"fleet.ops"}`,
		"job":    `{"op":"site.list","job":"job-00000001"}`,
		"signed": e.signed(t, `{"op":"site.remove","site":"shop"}`, "job-00000001", "x", e.priv),
	} {
		if resp := ask(t, e.s, webUID, raw); resp.OK || resp.Error != "not allowed" {
			t.Errorf("%s: %+v", name, resp)
		}
	}
	if e.f.called() != 1 {
		t.Errorf("runner called %d times", e.f.called())
	}
}

func TestWithoutAFleetNothingChanges(t *testing.T) {
	f := &fakeRunner{}
	s := newServer(f) // AgentUID 0
	if resp := ask(t, s, 997, `{"op":"site.remove","site":"shop"}`); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if resp := ask(t, s, 997, `{"op":"approval.nonce"}`); resp.OK {
		t.Errorf("no fleet, no nonces: %+v", resp)
	}
}

func TestTheAgentDoesWhatThePolicyAllows(t *testing.T) {
	e := newFleet(t, nil)
	if resp := ask(t, e.s, agentUID, `{"op":"site.apply","site":"blog","job":"job-00000001"}`); !resp.OK {
		t.Fatalf("an allowed op: %+v", resp)
	}
	for name, raw := range map[string]string{
		"needs approval": `{"op":"site.remove","site":"shop"}`,
		"secret":         `{"op":"mail.boxpasswd","mail_address":"a@example.com","mail_password":"x"}`,
		"local port":     `{"op":"port.set","svc_key":"ssh","port":2222}`,
		"local self":     `{"op":"notify.off"}`,
		"uninstall":      `{"op":"panel.uninstall","uninstall_mode":"all","hostname":"x"}`,
		"audit note":     `{"op":"audit.note","event":"login.ok"}`,
	} {
		if resp := ask(t, e.s, agentUID, raw); resp.OK || resp.Error != "not allowed" {
			t.Errorf("%s: %+v", name, resp)
		}
	}
	if e.f.called() != 1 {
		t.Errorf("runner called %d times", e.f.called())
	}
	var job, denied bool
	for _, en := range e.log.e {
		if en.Op == "site.apply" && en.Job == "job-00000001" {
			job = true
		}
		if en.Op == "fleet.denied" {
			denied = true
		}
	}
	if !job || !denied {
		t.Errorf("the log must keep the job and the refusals: %+v", e.log.e)
	}
}

func TestAnApprovedRequestRunsOnceAndIsLoggedWithItsKey(t *testing.T) {
	e := newFleet(t, nil)
	inner := `{"op":"site.remove","site":"shop","purge":true}`
	raw := e.signed(t, inner, "job-00000042", e.nonce(t), e.priv)
	if resp := ask(t, e.s, agentUID, raw); !resp.OK {
		t.Fatalf("%+v", resp)
	}
	if resp := ask(t, e.s, agentUID, raw); resp.OK {
		t.Error("the same approval must not work twice")
	}
	if e.f.called() != 1 || !strings.Contains(strings.Join(e.f.calls[0], " "), "shop") {
		t.Fatalf("calls %v", e.f.calls)
	}
	want := approval.KeyID(e.priv.Public().(ed25519.PublicKey))
	found := false
	for _, en := range e.log.e {
		if en.Op == "site.remove" && en.Job == "job-00000042" && en.Key == want {
			found = true
		}
	}
	if !found {
		t.Errorf("log %+v", e.log.e)
	}
}

func TestAnApprovalIsRefusedWhenTheHubTampersWithIt(t *testing.T) {
	e := newFleet(t, nil)
	_, stranger, _ := ed25519.GenerateKey(rand.Reader)
	inner := `{"op":"site.remove","site":"shop"}`
	cases := map[string]func() string{
		"no nonce": func() string { return e.signed(t, inner, "job-00000001", "made-up", e.priv) },
		"stranger": func() string { return e.signed(t, inner, "job-00000001", e.nonce(t), stranger) },
		"swapped request": func() string {
			raw := e.signed(t, inner, "job-00000001", e.nonce(t), e.priv)
			var r Request
			_ = json.Unmarshal([]byte(raw), &r)
			r.Signed.Request = []byte(`{"op":"site.remove","site":"blog"}`)
			b, _ := json.Marshal(r)
			return string(b)
		},
		"swapped job": func() string {
			raw := e.signed(t, inner, "job-00000001", e.nonce(t), e.priv)
			var r Request
			_ = json.Unmarshal([]byte(raw), &r)
			r.Signed.Job = "job-00000002"
			b, _ := json.Marshal(r)
			return string(b)
		},
		"op beside": func() string {
			raw := e.signed(t, inner, "job-00000001", e.nonce(t), e.priv)
			out := strings.Replace(raw, `"op":""`, `"op":"site.list"`, 1)
			if out == raw {
				t.Fatal("the outer request has no op field to fill")
			}
			return out
		},
		"nested": func() string {
			n := e.nonce(t)
			nested := e.signed(t, inner, "job-00000001", n, e.priv)
			return e.signed(t, nested, "job-00000001", e.nonce(t), e.priv)
		},
		"other job inside": func() string {
			return e.signed(t, `{"op":"site.remove","site":"shop","job":"job-00000009"}`, "job-00000001", e.nonce(t), e.priv)
		},
		"still local": func() string {
			return e.signed(t, `{"op":"panel.uninstall","uninstall_mode":"all","hostname":"x"}`, "job-00000001", e.nonce(t), e.priv)
		},
	}
	for name, mk := range cases {
		if resp := ask(t, e.s, agentUID, mk()); resp.OK || resp.Error != "not allowed" {
			t.Errorf("%s: %+v", name, resp)
		}
	}
	if e.f.called() != 0 {
		t.Errorf("runner called %d times", e.f.called())
	}
}

func TestAPolicyThatCannotBeReadStopsTheAgent(t *testing.T) {
	e := newFleet(t, nil)
	e.s.Policy = func() (*Policy, error) { return nil, errExit }
	if resp := ask(t, e.s, agentUID, `{"op":"site.list"}`); resp.OK {
		t.Errorf("%+v", resp)
	}
}

func TestTheAgentLearnsWhatThisMachineAllows(t *testing.T) {
	e := newFleet(t, nil)
	resp := ask(t, e.s, agentUID, `{"op":"fleet.ops"}`)
	var ops []OpInfo
	if !resp.OK || json.Unmarshal([]byte(resp.Output), &ops) != nil || len(ops) != len(writes)+len(reads) {
		t.Fatalf("%+v", resp)
	}
	modes := map[string]string{}
	for _, o := range ops {
		modes[o.Op] = o.Mode
	}
	if modes["site.set"] != Allow || modes["site.remove"] != Approve || modes["port.set"] != Local || modes["panel.uninstall"] != Local {
		t.Errorf("%v", modes)
	}
}

func TestTheAgentLooksUpAJobInTheLog(t *testing.T) {
	r := Request{Op: "audit.list", Job: "job-00000042"}
	got, err := r.Argv()
	if err != nil || !strings.HasSuffix(strings.Join(got, " "), "-job=job-00000042") {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := (Request{Op: "audit.list", Job: "-x"}).Argv(); err == nil {
		t.Error("a bad job id must be refused")
	}
	if err := audit.ValidJob("job 1"); err == nil {
		t.Error("a job id with a space must be refused")
	}
}

func TestNewPanelTunnelSettingsStayLocal(t *testing.T) {
	groups := DefaultPolicy()
	groups[GroupOpen] = Allow
	e := newFleet(t, groups)
	for _, raw := range []string{
		`{"op":"panel.proxyhost","domain":"panel.example.com"}`,
		`{"op":"panel.tunnelip","enable":true}`,
		`{"op":"panel.ssl","domain":"panel.example.com","cf_token":"abcdefghijklmnopqrstuvwxyz0123456789ABCD"}`,
	} {
		if resp := ask(t, e.s, agentUID, raw); resp.OK || resp.Error != "not allowed" {
			t.Fatalf("Fleet agent may not change local tunnel settings: %+v", resp)
		}
		if resp := ask(t, e.s, webUID, raw); !resp.OK {
			t.Fatalf("local web panel could not change tunnel settings: %+v", resp)
		}
	}
	if resp := ask(t, e.s, agentUID, `{"op":"panel.ssl","domain":"panel.example.com"}`); !resp.OK {
		t.Fatalf("existing HTTP-01 operation changed: %+v", resp)
	}
}
