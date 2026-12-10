package fleet

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"mpn/internal/approval"
	"mpn/internal/ctl"
)

func pubB64(t *testing.T) (string, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	return base64.StdEncoding.EncodeToString(pub), priv
}

func TestAJoinCodeReadsBackAndRefusesWhatIsWrong(t *testing.T) {
	k, _ := pubB64(t)
	c := JoinCode{URL: "https://hub.example.com:2620", Pin: strings.Repeat("a", 64), Secret: strings.Repeat("s", 43), Node: NewID(), Keys: []string{k}}
	got, err := ReadCode(c.Encode())
	if err != nil || got.Node != c.Node || got.Keys[0] != k {
		t.Fatalf("%+v %v", got, err)
	}
	if got, err := ReadCode(" " + c.Encode()[:20] + "\n " + c.Encode()[20:]); err != nil || got.Node != c.Node {
		t.Error("a code broken over lines must still read")
	}
	bad := map[string]JoinCode{
		"http":       {URL: "http://hub", Pin: c.Pin, Secret: c.Secret, Node: c.Node, Keys: c.Keys},
		"path":       {URL: "https://hub/x", Pin: c.Pin, Secret: c.Secret, Node: c.Node, Keys: c.Keys},
		"pin":        {URL: c.URL, Pin: "xyz", Secret: c.Secret, Node: c.Node, Keys: c.Keys},
		"secret":     {URL: c.URL, Pin: c.Pin, Secret: "short", Node: c.Node, Keys: c.Keys},
		"node":       {URL: c.URL, Pin: c.Pin, Secret: c.Secret, Node: "../x", Keys: c.Keys},
		"no key":     {URL: c.URL, Pin: c.Pin, Secret: c.Secret, Node: c.Node},
		"three keys": {URL: c.URL, Pin: c.Pin, Secret: c.Secret, Node: c.Node, Keys: []string{k, k, k}},
		"short key":  {URL: c.URL, Pin: c.Pin, Secret: c.Secret, Node: c.Node, Keys: []string{"AAAA"}},
	}
	for name, b := range bad {
		if _, err := ReadCode(b.Encode()); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := ReadCode("mpn1." + c.Encode()[5:]); err == nil {
		t.Error("a pairing code of the alerts must not be taken for a join code")
	}
}

func TestTheHubNeedsTwoGigabytes(t *testing.T) {
	for kib, ok := range map[int]bool{1_000_000: false, 1_843_199: false, 1_843_200: true, 1_950_000: true, 4_000_000: true} {
		err := CheckHubMemory(strings.NewReader("MemFree: 1\nMemTotal:  " + itoa(kib) + " kB\n"))
		if (err == nil) != ok {
			t.Errorf("%d KiB: %v", kib, err)
		}
	}
	if CheckHubMemory(strings.NewReader("nothing")) == nil {
		t.Error("a meminfo without MemTotal must be an error")
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestJobStatesMoveOnlyForward(t *testing.T) {
	ok := [][2]string{{JobQueued, JobDispatched}, {JobDispatched, JobAccepted}, {JobAccepted, JobSucceeded}, {JobAccepted, JobUnknown}, {JobUnknown, JobFailed}, {JobDispatched, JobRejected}}
	for _, m := range ok {
		if err := Move(m[0], m[1]); err != nil {
			t.Errorf("%v: %v", m, err)
		}
	}
	bad := [][2]string{{JobSucceeded, JobFailed}, {JobAccepted, JobCancelled}, {JobFailed, JobQueued}, {JobUnknown, JobQueued}, {JobQueued, JobSucceeded}}
	for _, m := range bad {
		if Move(m[0], m[1]) == nil {
			t.Errorf("%v allowed", m)
		}
	}
	if Final(JobUnknown) || !Final(JobSucceeded) || !Final(JobRejected) {
		t.Error("unknown can still be settled; succeeded and rejected cannot change")
	}
}

func TestEnvelopesAreChecked(t *testing.T) {
	id := NewID()
	good := Envelope{Type: TypeRequest, ID: id, Job: id, Req: &ctl.Request{Op: "site.list"}}
	b, err := Marshal(good)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Unmarshal(b); err != nil {
		t.Fatal(err)
	}
	for name, e := range map[string]Envelope{
		"no job":        {Type: TypeRequest, ID: id, Req: &ctl.Request{Op: "site.list"}},
		"both":          {Type: TypeRequest, ID: id, Job: id, Req: &ctl.Request{Op: "site.list"}, Signed: &ctl.Signed{Job: id}},
		"neither":       {Type: TypeRequest, ID: id, Job: id},
		"signed in req": {Type: TypeRequest, ID: id, Job: id, Req: &ctl.Request{Signed: &ctl.Signed{}}},
		"other job":     {Type: TypeRequest, ID: id, Job: id, Req: &ctl.Request{Op: "site.list", Job: NewID()}},
		"signed job":    {Type: TypeRequest, ID: id, Job: id, Signed: &ctl.Signed{Job: NewID()}},
		"bad id":        {Type: TypePing, ID: "x"},
		"bad type":      {Type: "shell", ID: id},
		"long ttl":      {Type: TypePing, ID: id, TTLms: int64(time.Hour / time.Millisecond)},
		"hello no body": {Type: TypeHello, ID: id},
	} {
		b, _ := Marshal(e)
		if _, err := Unmarshal(b); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := Unmarshal([]byte(`{"v":1,"type":"ping","id":"` + id + `","argv":["sh"]}`)); err == nil {
		t.Error("an unknown field must be refused")
	}
	if _, err := Unmarshal([]byte(`{"v":2,"type":"ping","id":"` + id + `"}`)); err == nil {
		t.Error("another protocol version must be refused")
	}
}

func TestASealedKeyOpensOnlyWithItsPassphrase(t *testing.T) {
	p := MinParamsForTest()
	k, pub, err := approval.NewSealedKey([]byte("correct horse battery"), p)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(k)
	k2, _ := approval.ParseSealedKey(b)
	priv, err := k2.Open([]byte("correct horse battery"))
	if err != nil || !priv.Public().(ed25519.PublicKey).Equal(pub) {
		t.Fatalf("open: %v", err)
	}
	if _, err := k2.Open([]byte("wrong horse battery")); err != approval.ErrPassphrase {
		t.Errorf("wrong passphrase: %v", err)
	}
	tampered := k2
	other, _ := pubB64(t)
	tampered.Pub = other
	if _, err := tampered.Open([]byte("correct horse battery")); err == nil {
		t.Error("a key whose public half was swapped must not open")
	}
	weak := k2
	weak.Memory = 1024
	if _, err := weak.Open([]byte("correct horse battery")); err == nil {
		t.Error("a key with a cost below the floor must be refused")
	}
	if _, _, err := approval.NewSealedKey([]byte("short"), p); err == nil {
		t.Error("a short passphrase must be refused")
	}
	pubR, text, err := approval.NewRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}
	privR, err := approval.ReadRecoveryKey(text)
	if err != nil || !privR.Public().(ed25519.PublicKey).Equal(pubR) {
		t.Errorf("recovery key: %v", err)
	}
}

func MinParamsForTest() approval.KDFParams { return approval.MinParams() }

// ---- the hub and an agent, end to end ----

// fakeRoot is the root helper of a machine as the agent sees it: it answers fleet.ops, hands out nonces, and records what ran.
type fakeRoot struct {
	mu     sync.Mutex
	ran    []ctl.Request
	nonces approval.Nonces
	trust  *approval.Trust
}

func (f *fakeRoot) call(r ctl.Request) (ctl.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.Op {
	case "fleet.ops":
		b, _ := json.Marshal(ctl.Ops(nil))
		return ctl.Response{OK: true, Output: string(b)}, nil
	case "approval.nonce":
		n, _ := f.nonces.New()
		return ctl.Response{OK: true, Output: n}, nil
	case "audit.list":
		return ctl.Response{OK: true, Output: `{"entries":[]}`}, nil
	}
	if r.Signed != nil {
		if !f.nonces.Take(r.Signed.Approval.Nonce) {
			return ctl.Response{Error: "not allowed"}, nil
		}
		if _, err := f.trust.Verify(r.Signed.Approval, r.Signed.Job, r.Signed.Request); err != nil {
			return ctl.Response{Error: "not allowed"}, nil
		}
		var inner ctl.Request
		_ = json.Unmarshal(r.Signed.Request, &inner)
		f.ran = append(f.ran, inner)
		return ctl.Response{OK: true, Output: "ran " + inner.Op}, nil
	}
	f.ran = append(f.ran, r)
	return ctl.Response{OK: true, Output: "ran " + r.Op}, nil
}

type world struct {
	hub     *Hub
	srv     *httptest.Server
	url     string
	pin     string
	ownerPv ed25519.PrivateKey
	ownerPb string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	dir := t.TempDir()
	st, err := OpenHubStore(filepath.Join(dir, "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ca, _, _, err := NewCA(NewID())
	if err != nil {
		t.Fatal(err)
	}
	cp, kp, _ := NewServerCert([]string{"localhost"})
	sc, _ := tls.X509KeyPair(cp, kp)
	h := &Hub{Store: st, CA: ca}
	srv := httptest.NewUnstartedServer(h.Handler())
	srv.TLS = ca.ServerTLS(sc, st.Revoked)
	srv.StartTLS()
	t.Cleanup(srv.Close)
	leaf, _ := ParseCert(cp)
	pb, pv := pubB64(t)
	return &world{hub: h, srv: srv, url: srv.URL, pin: PinOf(leaf), ownerPv: pv, ownerPb: pb}
}

// join does what mpn fleet join does, without touching the machine: enroll with a code, and return the agent's certificate.
func (w *world) join(t *testing.T, label string) (JoinCode, tls.Certificate) {
	t.Helper()
	node, secret, err := w.hub.Store.NewEnrollment(label, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	code := JoinCode{URL: w.url, Pin: w.pin, Secret: secret, Node: node, Keys: []string{w.ownerPb}}
	cert, status := w.enroll(t, code, node)
	if status != http.StatusOK {
		t.Fatalf("enroll: %d", status)
	}
	return code, cert
}

func (w *world) enroll(t *testing.T, code JoinCode, asNode string) (tls.Certificate, int) {
	t.Helper()
	keyPEM, csr, err := NewNodeKey(asNode)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(EnrollRequest{Secret: code.Secret, Node: code.Node, CSR: string(csr)})
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: ClientTLS(code.Pin, nil)}}
	resp, err := c.Post(code.URL+"/fleet/v1/enroll", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return tls.Certificate{}, resp.StatusCode
	}
	var er EnrollResponse
	raw, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(raw, &er)
	cert, err := tls.X509KeyPair([]byte(er.Cert), keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	return cert, http.StatusOK
}

func (w *world) startAgent(t *testing.T, code JoinCode, cert tls.Certificate) (*fakeRoot, context.CancelFunc) {
	t.Helper()
	tb, _ := json.Marshal(approval.TrustFile{Version: 1, Node: code.Node, Keys: []approval.Key{{Role: approval.RoleOwner, Pub: w.ownerPb}}})
	trust, err := approval.ParseTrust(tb)
	if err != nil {
		t.Fatal(err)
	}
	root := &fakeRoot{trust: trust}
	j, err := OpenJournal(filepath.Join(t.TempDir(), "agent.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { j.Close() })
	a := &Agent{HubURL: code.URL, Pin: code.Pin, Cert: cert, Journal: j, Call: root.call, Version: "test", Heartbeat: time.Second}
	ctx, cancel := context.WithCancel(context.Background())
	go a.Run(ctx)
	t.Cleanup(cancel)
	deadline := time.Now().Add(5 * time.Second)
	for !w.hub.Online(code.Node) {
		if time.Now().After(deadline) {
			t.Fatal("the agent did not connect")
		}
		time.Sleep(20 * time.Millisecond)
	}
	return root, cancel
}

func TestTwoMachinesJoinAndRunJobs(t *testing.T) {
	w := newWorld(t)
	codeA, certA := w.join(t, "server-a")
	codeB, certB := w.join(t, "server-b")
	rootA, _ := w.startAgent(t, codeA, certA)
	rootB, _ := w.startAgent(t, codeB, certB)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	job, err := w.hub.Run(ctx, codeA.Node, &ctl.Request{Op: "site.list"}, nil, time.Minute)
	if err != nil || job.State != JobSucceeded || job.Result != "ran site.list" {
		t.Fatalf("%+v %v", job, err)
	}
	if len(rootA.ran) != 1 || len(rootB.ran) != 0 {
		t.Errorf("the job must run on A only: A=%v B=%v", rootA.ran, rootB.ran)
	}

	// A signed job: the hub asks B for a nonce, a person signs, the machine checks.
	nonce, err := w.hub.Nonce(ctx, codeB.Node)
	if err != nil {
		t.Fatal(err)
	}
	inner := []byte(`{"op":"site.remove","site":"shop"}`)
	jobID := NewID()
	signed := &ctl.Signed{Request: inner, Job: jobID, Approval: approval.Sign(w.ownerPv, codeB.Node, nonce, jobID, inner)}
	job, err = w.hub.Run(ctx, codeB.Node, nil, signed, time.Minute)
	if err != nil || job.State != JobSucceeded || job.SignedBy == "" {
		t.Fatalf("%+v %v", job, err)
	}
	if !strings.Contains(job.Request, "site.remove") || job.SignedBy != approval.KeyID(w.ownerPv.Public().(ed25519.PublicKey)) {
		t.Errorf("record %q signed by %q", job.Request, job.SignedBy)
	}

	// The same signature for A is refused: it was made for B.
	nonceA, _ := w.hub.Nonce(ctx, codeA.Node)
	jobID2 := NewID()
	wrong := &ctl.Signed{Request: inner, Job: jobID2, Approval: approval.Sign(w.ownerPv, codeB.Node, nonceA, jobID2, inner)}
	job, _ = w.hub.Run(ctx, codeA.Node, nil, wrong, time.Minute)
	if job.State != JobRejected {
		t.Errorf("a signature made for another machine must be rejected, got %s (%s)", job.State, job.Result)
	}

	// The record of a job keeps no secret.
	job, err = w.hub.Run(ctx, codeA.Node, &ctl.Request{Op: "mail.boxpasswd", MailAddress: "a@example.com", MailPassword: "hunter2-secret"}, nil, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(job.Request, "hunter2") {
		t.Errorf("the record holds the password: %s", job.Request)
	}
	for _, r := range rootA.ran {
		if r.Op == "site.remove" {
			t.Error("A must not have removed a site")
		}
	}
}

func TestAJoinCodeWorksOnceAndOnlyForItsMachine(t *testing.T) {
	w := newWorld(t)
	node, secret, _ := w.hub.Store.NewEnrollment("server-c", time.Now())
	code := JoinCode{URL: w.url, Pin: w.pin, Secret: secret, Node: node, Keys: []string{w.ownerPb}}
	other := NewID()
	if _, st := w.enroll(t, code, other); st == http.StatusOK {
		t.Error("a request for another machine must be refused")
	}
	// The secret was used up by the failed try above (it is consumed before the request is checked), so the right request fails too.
	if _, st := w.enroll(t, code, node); st == http.StatusOK {
		t.Error("a used secret must not work again")
	}
	node2, secret2, _ := w.hub.Store.NewEnrollment("server-d", time.Now().Add(-EnrollValid-time.Second))
	if _, st := w.enroll(t, JoinCode{URL: w.url, Pin: w.pin, Secret: secret2, Node: node2, Keys: code.Keys}, node2); st == http.StatusOK {
		t.Error("an expired secret must be refused")
	}
	node3, secret3, _ := w.hub.Store.NewEnrollment("server-e", time.Now())
	c3 := JoinCode{URL: w.url, Pin: w.pin, Secret: secret3, Node: node3, Keys: code.Keys}
	if _, st := w.enroll(t, c3, node3); st != http.StatusOK {
		t.Fatal("a fresh code must work")
	}
	if _, st := w.enroll(t, c3, node3); st == http.StatusOK {
		t.Error("a code must work once")
	}
}

func TestAnAgentTrustsOnlyThePinnedHub(t *testing.T) {
	w := newWorld(t)
	node, secret, _ := w.hub.Store.NewEnrollment("server-f", time.Now())
	code := JoinCode{URL: w.url, Pin: strings.Repeat("0", 64), Secret: secret, Node: node, Keys: []string{w.ownerPb}}
	keyPEM, csr, _ := NewNodeKey(node)
	_ = keyPEM
	body, _ := json.Marshal(EnrollRequest{Secret: code.Secret, Node: code.Node, CSR: string(csr)})
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: ClientTLS(code.Pin, nil)}}
	if _, err := c.Post(code.URL+"/fleet/v1/enroll", "application/json", bytes.NewReader(body)); err == nil {
		t.Fatal("a hub with another key must be refused before anything is sent")
	}
	// The secret was not sent, so it still works with the right pin.
	code.Pin = w.pin
	if _, st := w.enroll(t, code, node); st != http.StatusOK {
		t.Error("the code must still work after a refused connection")
	}
}

func TestARevokedMachineCannotConnect(t *testing.T) {
	w := newWorld(t)
	code, cert := w.join(t, "server-g")
	_, stop := w.startAgent(t, code, cert)
	stop()
	time.Sleep(100 * time.Millisecond)
	if err := w.hub.Store.SetNodeState(code.Node, "revoked", time.Now()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cl := &http.Client{Transport: &http.Transport{TLSClientConfig: ClientTLS(code.Pin, &cert)}}
	_, _, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(code.URL, "https")+"/fleet/v1/connect", &websocket.DialOptions{HTTPClient: cl})
	if err == nil {
		t.Error("a revoked certificate must not connect")
	}
}

// mpn fleet hub revoke only writes the database; a machine connected at that moment must still be cut off and get no more jobs.
func TestRevokingCutsOffAConnectedMachine(t *testing.T) {
	w := newWorld(t)
	code, cert := w.join(t, "server-h")
	root, _ := w.startAgent(t, code, cert)
	if err := w.hub.Store.SetNodeState(code.Node, "revoked", time.Now()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	job, _ := w.hub.Run(ctx, code.Node, &ctl.Request{Op: "site.list"}, nil, time.Minute)
	if job.State != JobExpired || len(root.ran) != 0 {
		t.Errorf("a revoked machine must get no job: %s, ran %v", job.State, root.ran)
	}
	deadline := time.Now().Add(4 * time.Second) // the test agent beats every second
	for w.hub.Online(code.Node) {
		if time.Now().After(deadline) {
			t.Fatal("the connection of a revoked machine stays open")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestAConnectionWithoutACertificateIsRefused(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cl := &http.Client{Transport: &http.Transport{TLSClientConfig: ClientTLS(w.pin, nil)}}
	if _, _, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(w.url, "https")+"/fleet/v1/connect", &websocket.DialOptions{HTTPClient: cl}); err == nil {
		t.Error("no certificate, no connection")
	}
	// A certificate of another authority, for a machine this hub knows, is refused in the handshake.
	code, _ := w.join(t, "server-z")
	other, _, _, _ := NewCA(NewID())
	key, csr, _ := NewNodeKey(code.Node)
	cp, _, err := other.Issue(csr, code.Node)
	if err != nil {
		t.Fatal(err)
	}
	foreign, _ := tls.X509KeyPair(cp, key)
	cl2 := &http.Client{Transport: &http.Transport{TLSClientConfig: ClientTLS(w.pin, &foreign)}}
	if _, _, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(w.url, "https")+"/fleet/v1/connect", &websocket.DialOptions{HTTPClient: cl2}); err == nil {
		t.Error("a certificate of another hub must be refused")
	}
}

func TestAJobLostOnTheWayIsUnknownNotFailed(t *testing.T) {
	w := newWorld(t)
	code, cert := w.join(t, "server-h")
	root, stop := w.startAgent(t, code, cert)
	_ = root
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	stop()
	// The hub may still hold the connection a moment; a job sent now either expires (not connected) or becomes unknown.
	job, _ := w.hub.Run(ctx, code.Node, &ctl.Request{Op: "site.list"}, nil, time.Minute)
	if job.State != JobUnknown && job.State != JobExpired {
		t.Errorf("state %s", job.State)
	}
}

func TestTheJournalNeverRunsAJobTwice(t *testing.T) {
	j, err := OpenJournal(filepath.Join(t.TempDir(), "j.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Start("job-00000001", "site.list"); err != nil {
		t.Fatal(err)
	}
	if err := j.Start("job-00000001", "site.list"); err == nil {
		t.Error("a job must start once")
	}
	if s, _ := j.Lookup("job-00000001"); s != JobUnknown {
		t.Errorf("started: %s", s)
	}
	if len(j.Open()) != 1 {
		t.Error("an unfinished job must be open")
	}
	_ = j.Finish("job-00000001", ctl.Response{OK: false, Error: "exit 1"})
	if s, r := j.Lookup("job-00000001"); s != JobFailed || r == nil || r.Error != "exit 1" {
		t.Errorf("finished: %s %+v", s, r)
	}
	if len(j.Open()) != 0 {
		t.Error("a finished job is not open")
	}
}

func TestPreflightFactsAndChecks(t *testing.T) {
	f := parseFacts("uid=0\nos=ubuntu\nver=24.04\narch=x86_64\nmem=2000000\ndisk=9000000\nsystemd=1\n")
	if err := f.Check(); err != nil || !f.Root || f.MemKiB != 2000000 {
		t.Fatalf("%+v %v", f, err)
	}
	for name, out := range map[string]string{
		"no sudo":    "uid=1000\nos=ubuntu\nver=24.04\narch=x86_64\nsystemd=1\n",
		"old os":     "uid=0\nos=ubuntu\nver=20.04\narch=x86_64\nsystemd=1\n",
		"arm32":      "uid=0\nos=debian\nver=12\narch=armv7l\nsystemd=1\n",
		"no systemd": "uid=0\nos=debian\nver=12\narch=x86_64\n",
		"joined":     "uid=0\nos=debian\nver=12\narch=x86_64\nsystemd=1\njoined=1\n",
		"full disk":  "uid=0\nos=debian\nver=12\narch=x86_64\nsystemd=1\ndisk=1000\n",
	} {
		if parseFacts(out).Check() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if !supportedOS("almalinux", "9.6") || !supportedOS("rocky", "10.1") || supportedOS("fedora", "41") {
		t.Error("supported systems")
	}
}

func TestTheInstallScriptChecksWhatItDownloads(t *testing.T) {
	s, err := InstallScript(Release{Version: "1.2.3", Asset: "mpn_linux_amd64", SHA256: strings.Repeat("ab", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if sh, err := exec.LookPath("sh"); err == nil {
		for name, script := range map[string]string{"install": s, "preflight": preflightScript} {
			cmd := exec.Command(sh, "-n")
			cmd.Stdin = strings.NewReader(script)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%s is not valid shell: %v\n%s", name, err, out)
			}
		}
	}
	for _, want := range []string{"releases/download/v1.2.3/mpn_linux_amd64", strings.Repeat("ab", 32), `"$t/mpn" plan -engine none -apply`, "version)\" = 1.2.3"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, r := range []Release{
		{Version: "1.2.3; rm -rf /", Asset: "mpn_linux_amd64", SHA256: strings.Repeat("ab", 32)},
		{Version: "1.2.3", Asset: "../x", SHA256: strings.Repeat("ab", 32)},
		{Version: "1.2.3", Asset: "mpn_linux_amd64", SHA256: "$(id)"},
	} {
		if _, err := InstallScript(r); err == nil {
			t.Errorf("%+v accepted", r)
		}
	}
}

func TestTheLoginLimiterStopsAfterTwoFailures(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	l := &LoginLimiter{Now: func() time.Time { return now }}
	for i := 0; i < 2; i++ {
		if !l.Allow("203.0.113.5") {
			t.Fatal("allowed at first")
		}
		l.Failed("203.0.113.5")
	}
	if l.Allow("203.0.113.5") {
		t.Error("a third try within ten minutes must wait")
	}
	if !l.Allow("203.0.113.6") {
		t.Error("another server is not affected")
	}
	now = now.Add(loginWindow + time.Second)
	if !l.Allow("203.0.113.5") {
		t.Error("after ten minutes it may try again")
	}
}

func TestHostKeyMustBeConfirmedBeforeAnyPassword(t *testing.T) {
	_, err := Login(context.Background(), Target{Host: "127.0.0.1", User: "root", Password: "x"})
	if err == nil || !strings.Contains(err.Error(), "host key") {
		t.Errorf("%v", err)
	}
	for _, h := range []string{"", "a b", "x@y", "../../", strings.Repeat("a", 300)} {
		if _, err := (Target{Host: h}).addr(); err == nil {
			t.Errorf("%q accepted", h)
		}
	}
	if a, err := (Target{Host: "2001:db8::1", Port: 2222}).addr(); err != nil || a != "[2001:db8::1]:2222" {
		t.Errorf("%s %v", a, err)
	}
	if _, err := Login(context.Background(), Target{Host: "127.0.0.1", User: "root; id", Password: "x", HostKey: "SHA256:x"}); err == nil {
		t.Error("a bad user name must be refused")
	}
}
