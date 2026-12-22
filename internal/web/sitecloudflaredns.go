package web

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"mpn/internal/cfdns"
	"mpn/internal/ctl"
	"mpn/internal/webauth"
)

type siteCloudflareDNS struct {
	Configured bool
	Zone       cfdns.Zone
	Zones      []cfdns.Zone
	Records    []cfdns.Record
	Legacy     []siteRow
}

func (s *Server) dnsPages(mux routeMux) {
	install := s.auth(s.installDNSAgent)
	mux.HandleFunc("POST /dns/local/agent-install", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
		install(w, r)
	})
	mux.HandleFunc("GET /dns/local", s.auth(s.localDNS))
	mux.HandleFunc("POST /dns/local", s.auth(s.localDNS))
	mux.HandleFunc("GET /dns", s.auth(s.cloudflareDNS))
	write := s.auth(s.cloudflareDNS)
	mux.HandleFunc("POST /dns", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		write(w, r)
	})
	mux.HandleFunc("GET /sites/{name}/cloudflare-dns", s.auth(func(w http.ResponseWriter, r *http.Request, _ webauth.Session) {
		http.Redirect(w, r, "/dns", http.StatusSeeOther)
	}))
}

func (s *Server) cloudflareDNS(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	if s.Sessions.File == "" {
		http.Error(w, T("site.dns.error"), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	dir := filepath.Dir(s.Sessions.File)
	path := filepath.Join(dir, "cloudflare-dns.token")
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	result := &siteCloudflareDNS{}
	v := view{Page: "cloudflare-dns", CloudflareDNS: result}
	token, err := os.ReadFile(path)
	result.Configured = err == nil
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if !result.Configured && err == nil {
		var sites []siteRow
		if s.listText(T, ctl.Request{Op: "site.list"}, &sites) == "" {
			for _, row := range sites {
				if info, err := os.Stat(legacyDNSPath(dir, row)); err == nil && info.Mode().IsRegular() {
					result.Legacy = append(result.Legacy, row)
				}
			}
		}
	}
	if err == nil {
		err = loadGlobalDNS(ctx, r, path, string(token), result)
	}
	if err != nil {
		v.Error = T("site.dns.error")
	} else if r.Method == http.MethodPost {
		back := "/dns"
		if result.Zone.ID != "" {
			back += "?zone=" + url.QueryEscape(result.Zone.ID)
		}
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	s.show(w, http.StatusOK, ss, v)
}

func legacyDNSPath(dir string, row siteRow) string {
	scope := sha256.Sum256([]byte(row.Name + "\x00" + row.User + "\x00" + row.Primary()))
	return filepath.Join(dir, fmt.Sprintf("cloudflare-dns-%x", scope))
}

func loadGlobalDNS(ctx context.Context, r *http.Request, path, token string, result *siteCloudflareDNS) error {
	action, selected := "", r.URL.Query().Get("zone")
	if r.Method == http.MethodPost {
		action, selected = r.PostFormValue("action"), r.PostFormValue("zone")
	}
	switch action {
	case "disconnect":
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	case "connect":
		token = strings.TrimSpace(r.PostFormValue("token"))
	case "import":
		name := r.PostFormValue("site")
		index := slices.IndexFunc(result.Legacy, func(row siteRow) bool { return row.Name == name })
		if index < 0 {
			return errors.New("legacy DNS connection unavailable")
		}
		data, err := os.ReadFile(legacyDNSPath(filepath.Dir(path), result.Legacy[index]))
		if err != nil {
			return err
		}
		token = string(data)
	case "":
		if r.Method == http.MethodGet && !result.Configured {
			return nil
		}
	}
	if !cfdns.ValidToken(token) {
		return errors.New("invalid Cloudflare token")
	}
	client := cfdns.Client{Token: token}
	zones, err := client.ListZones(ctx)
	if err != nil {
		return err
	}
	if action == "connect" || action == "import" {
		if len(zones) == 0 {
			return errors.New("no Cloudflare zones available")
		}
		return webauth.WriteOwned(path, []byte(token), -1, -1)
	}
	result.Zones = zones
	if selected == "" && r.Method == http.MethodGet {
		return nil
	}
	index := slices.IndexFunc(zones, func(zone cfdns.Zone) bool { return zone.ID == selected })
	if index < 0 {
		return errors.New("unknown Cloudflare zone")
	}
	zone := zones[index]
	result.Zone = zone
	records, err := client.ListRecords(ctx, zone.ID, "", "")
	if err != nil {
		return err
	}
	result.Records = records
	switch action {
	case "":
		return nil
	case "delete":
		id := r.PostFormValue("id")
		index := slices.IndexFunc(records, func(rec cfdns.Record) bool { return rec.ID == id })
		if index < 0 || r.PostFormValue("confirm") != "yes" {
			return errors.New("record deletion not confirmed")
		}
		if err := client.DeleteRecord(ctx, zone.ID, id); err != nil {
			return err
		}
	case "create", "update":
		rec, err := siteDNSRecord(r, zone.Name)
		if err != nil {
			return err
		}
		if action == "create" {
			if _, err := client.CreateRecord(ctx, zone.ID, rec); err != nil {
				return err
			}
		} else {
			index := slices.IndexFunc(records, func(old cfdns.Record) bool { return old.ID == rec.ID && old.Type == rec.Type })
			if index < 0 {
				return errors.New("record not found or type changed")
			}
			if err := client.UpdateRecord(ctx, zone.ID, rec); err != nil {
				return err
			}
		}
	default:
		return errors.New("invalid Cloudflare DNS action")
	}
	return nil
}

func siteDNSRecord(r *http.Request, zone string) (cfdns.Record, error) {
	rec := cfdns.Record{ID: r.PostFormValue("id"), Type: r.PostFormValue("type"),
		Name:    strings.ToLower(strings.TrimSuffix(strings.TrimSpace(r.PostFormValue("name")), ".")),
		Content: strings.TrimSpace(r.PostFormValue("content")), Proxied: r.PostFormValue("proxied") == "yes"}
	if rec.Name == "@" {
		rec.Name = zone
	}
	if (rec.Name != zone && !strings.HasSuffix(rec.Name, "."+zone)) || len(rec.Name) > 253 ||
		rec.Content == "" || len(rec.Content) > 4096 || strings.ContainsAny(rec.Content, "\r\n\x00") {
		return rec, errors.New("invalid record")
	}
	if !slices.Contains([]string{"A", "AAAA", "CNAME", "MX", "TXT", "NS"}, rec.Type) {
		return rec, errors.New("unsupported record type")
	}
	var err error
	rec.TTL, err = strconv.Atoi(r.PostFormValue("ttl"))
	if err != nil || (rec.TTL != 1 && (rec.TTL < 30 || rec.TTL > 86400)) {
		return rec, errors.New("invalid TTL")
	}
	if rec.Type == "MX" {
		priority, err := strconv.Atoi(r.PostFormValue("priority"))
		if err != nil || priority < 0 || priority > 65535 {
			return rec, errors.New("invalid MX priority")
		}
		rec.Priority = &priority
	}
	return rec, nil
}
