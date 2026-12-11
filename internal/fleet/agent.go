package fleet

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"mpn/internal/ctl"
	"mpn/internal/monitor"
)

// Agent keeps the connection of this machine to its hub and hands the hub's requests to the root helper. It runs as its own account;
// the root helper decides what it may do (internal/ctl/fleet.go).
type Agent struct {
	HubURL  string
	Pin     string
	Cert    tls.Certificate
	Journal *Journal
	// Call sends one request to the root helper (ctl.Call on the socket).
	Call    func(ctl.Request) (ctl.Response, error)
	Version string
	Log     *log.Logger

	Heartbeat time.Duration // 15 s when 0
	// Mon, when set, is the collector of this machine; its samples go to the hub every MetricsEvery (60 s when 0).
	Mon          *monitor.Collector
	MetricsEvery time.Duration

	sentUpTo atomic.Int64 // the time of the newest sample the hub has; kept across reconnects, so a lost batch is sent again
}

func (a *Agent) logf(format string, v ...any) {
	if a.Log != nil {
		a.Log.Printf(format, v...)
	}
}

// Run connects, and connects again after a failure, with a growing wait and some randomness so a hub that comes back is not met by
// every machine at once. It returns only when ctx ends.
func (a *Agent) Run(ctx context.Context) error {
	if err := a.Reconcile(); err != nil {
		a.logf("journal: %v", err)
	}
	wait := time.Second
	for {
		started := time.Now()
		err := a.session(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if time.Since(started) > time.Minute {
			wait = time.Second
		}
		a.logf("hub: %v; trying again in %s", err, wait.Round(time.Second))
		select {
		case <-time.After(wait + time.Duration(rand.Int64N(int64(wait/2)+1))):
		case <-ctx.Done():
			return ctx.Err()
		}
		wait = min(wait*2, 5*time.Minute)
	}
}

func (a *Agent) client() *http.Client {
	return &http.Client{Timeout: 0, Transport: &http.Transport{Proxy: nil, TLSClientConfig: ClientTLS(a.Pin, &a.Cert), TLSHandshakeTimeout: 10 * time.Second}}
}

func (a *Agent) session(ctx context.Context) error {
	url := "wss" + strings.TrimPrefix(a.HubURL, "https") + "/fleet/v1/connect"
	dctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	ws, _, err := websocket.Dial(dctx, url, &websocket.DialOptions{HTTPClient: a.client()})
	cancel()
	if err != nil {
		return err
	}
	defer ws.CloseNow()
	ws.SetReadLimit(MaxFrame)

	var mu sync.Mutex
	send := func(e Envelope) error {
		b, err := Marshal(e)
		if err != nil {
			return err
		}
		mu.Lock()
		defer mu.Unlock()
		wctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		return ws.Write(wctx, websocket.MessageText, b)
	}
	if err := send(Envelope{Type: TypeHello, ID: NewID(), Hello: a.hello()}); err != nil {
		return err
	}
	_, b, err := ws.Read(ctx)
	if err != nil {
		return err
	}
	if w, err := Unmarshal(b); err != nil || w.Type != TypeWelcome {
		return errors.New("the hub did not welcome this machine")
	}
	a.logf("hub: connected to %s", a.HubURL)

	sctx, stop := context.WithCancel(ctx)
	defer stop()
	go a.beat(sctx, send, ws)
	if a.Mon != nil {
		go a.report(sctx, send)
	}
	for {
		_, b, err := ws.Read(sctx)
		if err != nil {
			return err
		}
		e, err := Unmarshal(b)
		if err != nil {
			return fmt.Errorf("bad message from the hub: %w", err)
		}
		switch e.Type {
		case TypePong, TypeWelcome:
		case TypeNonce:
			resp, err := a.Call(ctl.Request{Op: "approval.nonce"})
			ans := Envelope{Type: TypeNonceAns, ID: NewID(), Reply: e.ID}
			if err != nil || !resp.OK {
				ans.Error = "no nonce"
			} else {
				ans.Nonce = resp.Output
			}
			_ = send(ans)
		case TypeRequest:
			go a.handle(e, send)
		case TypeRead:
			go a.read(e, send)
		case TypeQuery:
			if state, _ := a.Journal.Lookup(e.Job); state == JobUnknown {
				a.reconcileJob(e.Job)
			}
			state, res := a.Journal.Lookup(e.Job)
			_ = send(Envelope{Type: TypeStatus, ID: NewID(), Reply: e.ID, Job: e.Job, State: state, Result: res})
		default:
			_ = send(Envelope{Type: TypeError, ID: NewID(), Reply: e.ID, Error: "unexpected message"})
		}
	}
}

func (a *Agent) beat(ctx context.Context, send func(Envelope) error, ws *websocket.Conn) {
	every := a.Heartbeat
	if every == 0 {
		every = 15 * time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			if err := send(Envelope{Type: TypePing, ID: NewID()}); err != nil {
				ws.Close(websocket.StatusGoingAway, "heartbeat failed")
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// report sends the samples the hub does not have yet, once at the start of a session and then every MetricsEvery. A batch that was
// not sent is sent again with the next one: sentUpTo moves only when the write succeeded.
func (a *Agent) report(ctx context.Context, send func(Envelope) error) {
	every := a.MetricsEvery
	if every == 0 {
		every = time.Minute
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		samples := a.Mon.Since(time.Unix(a.sentUpTo.Load()+1, 0))
		if len(samples) > MaxBatch {
			samples = samples[len(samples)-MaxBatch:]
		}
		m := &Metrics{Samples: samples, Machine: a.Mon.Machine(), UptimeSec: int64(a.Mon.Uptime().Seconds())}
		for _, d := range a.Mon.Disks() {
			if len(m.Disks) < 64 {
				m.Disks = append(m.Disks, DiskUse{Mount: d.Mount, UsedGB: d.UsedGB, TotalGB: d.TotalGB})
			}
		}
		if err := send(Envelope{Type: TypeMetrics, ID: NewID(), Metrics: m}); err == nil && len(samples) > 0 {
			a.sentUpTo.Store(samples[len(samples)-1].T)
		}
		select {
		case <-t.C:
		case <-ctx.Done():
			return
		}
	}
}

// read answers a read of the hub. It is not in the journal: it changes nothing, so asking twice does no harm. It is checked again
// here, and the root helper checks it a third time against the policy.
func (a *Agent) read(e Envelope, send func(Envelope) error) {
	if e.Req == nil || ctl.IsWrite(e.Req.Op) || e.Req.Signed != nil || e.Req.Job != "" {
		_ = send(Envelope{Type: TypeError, ID: NewID(), Reply: e.ID, Error: "a read must change nothing"})
		return
	}
	resp, err := a.Call(*e.Req)
	if err != nil {
		_ = send(Envelope{Type: TypeError, ID: NewID(), Reply: e.ID, Error: "the root helper did not answer"})
		return
	}
	if len(resp.Output) > MaxFrame-8<<10 {
		resp = ctl.Response{Error: "the answer is too large to send"}
	}
	_ = send(Envelope{Type: TypeResult, ID: NewID(), Reply: e.ID, Result: &resp})
}

func (a *Agent) hello() *Hello {
	h := &Hello{Protocol: []int{ProtocolVersion}, Version: a.Version, OS: osName(), Arch: runtime.GOARCH}
	if resp, err := a.Call(ctl.Request{Op: "fleet.ops"}); err == nil && resp.OK {
		_ = json.Unmarshal([]byte(resp.Output), &h.Ops)
	}
	return h
}

// handle runs one request. The job goes into the journal before the root helper is asked, so after a crash the agent knows it may
// have run; a job that is in the journal already is answered from there and never run twice.
func (a *Agent) handle(e Envelope, send func(Envelope) error) {
	arrived := time.Now()
	if state, res := a.Journal.Lookup(e.Job); state != "" {
		if res != nil {
			_ = send(Envelope{Type: TypeResult, ID: NewID(), Reply: e.ID, Job: e.Job, Result: res})
		} else {
			_ = send(Envelope{Type: TypeStatus, ID: NewID(), Reply: e.ID, Job: e.Job, State: state})
		}
		return
	}
	if e.TTLms > 0 && time.Since(arrived) > time.Duration(e.TTLms)*time.Millisecond {
		_ = send(Envelope{Type: TypeError, ID: NewID(), Reply: e.ID, Job: e.Job, Error: "expired"})
		return
	}
	op := ""
	if e.Req != nil {
		op = e.Req.Op
	}
	if err := a.Journal.Start(e.Job, op); err != nil {
		_ = send(Envelope{Type: TypeError, ID: NewID(), Reply: e.ID, Job: e.Job, Error: "the journal cannot be written"})
		return
	}
	_ = send(Envelope{Type: TypeAccepted, ID: NewID(), Reply: e.ID, Job: e.Job})
	var req ctl.Request
	if e.Signed != nil {
		req = ctl.Request{Signed: e.Signed}
	} else {
		req = *e.Req
		req.Job = e.Job
	}
	resp, err := a.Call(req)
	if err != nil { // the helper was not reached, or did not answer: it may have run
		a.logf("job %s: %v", e.Job, err)
		return
	}
	_ = a.Journal.Finish(e.Job, resp)
	ans := Envelope{Type: TypeResult, ID: NewID(), Reply: e.ID, Job: e.Job, Result: &resp}
	if !resp.OK && resp.Error == "not allowed" {
		ans.Error = "refused by this machine"
	}
	_ = send(ans)
}

// Reconcile settles the jobs that were started and not finished, from the activity log of the machine.
func (a *Agent) Reconcile() error {
	for _, job := range a.Journal.Open() {
		a.reconcileJob(job)
	}
	return nil
}

// reconcileJob looks one open job up in the activity log of the machine and closes it there when the log has it. A job the helper was
// still running when the agent came back is in the log only once it ends, so this is asked again each time the hub asks about the job,
// not only at start.
func (a *Agent) reconcileJob(job string) {
	resp, err := a.Call(ctl.Request{Op: "audit.list", Job: job, Limit: 1})
	if err != nil || !resp.OK {
		return
	}
	var page struct {
		Entries []struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		} `json:"entries"`
	}
	if json.Unmarshal([]byte(resp.Output), &page) != nil || len(page.Entries) == 0 {
		return // not in the log: it may still be running, or never ran; it stays open and the hub sees it unknown
	}
	e := page.Entries[0]
	_ = a.Journal.Finish(job, ctl.Response{OK: e.OK, Error: e.Error})
}

func osName() string {
	b, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return runtime.GOOS
	}
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return runtime.GOOS
}

// Journal is what the agent remembers of its jobs, in a database of its own account.
type Journal struct{ db *sql.DB }

// OpenJournal opens the journal of the agent.
func OpenJournal(path string) (*Journal, error) {
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600); err == nil {
		f.Close()
	}
	// synchronous(FULL): a job counts as started only once that is on the disk.
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS journal (
    job         TEXT PRIMARY KEY,
    op          TEXT NOT NULL,
    state       TEXT NOT NULL CHECK (state IN ('started','done')),
    received_at INTEGER NOT NULL,
    finished_at INTEGER,
    result      TEXT NOT NULL DEFAULT ''
)`); err != nil {
		db.Close()
		return nil, err
	}
	return &Journal{db}, nil
}

func (j *Journal) Close() error { return j.db.Close() }

// Start records that a job is about to run. A job that is there already is an error: it must not run again.
func (j *Journal) Start(job, op string) error {
	_, err := j.db.Exec(`INSERT INTO journal (job, op, state, received_at) VALUES (?, ?, 'started', ?)`, job, op, time.Now().Unix())
	return err
}

// Finish records the answer of a job.
func (j *Journal) Finish(job string, r ctl.Response) error {
	b, _ := json.Marshal(r)
	_, err := j.db.Exec(`UPDATE journal SET state = 'done', finished_at = ?, result = ? WHERE job = ?`, time.Now().Unix(), string(b), job)
	return err
}

// Lookup says what the journal knows of a job: "" (never seen), "started" (may have run) or "done" with its answer.
func (j *Journal) Lookup(job string) (string, *ctl.Response) {
	var state, result string
	if err := j.db.QueryRow(`SELECT state, result FROM journal WHERE job = ?`, job).Scan(&state, &result); err != nil {
		return "", nil
	}
	if state != "done" {
		return JobUnknown, nil
	}
	var r ctl.Response
	if json.Unmarshal([]byte(result), &r) != nil {
		return JobUnknown, nil
	}
	if r.OK {
		return JobSucceeded, &r
	}
	return JobFailed, &r
}

// Open lists the jobs that were started and not finished.
func (j *Journal) Open() []string {
	rows, err := j.db.Query(`SELECT job FROM journal WHERE state = 'started'`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if rows.Scan(&s) == nil {
			out = append(out, s)
		}
	}
	return out
}
