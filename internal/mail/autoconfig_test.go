package mail

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestAutoconfigXML(t *testing.T) {
	text, err := AutoconfigXML("example.com", "mx.example.net")
	if err != nil {
		t.Fatal(err)
	}
	type server struct {
		Host     string `xml:"hostname"`
		Port     int    `xml:"port"`
		Socket   string `xml:"socketType"`
		Username string `xml:"username"`
	}
	var c struct {
		Domain string `xml:"emailProvider>domain"`
		IMAP   server `xml:"emailProvider>incomingServer"`
		SMTP   server `xml:"emailProvider>outgoingServer"`
	}
	if err := xml.Unmarshal([]byte(text), &c); err != nil {
		t.Fatal(err)
	}
	if c.Domain != "example.com" || c.IMAP != (server{"mx.example.net", 993, "SSL", "%EMAILADDRESS%"}) ||
		c.SMTP != (server{"mx.example.net", 587, "STARTTLS", "%EMAILADDRESS%"}) {
		t.Fatalf("unexpected profile: %+v", c)
	}
	if _, err := AutoconfigXML("../foreign", "mx.example.net"); err == nil {
		t.Fatal("accepted an invalid domain")
	}
	if _, err := AutoconfigXML("example.com", "bad<host.example.net"); err == nil {
		t.Fatal("accepted an invalid mail host")
	}
}

func TestAutoconfigPlanOnlyPublishesConfiguredDomains(t *testing.T) {
	p, err := AutoconfigPlan(State{Host: "mx.example.net", Domains: []string{"example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	a := allArgs(p)
	if !strings.Contains(a, "case ' example.com '") || strings.Contains(a, "systemctl") {
		t.Fatalf("unexpected profile cleanup or service command: %s", a)
	}
	if !strings.Contains(allArgs(OffPlan()), "case '  '") {
		t.Fatal("disabling mail should remove the public profiles")
	}
}
