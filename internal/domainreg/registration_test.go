package domainreg

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDomainRegistrationUsesRDAPFields(t *testing.T) {
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rdap/domain/example.com" {
			t.Errorf("registry path = %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"ldhName":"EXAMPLE.COM","events":[{"eventAction":"registration","eventDate":"2020-01-01T00:00:00Z"}],"status":["active"],"nameservers":[{"ldhName":"ns.example.com"}],"entities":[{"roles":["registrar"],"vcardArray":["vcard",[["fn",{},"text","An example registrar"]]]}]}`)
	}))
	defer registry.Close()
	got, err := lookupRegistration(context.Background(), registry.URL+"/rdap", "example.com")
	if err != nil || got.Domain != "example.com" || got.Registrar != "An example registrar" || got.Created != "2020-01-01T00:00:00Z" || len(got.Nameservers) != 1 {
		t.Fatalf("registration = %+v (%v)", got, err)
	}
}

func TestDomainFindsTheRegistryName(t *testing.T) {
	for hostname, want := range map[string]string{
		"www.spn.lat": "spn.lat", "www.example.co.uk": "example.co.uk", "some.blogspot.com": "blogspot.com",
	} {
		domain, err := Domain(hostname)
		if err != nil || domain != want {
			t.Errorf("Domain(%q) = %q, %v; want %q", hostname, domain, err, want)
		}
	}
}
