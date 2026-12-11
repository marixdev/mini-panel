package web

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"mpn/internal/cfdns"
	"mpn/internal/webauth"
)

type siteCloudflareDNS struct {
	Zone    string
	Records []cfdns.Record
}

func (s *Server) siteCloudflareDNS(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	row, status, msg := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	if s.Sessions.File == "" || row.Primary() == "" {
		http.Error(w, T("site.dns.error"), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	v := view{Page: "site", Tab: "cloudflare-dns", Site: row, CloudflareDNS: &siteCloudflareDNS{}}
	path := filepath.Join(filepath.Dir(s.Sessions.File),
		fmt.Sprintf("cloudflare-dns-%x", sha256.Sum256([]byte(row.Name+"\x00"+row.User+"\x00"+row.Primary()))))
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	loadErr := loadSiteDNS(ctx, r, path, row, v.CloudflareDNS)
	if loadErr != nil {
		v.Error = T("site.dns.error")
	} else if r.Method == http.MethodPost {
		http.Redirect(w, r, "/sites/"+row.Name+"/cloudflare-dns", http.StatusSeeOther)
		return
	}
	s.show(w, http.StatusOK, ss, v)
}

func loadSiteDNS(ctx context.Context, r *http.Request, path string, row siteRow, result *siteCloudflareDNS) error {
	action := ""
	if r.Method == http.MethodPost {
		action = r.PostFormValue("action")
	}
	if action == "disconnect" {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	var token string
	if action == "connect" {
		token = strings.TrimSpace(r.PostFormValue("token"))
	} else {
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) && action == "" {
			return nil
		}
		if err != nil {
			return err
		}
		token = string(data)
	}
	if !cfdns.ValidToken(token) {
		return errors.New("invalid Cloudflare token")
	}
	client := cfdns.Client{Token: token}
	zone, err := client.FindZone(ctx, row.Primary())
	if err != nil {
		return err
	}
	records, err := client.ListRecords(ctx, zone.ID, "", "")
	if err != nil {
		return err
	}
	if action != "connect" {
		result.Zone, result.Records = zone.Name, records
	}
	switch action {
	case "":
		return nil
	case "connect":
		return webauth.WriteOwned(path, []byte(token), -1, -1)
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
