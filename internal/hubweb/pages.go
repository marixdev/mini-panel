package hubweb

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"

	"mpn/internal/approval"
	"mpn/internal/ctl"
	"mpn/internal/fleet"
	"mpn/internal/webauth"
)

func when(unix int64) string {
	if unix <= 0 {
		return "never"
	}
	return time.Unix(unix, 0).Format("2006-01-02 15:04:05")
}

func (s *Server) ago(unix int64) string {
	if unix <= 0 {
		return "never"
	}
	d := s.Now().Sub(time.Unix(unix, 0)).Round(time.Second)
	if d < 0 {
		d = 0
	}
	return d.String() + " ago"
}

func short(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

type nodeRow struct {
	fleet.Node
	Online bool
}

func (s *Server) servers(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	nodes, err := s.Hub.Store.Nodes()
	if err != nil {
		s.logf("hub page: %v", err)
		http.Error(w, "the list could not be read", http.StatusInternalServerError)
		return
	}
	rows := make([]nodeRow, 0, len(nodes))
	for _, n := range nodes {
		rows = append(rows, nodeRow{Node: n, Online: n.State == "active" && s.Hub.Online(n.ID)})
	}
	s.render(w, http.StatusOK, "servers", s.view(ss, "Servers", rows))
}

type jobRow struct {
	fleet.Job
	NodeLabel string
}

func (s *Server) jobs(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	list, err := s.Hub.Store.Jobs("", 100)
	if err != nil {
		http.Error(w, "the list could not be read", http.StatusInternalServerError)
		return
	}
	labels := map[string]string{}
	if nodes, err := s.Hub.Store.Nodes(); err == nil {
		for _, n := range nodes {
			labels[n.ID] = n.Label
		}
	}
	rows := make([]jobRow, 0, len(list))
	for _, j := range list {
		rows = append(rows, jobRow{Job: j, NodeLabel: labels[j.Node]})
	}
	s.render(w, http.StatusOK, "jobs", s.view(ss, "Jobs", rows))
}

// An action is what the page offers to run: a typed form for one operation. The page offers no free command and no free operation
// name; the machine decides again by its own policy.
type action struct {
	Op    string
	Label string
	Site  bool // needs the name of a site
	Purge bool // site.remove: also delete the files and the account
	Keep  bool // backup.prune: how many to keep
}

var actions = []action{
	{Op: "site.apply", Label: "Apply the configuration of a site", Site: true},
	{Op: "backup.create", Label: "Back up a site", Site: true},
	{Op: "backup.prune", Label: "Keep only the newest backups of a site", Site: true, Keep: true},
	{Op: "site.remove", Label: "Remove a site", Site: true, Purge: true},
}

var reads = map[string]bool{"site.list": true, "backup.list": true, "services.status": true, "db.list": true}

type opChoice struct {
	action
	Mode string // allow, approve or local on this machine
}

type nodePageData struct {
	Node    fleet.Node
	Online  bool
	Info    fleet.MachineInfo
	Last    string
	Actions []opChoice
	Jobs    []fleet.Job
	Sealed  bool // the hub has the sealed key: a request that needs an approval can be signed here
}

func (s *Server) node(w http.ResponseWriter, r *http.Request) (fleet.Node, bool) {
	id := r.PathValue("node")
	if approval.ValidNode(id) != nil {
		http.NotFound(w, r)
		return fleet.Node{}, false
	}
	n, err := s.Hub.Store.GetNode(id)
	if err != nil || n.State == "pending" {
		http.NotFound(w, r)
		return fleet.Node{}, false
	}
	return n, true
}

func (s *Server) nodePage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	d := nodePageData{Node: n, Online: n.State == "active" && s.Hub.Online(n.ID)}
	d.Info, _ = s.Hub.Store.Info(n.ID)
	now := s.Now()
	if m, err := s.Hub.Store.Metrics(n.ID, now.Add(-time.Hour), now, now); err == nil && len(m) > 0 {
		x := m[len(m)-1]
		d.Last = fmt.Sprintf("CPU %.0f%%, memory %.0f MB, load %.2f", x.CPU, x.MemMB, x.Load)
	}
	known, _ := s.Hub.Store.NodeOps(n.ID)
	mode := map[string]string{}
	for _, o := range known {
		mode[o.Op] = o.Mode
	}
	for _, a := range actions {
		m, has := mode[a.Op]
		if !has || m == ctl.Local || m == "" {
			continue // the machine does not know the operation, or keeps it for its own panel
		}
		d.Actions = append(d.Actions, opChoice{action: a, Mode: m})
	}
	d.Jobs, _ = s.Hub.Store.Jobs(n.ID, 20)
	if sealed, err := s.Hub.Store.SealedOwnerKey(); err == nil && sealed != "" {
		d.Sealed = true
	}
	s.render(w, http.StatusOK, "node", s.view(ss, n.Label, d))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// read asks the machine for one of a fixed set of reads. Nothing is recorded: it is not a job.
func (s *Server) read(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	op := r.URL.Query().Get("op")
	if !reads[op] {
		fail(w, http.StatusBadRequest, "that read is not offered")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	resp, err := s.Hub.Read(ctx, n.ID, ctl.Request{Op: op})
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// build makes the request of an action from the form and checks it as the machine will (Argv).
func build(r *http.Request) (ctl.Request, error) {
	var a *action
	op := r.PostFormValue("op")
	for i := range actions {
		if actions[i].Op == op {
			a = &actions[i]
		}
	}
	if a == nil {
		return ctl.Request{}, errors.New("that operation is not offered")
	}
	req := ctl.Request{Op: a.Op}
	if a.Site {
		req.Site = r.PostFormValue("site")
	}
	if a.Purge {
		req.Purge = r.PostFormValue("purge") == "1"
	}
	if a.Keep {
		k, err := strconv.Atoi(r.PostFormValue("keep"))
		if err != nil {
			return ctl.Request{}, errors.New("how many backups to keep must be a number")
		}
		req.Keep = k
	}
	if _, err := req.Argv(); err != nil {
		return ctl.Request{}, err
	}
	return req, nil
}

// runOp starts an operation. One that the machine allows on its own runs at once; one that needs an approval is prepared: the page
// gets the exact bytes to sign, a nonce from the machine and the sealed key, and nothing runs until /approve brings the signature.
func (s *Server) runOp(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	if n.State != "active" {
		fail(w, http.StatusConflict, "the machine was revoked")
		return
	}
	req, err := build(r)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	known, _ := s.Hub.Store.NodeOps(n.ID)
	mode := ""
	for _, o := range known {
		if o.Op == req.Op {
			mode = o.Mode
		}
	}
	job := fleet.NewID()
	switch mode {
	case ctl.Allow:
		s.start2(n.ID, job, &req, nil)
		writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
	case ctl.Approve:
		sealed, err := s.Hub.Store.SealedOwnerKey()
		if err != nil || sealed == "" {
			fail(w, http.StatusConflict, "the hub has no approval key; run mpn fleet hub keys")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		nonce, err := s.Hub.Nonce(ctx, n.ID)
		if err != nil {
			fail(w, http.StatusBadGateway, "the machine gave no nonce: "+err.Error())
			return
		}
		bytes, _ := json.Marshal(req)
		s.remember(job, pendingOp{node: n.ID, request: bytes, expires: s.Now().Add(4 * time.Minute)})
		writeJSON(w, http.StatusOK, map[string]any{
			"job": job, "node": n.ID, "label": n.Label, "nonce": nonce,
			"request": base64.StdEncoding.EncodeToString(bytes), "sealed": json.RawMessage(sealed),
		})
	default:
		fail(w, http.StatusForbidden, "this machine keeps that operation for its own panel")
	}
}

func (s *Server) remember(job string, p pendingOp) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	for k, x := range s.ops {
		if now.After(x.expires) {
			delete(s.ops, k)
		}
	}
	s.ops[job] = p
}

// take returns a prepared request once.
func (s *Server) take(job string) (pendingOp, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.ops[job]
	delete(s.ops, job)
	return p, ok && !s.Now().After(p.expires)
}

// start2 sends a job in the background: it goes on after the page that asked has been answered.
func (s *Server) start2(node, job string, req *ctl.Request, signed *ctl.Signed) {
	go func() {
		ctx, cancel := context.WithTimeout(bg(), fleet.MaxTTL)
		defer cancel()
		if _, err := s.Hub.RunWithID(ctx, node, job, req, signed, fleet.MaxTTL); err != nil {
			s.logf("hub job %s: %v", job, err)
		}
	}()
}

// approve takes the signature the browser made over the bytes this server prepared, and sends the job. The bytes are the ones kept
// here, never those of the request: the person signed what the page showed, and a changed request would not verify on the machine.
func (s *Server) approve(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	var body struct {
		Job   string `json:"job"`
		Key   string `json:"key"`
		Nonce string `json:"nonce"`
		Sig   string `json:"sig"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, "the approval is not valid")
		return
	}
	p, ok := s.take(body.Job)
	if !ok || p.node != n.ID {
		fail(w, http.StatusConflict, "the request is gone; prepare it again")
		return
	}
	signed := &ctl.Signed{Request: p.request, Job: body.Job, Approval: approval.Approval{Key: body.Key, Nonce: body.Nonce, Sig: body.Sig}}
	s.start2(n.ID, body.Job, nil, signed)
	writeJSON(w, http.StatusAccepted, map[string]any{"job": body.Job})
}

type jobData struct {
	Job   fleet.Job
	Node  fleet.Node
	Final bool
}

// jobOf finds a job of this machine. A job of another machine is not found here, whatever its id.
func (s *Server) jobOf(w http.ResponseWriter, r *http.Request) (fleet.Job, fleet.Node, bool) {
	n, ok := s.node(w, r)
	if !ok {
		return fleet.Job{}, n, false
	}
	j, err := s.Hub.Store.GetJob(r.PathValue("job"))
	if err != nil || j.Node != n.ID {
		if errors.Is(err, sql.ErrNoRows) || err == nil {
			return fleet.Job{}, n, false
		}
	}
	return j, n, err == nil && j.Node == n.ID
}

func (s *Server) jobPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	j, n, ok := s.jobOf(w, r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	s.render(w, http.StatusOK, "job", s.view(ss, "Job "+short(j.ID), jobData{Job: j, Node: n, Final: fleet.Final(j.State)}))
}

func (s *Server) jobState(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	n, ok := s.node(w, r)
	if !ok {
		return
	}
	j, err := s.Hub.Store.GetJob(r.PathValue("job"))
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusOK, map[string]any{"state": "pending", "final": false}) // not recorded yet: it is being sent
		return
	}
	if err != nil || j.Node != n.ID {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": j.State, "final": fleet.Final(j.State), "result": j.Result, "signed_by": j.SignedBy})
}

// sortNodes keeps the list stable for the tests.
func sortNodes(n []fleet.Node) { sort.Slice(n, func(i, j int) bool { return n[i].Label < n[j].Label }) }
