package fleet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"mpn/internal/ctl"
)

// Hub serves the agents: their enrollment and their WebSocket. It runs on a port of its own with TLS terminated here, so the identity
// of a machine always comes from the handshake and never from a header a proxy passed on.
type Hub struct {
	Store *HubStore
	CA    *CA
	Now   func() time.Time
	Log   *log.Logger
	// Silence is how long a connection may stay quiet before the hub drops it: three heartbeats and a margin when 0.
	Silence time.Duration
	// settleEvery is how often a connected machine is asked about jobs that are still unknown; 30 s when 0.
	settleEvery time.Duration

	mu    sync.Mutex
	conns map[string]*agentConn // by machine
}

type agentConn struct {
	settling atomic.Bool  // a settle of this connection is running
	settleAt atomic.Int64 // when the last one began, unix seconds
	node     string
	ws       *websocket.Conn
	mu       sync.Mutex // one writer at a time
	waiting  map[string]chan Envelope
}

func (h *Hub) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

func (h *Hub) logf(format string, a ...any) {
	if h.Log != nil {
		h.Log.Printf(format, a...)
	}
}

// Handler routes the two endpoints of the agents.
func (h *Hub) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /fleet/v1/enroll", h.enroll)
	mux.HandleFunc("GET /fleet/v1/connect", h.connect)
	return mux
}

// EnrollRequest is what a joining machine sends: the secret of its join code, its id, and its certificate request.
type EnrollRequest struct {
	Secret string `json:"secret"`
	Node   string `json:"node"`
	CSR    string `json:"csr"`
}

// EnrollResponse carries the machine's certificate and the authority that issued it.
type EnrollResponse struct {
	Cert string `json:"cert"`
	CA   string `json:"ca"`
}

func (h *Hub) enroll(w http.ResponseWriter, r *http.Request) {
	var req EnrollRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, 16<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || !ValidNode(req.Node) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	// The secret is used up before the request is looked at further: a second try with the same code fails whatever it carries.
	if err := h.Store.ConsumeEnrollment(req.Secret, req.Node, h.now()); err != nil {
		h.logf("enroll %s refused: %v", req.Node, err)
		http.Error(w, ErrEnrollment.Error(), http.StatusForbidden)
		return
	}
	certPEM, cert, err := h.CA.Issue([]byte(req.CSR), req.Node)
	if err != nil {
		h.logf("enroll %s: bad request for a certificate: %v", req.Node, err)
		http.Error(w, "the certificate request is not valid", http.StatusBadRequest)
		return
	}
	if err := h.Store.AddCert(Serial(cert), req.Node, cert.NotAfter); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	// The owner added this machine (over SSH, with an approval) or made the code; it is active at once.
	if err := h.Store.SetNodeState(req.Node, "active", h.now()); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.logf("enroll %s: certificate %s until %s", req.Node, Serial(cert), cert.NotAfter.Format(time.DateOnly))
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(EnrollResponse{Cert: string(certPEM), CA: string(pemOf("CERTIFICATE", h.CA.Cert.Raw))})
}

func (h *Hub) connect(w http.ResponseWriter, r *http.Request) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		http.Error(w, "a machine certificate is needed", http.StatusUnauthorized)
		return
	}
	// The handshake verified the chain and the revocation (CA.ServerTLS); the machine is the one the certificate names.
	node, err := NodeOf(r.TLS.PeerCertificates[0])
	if err != nil {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if n, err := h.Store.GetNode(node); err != nil || n.State != "active" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true}) // not a browser: no Origin to check
	if err != nil {
		return
	}
	ws.SetReadLimit(MaxFrame)
	ctx := r.Context()
	_, b, err := ws.Read(ctx)
	if err != nil {
		ws.Close(websocket.StatusProtocolError, "hello expected")
		return
	}
	hello, err := Unmarshal(b)
	if err != nil || hello.Type != TypeHello || !knows(hello.Hello.Protocol, ProtocolVersion) {
		ws.Close(websocket.StatusProtocolError, fmt.Sprintf("this hub speaks protocol %d", ProtocolVersion))
		return
	}
	ops, _ := json.Marshal(hello.Hello.Ops)
	_ = h.Store.Seen(node, hello.Hello.Version, hello.Hello.OS, string(ops), h.now())
	c := &agentConn{node: node, ws: ws, waiting: map[string]chan Envelope{}}
	h.mu.Lock()
	if h.conns == nil {
		h.conns = map[string]*agentConn{}
	}
	if old := h.conns[node]; old != nil {
		old.ws.Close(websocket.StatusPolicyViolation, "replaced by a newer connection")
	}
	h.conns[node] = c
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		if h.conns[node] == c {
			delete(h.conns, node)
		}
		h.mu.Unlock()
		c.failAll()
	}()
	if err := c.send(ctx, Envelope{Type: TypeWelcome, ID: NewID(), Reply: hello.ID}); err != nil {
		return
	}
	h.logf("connected: %s (mpn %s, %s)", node, hello.Hello.Version, hello.Hello.OS)
	go h.settle(ctx, c)
	for {
		// Three heartbeats missed and the machine counts as gone: its jobs still waiting become unknown, and it connects again.
		rctx, cancel := context.WithTimeout(ctx, h.silence())
		_, b, err := ws.Read(rctx)
		cancel()
		if err != nil {
			h.logf("disconnected: %s: %v", node, err)
			return
		}
		e, err := Unmarshal(b)
		if err != nil {
			ws.Close(websocket.StatusProtocolError, "bad message")
			return
		}
		if e.Type == TypeMetrics {
			if err := h.Store.AddMetrics(node, e.Metrics, h.now()); err != nil {
				h.logf("metrics of %s: %v", node, err)
			}
			continue
		}
		if e.Type == TypePing {
			// mpn fleet hub revoke runs in another process and only changes the database; each heartbeat reads the state again, so a
			// machine revoked while connected is cut off within one heartbeat.
			if n, err := h.Store.GetNode(node); err != nil || n.State != "active" {
				h.logf("disconnected: %s: revoked", node)
				ws.Close(websocket.StatusPolicyViolation, "this machine was revoked")
				return
			}
			_ = c.send(ctx, Envelope{Type: TypePong, ID: NewID(), Reply: e.ID})
			_ = h.Store.Seen(node, hello.Hello.Version, hello.Hello.OS, string(ops), h.now())
			// A job that was still running when the agent came back ends later; ask again now and then, not only when it connected.
			if h.now().Unix()-c.settleAt.Load() >= int64(h.settleInterval().Seconds()) && !c.settling.Load() {
				if ids, err := h.Store.UnknownJobs(node); err == nil && len(ids) > 0 {
					go h.settle(ctx, c)
				}
			}
			continue
		}
		c.deliver(e)
	}
}

func (h *Hub) settleInterval() time.Duration {
	if h.settleEvery > 0 {
		return h.settleEvery
	}
	return 30 * time.Second
}

func (h *Hub) silence() time.Duration {
	if h.Silence > 0 {
		return h.Silence
	}
	return 3*15*time.Second + 5*time.Second
}

// settle asks a machine that just connected what became of its jobs the hub could not see finish. The agent answers from its
// journal; a job it never got, or that is still open there, stays unknown and is never sent again by itself.
func (h *Hub) settle(ctx context.Context, c *agentConn) {
	if !c.settling.CompareAndSwap(false, true) {
		return
	}
	defer c.settling.Store(false)
	c.settleAt.Store(h.now().Unix())
	jobs, err := h.Store.UnknownJobs(c.node)
	if err != nil {
		h.logf("settle %s: %v", c.node, err)
		return
	}
	for _, job := range jobs {
		id := NewID()
		ch := c.expect(id)
		if err := c.send(ctx, Envelope{Type: TypeQuery, ID: id, Job: job}); err != nil {
			c.forget(id)
			return
		}
		select {
		case e, ok := <-ch:
			if ok && e.Type == TypeStatus && (e.State == JobSucceeded || e.State == JobFailed) {
				h.move(job, e.State, clip(resultText(e.Result)), h.now())
				h.logf("job %s settled: %s", job, e.State)
			}
		case <-time.After(30 * time.Second):
		case <-ctx.Done():
			c.forget(id)
			return
		}
		c.forget(id)
	}
}

func resultText(r *ctl.Response) string {
	if r == nil {
		return ""
	}
	if r.OK {
		return r.Output
	}
	return r.Error
}

// Read asks a machine for one read of its root helper and waits for the answer. It is not a job: nothing is recorded, and it may be
// asked again. Writes are refused here; the agent and the root helper refuse them too.
func (h *Hub) Read(ctx context.Context, node string, req ctl.Request) (ctl.Response, error) {
	if !ctl.Known(req.Op) || ctl.IsWrite(req.Op) || req.Signed != nil || req.Job != "" {
		return ctl.Response{}, errors.New("only a read can be asked this way")
	}
	c, err := h.conn(node)
	if err != nil {
		return ctl.Response{}, err
	}
	id := NewID()
	ch := c.expect(id)
	defer c.forget(id)
	if err := c.send(ctx, Envelope{Type: TypeRead, ID: id, Req: &req}); err != nil {
		return ctl.Response{}, err
	}
	select {
	case e, ok := <-ch:
		switch {
		case !ok:
			return ctl.Response{}, errors.New("the machine went away")
		case e.Type == TypeResult && e.Result != nil:
			return *e.Result, nil
		default:
			return ctl.Response{}, fmt.Errorf("the machine refused: %s", e.Error)
		}
	case <-ctx.Done():
		return ctl.Response{}, ctx.Err()
	}
}

func knows(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (c *agentConn) send(ctx context.Context, e Envelope) error {
	b, err := Marshal(e)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return c.ws.Write(ctx, websocket.MessageText, b)
}

func (c *agentConn) expect(id string) chan Envelope {
	ch := make(chan Envelope, 4)
	c.mu.Lock()
	c.waiting[id] = ch
	c.mu.Unlock()
	return ch
}

func (c *agentConn) forget(id string) {
	c.mu.Lock()
	delete(c.waiting, id)
	c.mu.Unlock()
}

func (c *agentConn) deliver(e Envelope) {
	c.mu.Lock()
	ch := c.waiting[e.Reply]
	c.mu.Unlock()
	if ch != nil {
		select {
		case ch <- e:
		default:
		}
	}
}

func (c *agentConn) failAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, ch := range c.waiting {
		close(ch)
		delete(c.waiting, id)
	}
}

func (h *Hub) conn(node string) (*agentConn, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.conns[node]
	if c == nil {
		return nil, errors.New("the machine is not connected")
	}
	return c, nil
}

// Online says whether a machine has a connection now.
func (h *Hub) Online(node string) bool { _, err := h.conn(node); return err == nil }

// ErrNoAnswer is a request that was sent and not answered; its job is unknown, not failed.
var ErrNoAnswer = errors.New("the machine did not answer; the job is unknown and will be looked up")

// Nonce asks a machine for a nonce, which a person then signs together with the request.
func (h *Hub) Nonce(ctx context.Context, node string) (string, error) {
	c, err := h.conn(node)
	if err != nil {
		return "", err
	}
	id := NewID()
	ch := c.expect(id)
	defer c.forget(id)
	if err := c.send(ctx, Envelope{Type: TypeNonce, ID: id}); err != nil {
		return "", err
	}
	select {
	case e, ok := <-ch:
		if !ok || e.Type != TypeNonceAns || e.Nonce == "" {
			return "", fmt.Errorf("no nonce: %s", e.Error)
		}
		return e.Nonce, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Run sends one job and waits for its answer. The job is recorded first; its state follows what the machine says. The request is
// kept in the database only with its secrets taken out.
func (h *Hub) Run(ctx context.Context, node string, req *ctl.Request, signed *ctl.Signed, ttl time.Duration) (Job, error) {
	return h.RunWithID(ctx, node, NewID(), req, signed, ttl)
}

// RunWithID is Run for a caller that wants to tell somebody the id of the job before it ends. The id must be new: a job of that id
// that exists already makes this fail before anything is sent. A signed request has the id it was signed for, and id is ignored.
func (h *Hub) RunWithID(ctx context.Context, node, id string, req *ctl.Request, signed *ctl.Signed, ttl time.Duration) (Job, error) {
	job := Job{ID: id, Node: node}
	if signed != nil {
		job.ID = signed.Job
		var inner ctl.Request
		if err := json.Unmarshal(signed.Request, &inner); err != nil {
			return Job{}, errors.New("the signed request is not valid")
		}
		job.Op, job.Request, job.SignedBy = inner.Op, Redact(inner), signed.Approval.Key
	} else {
		job.Op, job.Request = req.Op, Redact(*req)
	}
	if err := h.Store.AddJob(job, h.now()); err != nil {
		return Job{}, err
	}
	c, err := h.conn(node)
	if err == nil {
		if n, serr := h.Store.GetNode(node); serr != nil || n.State != "active" {
			err = errors.New("the machine was revoked")
		}
	}
	if err != nil {
		h.move(job.ID, JobExpired, err.Error(), h.now())
		return h.Store.GetJob(job.ID)
	}
	ch := c.expect(job.ID)
	defer c.forget(job.ID)
	env := Envelope{Type: TypeRequest, ID: job.ID, Job: job.ID, TTLms: ttl.Milliseconds(), Req: req, Signed: signed}
	if err := c.send(ctx, env); err != nil {
		h.move(job.ID, JobExpired, err.Error(), h.now())
		return h.Store.GetJob(job.ID)
	}
	h.move(job.ID, JobDispatched, "", h.now())
	for {
		select {
		case e, ok := <-ch:
			if !ok {
				h.move(job.ID, JobUnknown, "", h.now())
				j, _ := h.Store.GetJob(job.ID)
				return j, ErrNoAnswer
			}
			switch e.Type {
			case TypeAccepted:
				h.move(job.ID, JobAccepted, "", h.now())
			case TypeResult:
				state, out := JobFailed, ""
				if e.Result != nil {
					out = e.Result.Error
					if e.Result.OK {
						state, out = JobSucceeded, e.Result.Output
					}
				}
				if e.Error != "" { // refused before it ran: by the policy, an approval, or a check
					state, out = JobRejected, e.Error
				}
				h.move(job.ID, state, clip(out), h.now())
				return h.Store.GetJob(job.ID)
			case TypeError:
				h.move(job.ID, JobRejected, clip(e.Error), h.now())
				return h.Store.GetJob(job.ID)
			case TypeStatus: // the machine has the job in its journal already: it says what became of it and does not run it again
				if e.State == JobSucceeded || e.State == JobFailed {
					h.move(job.ID, JobAccepted, "", h.now())
					h.move(job.ID, e.State, clip(resultText(e.Result)), h.now())
					return h.Store.GetJob(job.ID)
				}
				h.move(job.ID, JobUnknown, "", h.now())
				j, _ := h.Store.GetJob(job.ID)
				return j, ErrNoAnswer
			}
		case <-ctx.Done():
			h.move(job.ID, JobUnknown, "", h.now())
			j, _ := h.Store.GetJob(job.ID)
			return j, ErrNoAnswer
		}
	}
}

// move changes the state of a job and says in the log when it could not; the state the hub shows is then the one before.
func (h *Hub) move(id, to, result string, now time.Time) {
	if err := h.Store.MoveJob(id, to, result, now); err != nil {
		h.logf("job %s: %v", id, err)
	}
}

func clip(s string) string {
	if len(s) > 64<<10 {
		return s[:64<<10] + "\n[output cut]"
	}
	return s
}

// Redact is a request with every field that can carry a secret emptied, for the record of a job. It keeps the fields the activity
// log keeps (ctl.Request.AuditDetail), which were chosen as safe to write down.
func Redact(r ctl.Request) string {
	b, _ := json.Marshal(struct {
		Op     string `json:"op"`
		Site   string `json:"site,omitempty"`
		Detail string `json:"detail,omitempty"`
	}{r.Op, r.Site, r.AuditDetail()})
	return string(b)
}
