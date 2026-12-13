package web

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"mpn/internal/benix"
	"mpn/internal/ctl"
	"mpn/internal/webauth"
)

type benixResult struct {
	ID       string
	Report   benix.Report
	Raw      string
	Expires  time.Time
	URL      string
	Busy     bool
	Running  bool
	RunError string
	Log      string
	Started  time.Time
}

type benixResults struct {
	mu      sync.Mutex
	pending map[string]benixResult
	running bool
}

func (b *benixResults) result(session string) (benixResult, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.pending[session]
	return r, ok && time.Now().Before(r.Expires)
}

func (b *benixResults) start(session string, result benixResult) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running {
		return false
	}
	if b.pending == nil {
		b.pending = make(map[string]benixResult)
	}
	now := time.Now()
	for key, r := range b.pending {
		if !now.Before(r.Expires) {
			delete(b.pending, key)
		}
	}
	if len(b.pending) >= 32 {
		oldest := session
		for key, r := range b.pending {
			if current, ok := b.pending[oldest]; !ok || r.Expires.Before(current.Expires) {
				oldest = key
			}
		}
		delete(b.pending, oldest)
	}
	b.pending[session] = result
	b.running = true
	return true
}

func (b *benixResults) appendLog(session, id, line string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.pending[session]
	if ok && r.ID == id && r.Running && len(r.Log)+len(line) < 32<<10 {
		r.Log += line + "\n"
		b.pending[session] = r
	}
}

func (b *benixResults) complete(session string, result benixResult) {
	b.mu.Lock()
	defer b.mu.Unlock()
	result.Log = b.pending[session].Log
	b.pending[session] = result
	b.running = false
}

func (b *benixResults) beginPublish(session, id string) (benixResult, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.pending[session]
	if !ok || r.ID != id || r.Running || r.RunError != "" || r.Busy || r.URL != "" || !time.Now().Before(r.Expires) {
		return benixResult{}, false
	}
	r.Busy = true
	b.pending[session] = r
	return r, true
}

func (b *benixResults) endPublish(session, id, url string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if r, ok := b.pending[session]; ok && r.ID == id {
		r.URL, r.Busy = url, false
		b.pending[session] = r
	}
}

func (s *Server) benixPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	var sites []siteRow
	err := s.listText(T, ctl.Request{Op: "site.list"}, &sites)
	sites = slices.DeleteFunc(sites, func(row siteRow) bool {
		return row.Kind != "go" || row.App != "benix"
	})
	v := view{Page: "benix", Sites: sites, Error: err, BenixVersion: benix.Version}
	if result, ok := s.benixResults.result(ss.CSRF); ok {
		v.BenixResult = &result
		v.BenixTargets = slices.DeleteFunc(slices.Clone(sites), func(row siteRow) bool { return !row.TLS })
	}
	w.Header().Set("Cache-Control", "no-store")
	s.show(w, http.StatusOK, ss, v)
}

func (s *Server) benixProgress(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	w.Header().Set("Cache-Control", "no-store")
	result, ok := s.benixResults.result(ss.CSRF)
	if !ok || result.ID != r.URL.Query().Get("id") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		Log     string `json:"log"`
		Running bool   `json:"running"`
		Elapsed int64  `json:"elapsed"`
	}{result.Log, result.Running, int64(time.Since(result.Started) / time.Second)})
}

func (s *Server) benixRun(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	now := time.Now()
	result := benixResult{ID: rand.Text(), Started: now, Expires: now.Add(30 * time.Minute), Running: true}
	if !s.benixResults.start(ss.CSRF, result) {
		s.refuseTo(w, ss, "/benix", T("benix.run"), T("benix.running"))
		return
	}
	request := ctl.Request{Op: "benix.run", Actor: s.clientAddr(r)}
	go func() {
		var answer ctl.Response
		var err error
		if s.CallBenixProgress != nil {
			id := result.ID
			answer, err = s.CallBenixProgress(request, func(line string) {
				s.benixResults.appendLog(ss.CSRF, id, line)
			})
		} else {
			answer, err = s.askText(T, request)
		}
		switch {
		case err != nil:
			result.RunError = T("err.helper", err.Error())
		case !answer.OK:
			result.RunError = plainErrorText(T, answer.Error)
		default:
			result.Report, err = benix.Parse([]byte(answer.Output))
			if err != nil {
				result.RunError = err.Error()
			} else {
				result.Raw = answer.Output
			}
		}
		result.Running = false
		result.Expires = time.Now().Add(30 * time.Minute)
		s.benixResults.complete(ss.CSRF, result)
	}()
	http.Redirect(w, r, "/benix#benchmark", http.StatusSeeOther)
}

func (s *Server) benixPublish(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	result, ok := s.benixResults.beginPublish(ss.CSRF, r.PostFormValue("result"))
	if !ok {
		s.refuseTo(w, ss, "/benix", T("benix.publish"), T("benix.expired"))
		return
	}
	res := s.runText(r, T, T("benix.publish"), ctl.Request{
		Op: "benix.publish", Site: r.PostFormValue("site"), BenixReport: result.Raw,
	})
	url := ""
	if res.OK {
		url = strings.TrimSpace(res.Output)
	}
	s.benixResults.endPublish(ss.CSRF, result.ID, url)
	if !res.OK {
		res.Back = "/benix"
		s.finish(w, r, res)
		return
	}
	http.Redirect(w, r, "/benix#benchmark", http.StatusSeeOther)
}

type benixSequential struct {
	Label  string
	Values []string
}

type benixDiskBlock struct {
	Label  string
	Values []string
}

func (r benixResult) diskValues(names ...string) []string {
	values := make([]string, len(names))
	for i, name := range names {
		values[i] = "—"
		for _, metric := range r.Report.Metrics {
			if metric.Group == "disk" && metric.Name == name {
				values[i] = benixValue(metric)
				break
			}
		}
	}
	return values
}

func (r benixResult) Sequential() []benixSequential {
	rows := make([]benixSequential, 0, 2)
	for _, direction := range []string{"write", "read"} {
		name := "Sequential " + direction
		rows = append(rows, benixSequential{"benix.seq." + direction, r.diskValues(name+" average", name+" run 1", name+" run 2", name+" run 3")})
	}
	return rows
}

func (r benixResult) DiskBlocks() []benixDiskBlock {
	var rows []benixDiskBlock
	for _, block := range []string{"4 KiB", "64 KiB", "512 KiB", "1024 KiB"} {
		label := block
		if block == "1024 KiB" {
			label = "1 MiB"
		}
		rows = append(rows, benixDiskBlock{label, r.diskValues(block+" read IOPS", block+" write IOPS", block+" read bandwidth", block+" write bandwidth")})
	}
	return rows
}

func (r benixResult) DiskLatency() string { return r.diskValues("I/O latency")[0] }

type benixDisplayMetric struct{ Group, Name, Value, Method string }

func (r benixResult) OtherMetrics() []benixDisplayMetric {
	var rows []benixDisplayMetric
	for _, m := range r.Report.Metrics {
		if m.Group == "disk" && m.Error == "" && m.Name != "Random read IOPS" && m.Name != "Sequential write" && m.Name != "Sequential read" {
			continue
		}
		rows = append(rows, benixDisplayMetric{m.Group, m.Name, benixValue(m), m.Method})
	}
	return rows
}

func benixValue(m benix.Metric) string {
	if m.Error != "" {
		return m.Error
	}
	if m.Unit == "B/s" {
		return fmt.Sprintf("%.2f MB/s", m.Value/1e6)
	}
	return fmt.Sprintf("%.2f %s", m.Value, m.Unit)
}

type benixNetworkRow struct{ Server, Location, Download, Upload, Latency, Method, Error string }

func (r benixResult) NetworkRows() []benixNetworkRow {
	rate := func(value *float64) string {
		if value == nil {
			return "—"
		}
		return fmt.Sprintf("%.2f Mbps", *value*8/1e6)
	}
	var rows []benixNetworkRow
	for _, point := range r.Report.Network {
		latency := "—"
		if point.Latency != nil {
			latency = fmt.Sprintf("%.2f ms", *point.Latency)
		}
		rows = append(rows, benixNetworkRow{point.Server, point.Location, rate(point.Download), rate(point.Upload), latency, point.Method, point.Error})
	}
	return rows
}
