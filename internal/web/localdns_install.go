package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/localdns"
	"mpn/internal/webauth"
)

var dnsInstallSlots = make(chan struct{}, 2)

type dnsInstallEvent struct {
	Step        string `json:"step,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	Failed      bool   `json:"failed,omitempty"`
}

func (s *Server) installDNSAgent(w http.ResponseWriter, r *http.Request, _ webauth.Session) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming is unavailable", http.StatusServiceUnavailable)
		return
	}
	target := localdns.AgentTarget{Address: strings.TrimSpace(r.PostFormValue("secondary")), User: strings.TrimSpace(r.PostFormValue("user"))}
	ip, err := netip.ParseAddr(target.Address)
	if err != nil || !target.Valid() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		http.Error(w, "Invalid SSH target", http.StatusBadRequest)
		return
	}
	target.Address = ip.Unmap().String()
	fingerprint, password := r.PostFormValue("fingerprint"), r.PostFormValue("password")
	mode := r.PostFormValue("mode")
	primary := strings.TrimSpace(r.PostFormValue("primary"))
	if (mode != "probe" && mode != "install") ||
		(mode == "install" && (!strings.HasPrefix(fingerprint, "SHA256:") || len(fingerprint) != 50 || password == "" || len(password) > 1024)) {
		http.Error(w, "Invalid installation request", http.StatusBadRequest)
		return
	}
	if primary != "" {
		addr, err := netip.ParseAddr(primary)
		if err != nil || addr.Zone() != "" || addr.IsUnspecified() || addr.IsMulticast() {
			http.Error(w, "Invalid primary server address", http.StatusBadRequest)
			return
		}
	}
	select {
	case dnsInstallSlots <- struct{}{}:
	default:
		http.Error(w, "DNS agent installer is busy", http.StatusTooManyRequests)
		return
	}

	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Minute)
	defer cancel()
	actor, T := s.clientAddr(r), translatorForWriter(w)
	events := make(chan dnsInstallEvent)
	go func() {
		defer func() { <-dnsInstallSlots; close(events) }()
		send := func(event dnsInstallEvent) bool {
			select {
			case events <- event:
				return true
			case <-ctx.Done():
				return false
			}
		}
		if mode == "probe" {
			fp, err := target.Fingerprint(ctx)
			send(dnsInstallEvent{Step: "probe", Fingerprint: fp, Failed: err != nil})
			return
		}
		step := "connect"
		if !send(dnsInstallEvent{Step: step}) {
			return
		}
		client, outboundIP, err := target.Open(ctx, fingerprint, password)
		if err != nil {
			send(dnsInstallEvent{Step: step, Failed: true})
			return
		}
		defer client.Close()
		if primary == "" {
			primary = outboundIP
		}
		step = "verify"
		if !send(dnsInstallEvent{Step: step}) {
			return
		}
		arch, err := localdns.AgentArchitecture(client)
		if err != nil {
			send(dnsInstallEvent{Step: step, Failed: true})
			return
		}
		step = "download"
		if !send(dnsInstallEvent{Step: step}) {
			return
		}
		binary, err := localdns.SignedAgent(ctx, arch)
		if err != nil {
			send(dnsInstallEvent{Step: step, Failed: true})
			return
		}
		step = "install"
		if !send(dnsInstallEvent{Step: step}) {
			return
		}
		if err := localdns.UploadAgent(client, binary); err != nil {
			send(dnsInstallEvent{Step: step, Failed: true})
			return
		}
		step = "join"
		if !send(dnsInstallEvent{Step: step}) {
			return
		}
		req := ctl.Request{Op: "localdns.agent-enroll", Actor: actor, DNSPrimary: primary, DNSSecondary: target.Address}
		resp, err := s.askText(T, req)
		var enrollment localdns.Enrollment
		if err != nil || !resp.OK || json.Unmarshal([]byte(resp.Output), &enrollment) != nil || enrollment.Validate() != nil ||
			localdns.JoinAgent(client, []byte(resp.Output)) != nil {
			send(dnsInstallEvent{Step: step, Failed: true})
			return
		}
		send(dnsInstallEvent{Step: "done"})
	}()
	ticker := time.NewTicker(8 * time.Second)
	defer ticker.Stop()
	encoder := json.NewEncoder(w)
	for {
		var event dnsInstallEvent
		select {
		case <-ctx.Done():
			return
		case next, open := <-events:
			if !open {
				return
			}
			event = next
		case <-ticker.C:
		}
		if err := encoder.Encode(event); err != nil {
			return
		}
		flusher.Flush()
	}
}
