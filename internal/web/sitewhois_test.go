package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestInsightsMenuAndWhoisDialogRenderWithWebsiteHeader(t *testing.T) {
	h, _, c, _ := setupWith(t, sitePageAnswers(), nil)
	w := do(h, "GET", "/sites/blog/insights", nil, cookie(c))
	body := w.Body.String()
	for _, want := range []string{`href="/sites/blog/insights" aria-current="page"`, `data-dialog-open="website-whois"`, `data-whois-url="/sites/blog/whois"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in website header", want)
		}
	}
	if strings.Contains(body, "tab.insights") {
		t.Error("insights label rendered as a translation key")
	}
}
