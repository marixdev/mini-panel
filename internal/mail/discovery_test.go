package mail

import (
	"encoding/json"
	"slices"
	"testing"

	"mpn/internal/site"
)

func TestDiscoveryListsOnlyWebmailDomains(t *testing.T) {
	sites := []site.Site{
		{TLS: true, Webmail: true, Hostnames: []string{"b.example.com", "alias.example.com", "a.example.com"}},
		{TLS: true, Webmail: true, Hostnames: []string{"a.example.com"}},
		{TLS: true, Hostnames: []string{"off.example.com"}},
		{Webmail: true, Hostnames: []string{"http.example.com"}},
		{TLS: true, Webmail: true, CustomVhost: "server {}", Hostnames: []string{"custom.example.com"}},
	}
	domains := []string{"a.example.com", "b.example.com", "off.example.com", "http.example.com", "custom.example.com"}
	data, err := DiscoveryJSON(true, "mx.example.net", domains, sites)
	if err != nil {
		t.Fatal(err)
	}
	var response discoveryDocument
	if err := json.Unmarshal([]byte(data), &response); err != nil {
		t.Fatal(err)
	}
	if response.Version != 1 || !slices.Equal(response.Domains, []string{"a.example.com", "b.example.com"}) {
		t.Fatalf("unexpected discovery document: %s", data)
	}
	if response.IMAP == nil || *response.IMAP != (discoveryService{"mx.example.net", 993, "tls"}) ||
		response.SMTP == nil || *response.SMTP != (discoveryService{"mx.example.net", 587, "starttls"}) {
		t.Fatalf("unexpected mail settings: %s", data)
	}

	disabled, err := DiscoveryJSON(false, "", domains, sites)
	if err != nil || disabled != "{\"version\":1,\"domains\":[]}\n" {
		t.Fatalf("disabled discovery gave %q, %v", disabled, err)
	}
}
