package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"mpn/internal/ctl"
	"mpn/internal/localdns"
	"mpn/internal/webauth"
)

type localDNSView struct {
	CanCheckSync bool
	localdns.State
	Zone         *localdns.Zone
	Edit         *localdns.Record
	Record       *localdns.Record
	RecordSerial uint32
	Add          bool
	Index        int
	AgentsPage   bool
	SyncChecked  bool
	SyncMatches  bool
}

func (s *Server) localDNS(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	w.Header().Set("Cache-Control", "no-store")
	d := &localDNSView{AgentsPage: r.URL.Query().Get("view") == "agents"}
	checkSync := false
	v := view{Page: "local-dns", LocalDNS: d}
	zone := r.URL.Query().Get("zone")
	if !localdns.ValidZoneName(zone) {
		zone = ""
	}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, T("dns.local.invalid"), http.StatusBadRequest)
			return
		}
		action := r.PostForm.Get("action")
		zone = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(r.PostForm.Get("zone"))), ".")
		if action == "agent-enroll" {
			s.downloadDNSEnrollment(w, r)
			return
		}
		checkSync = action == "check-sync"
		if !checkSync {
			req := ctl.Request{Op: "localdns." + action}
			switch action {
			case "enable", "disable":
			case "create", "settings", "delete-zone", "add", "edit", "delete":
				c := &localdns.Change{Action: action}
				c.Zone.Name = zone
				if action == "create" || action == "settings" {
					c.Zone.NS = strings.TrimSpace(r.PostForm.Get("ns"))
					c.Zone.SecondaryNS = strings.TrimSpace(r.PostForm.Get("secondary_ns"))
					c.Zone.Primary = strings.TrimSpace(r.PostForm.Get("primary"))
					c.Zone.Secondary = strings.TrimSpace(r.PostForm.Get("secondary"))
				}
				if action == "create" {
					for _, server := range []struct{ name, address string }{
						{c.Zone.NS, r.PostForm.Get("ns_address")},
						{c.Zone.SecondaryNS, r.PostForm.Get("secondary_address")},
					} {
						if ip := strings.TrimSpace(server.address); ip != "" {
							kind := "A"
							if strings.Contains(ip, ":") {
								kind = "AAAA"
							}
							c.Zone.Records = append(c.Zone.Records, localdns.Record{
								Name: strings.TrimSuffix(server.name, ".") + ".", Type: kind, Value: ip, TTL: 3600,
							})
						}
					}
				} else {
					serial, err := strconv.ParseUint(r.PostForm.Get("serial"), 10, 32)
					if err != nil {
						http.Error(w, T("dns.local.invalid"), http.StatusBadRequest)
						return
					}
					c.Serial = uint32(serial)
				}
				if action == "add" || action == "edit" {
					ttl, err := strconv.ParseUint(r.PostForm.Get("ttl"), 10, 32)
					if err != nil {
						http.Error(w, T("dns.local.invalid"), http.StatusBadRequest)
						return
					}
					c.Record = localdns.Record{Name: r.PostForm.Get("name"), Type: r.PostForm.Get("type"), Value: r.PostForm.Get("value"), TTL: uint32(ttl)}
					d.Record = &c.Record
					d.RecordSerial = c.Serial
					d.Add = action == "add"
				}
				if action == "edit" || action == "delete" {
					index, err := strconv.Atoi(r.PostForm.Get("index"))
					if err != nil || index < 0 {
						http.Error(w, T("dns.local.invalid"), http.StatusBadRequest)
						return
					}
					c.Index = index
					if action == "edit" {
						d.Edit, d.Index = &c.Record, index
					}
				}
				req.Op, req.DNSChange = "localdns.change", c
			default:
				http.Error(w, T("dns.local.invalid"), http.StatusBadRequest)
				return
			}
			res := s.runText(r, T, "Local DNS", req)
			if res.OK {
				target := "/dns/local"
				if zone != "" && action != "delete-zone" {
					target += "?zone=" + url.QueryEscape(zone)
				}
				http.Redirect(w, r, target, http.StatusSeeOther)
				return
			}
			v.Error = res.Error
			if res.Output != "" {
				v.Error += " " + res.Output
			}
		}
	}
	selected := zone
	if !localdns.ValidZoneName(selected) {
		selected = ""
	}
	if statusError := s.listText(T, ctl.Request{Op: "localdns.status", Name: selected}, &d.State); statusError != "" && v.Error == "" {
		v.Error = statusError
	}
	for i := range d.Zones {
		if d.Zones[i].Name == zone {
			d.Zone = &d.Zones[i]
			break
		}
	}
	if d.Zone != nil && r.Method == http.MethodGet {
		index, err := strconv.Atoi(r.URL.Query().Get("edit"))
		if err == nil && index >= 0 && index < len(d.Zone.Records) {
			d.Edit, d.Index = &d.Zone.Records[index], index
			d.Record = d.Edit
			d.RecordSerial = d.Zone.Serial
		}
	}
	d.CanCheckSync = d.Zone != nil && d.Zone.Primary == "" && slices.Contains(d.Agents, d.Zone.Secondary)
	if checkSync && d.CanCheckSync {
		d.SyncChecked = true
		serial, err := localdns.SecondarySerial(r.Context(), d.Zone.Secondary, d.Zone.Name)
		d.SyncMatches = err == nil && serial == d.Zone.Serial
	}
	s.show(w, http.StatusOK, ss, v)
}

func (s *Server) downloadDNSEnrollment(w http.ResponseWriter, r *http.Request) {
	T := translatorForWriter(w)
	req := ctl.Request{
		Op: "localdns.agent-enroll", Actor: s.clientAddr(r),
		DNSPrimary:   strings.TrimSpace(r.PostForm.Get("primary")),
		DNSSecondary: strings.TrimSpace(r.PostForm.Get("secondary")),
	}
	if _, err := req.Argv(); err != nil {
		http.Error(w, T("dns.local.invalid"), http.StatusBadRequest)
		return
	}
	resp, err := s.askText(T, req)
	var enrollment localdns.Enrollment
	if err != nil || !resp.OK || json.Unmarshal([]byte(resp.Output), &enrollment) != nil || enrollment.Validate() != nil {
		http.Error(w, T("dns.local.enrollerror"), http.StatusBadGateway)
		return
	}
	data, err := json.MarshalIndent(enrollment, "", "  ")
	if err != nil {
		http.Error(w, T("dns.local.enrollerror"), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="mpn-dns-enrollment.json"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}
