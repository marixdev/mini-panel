package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestLocalDNSOnlyOffersManageFromZoneList(t *testing.T) {
	h, helper, admin, csrf := setup(t, byOp(map[string]string{
		"site.list":       "[]",
		"localdns.status": `{"Enabled":true,"Running":true,"Zones":[{"Name":"example.test","NS":"ns.example.net","Serial":3,"Records":[{"Name":"@","Type":"A","Value":"192.0.2.1","TTL":3600}]}]}`,
		"localdns.change": "",
	}))
	w := do(h, "GET", "/dns/local", nil, cookie(admin))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `href="/dns/local?zone=example.test"`) || strings.Contains(w.Body.String(), "edit=0") {
		t.Fatalf("unexpected zone list: %d\n%s", w.Code, w.Body)
	}
	w = do(h, "GET", "/dns/local?zone=example.test", nil, cookie(admin))
	if !strings.Contains(w.Body.String(), "192.0.2.1") || !strings.Contains(w.Body.String(), "edit=0") {
		t.Fatalf("record management missing: %d\n%s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), `id="record-form" open`) || strings.Contains(w.Body.String(), `class="tbl dns-table"`) {
		t.Fatal("zone details must keep the add form collapsed and render records as a list")
	}
	edit := do(h, "GET", "/dns/local?zone=example.test&edit=0", nil, cookie(admin))
	if !strings.Contains(edit.Body.String(), `id="record-form" open`) || !strings.Contains(edit.Body.String(), `name="value" value="192.0.2.1"`) {
		t.Fatal("editing a record must open the populated form")
	}
	values := url.Values{"csrf": {csrf}, "action": {"edit"}, "zone": {"example.test"}, "serial": {"3"}, "index": {"0"}, "name": {"@"}, "type": {"A"}, "value": {"192.0.2.2"}, "ttl": {"3600"}}
	w = do(h, "POST", "/dns/local?zone=example.test&edit=0", values, cookie(admin))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/dns/local?zone=example.test" {
		t.Fatalf("record change did not return to zone: %d\n%s", w.Code, w.Body)
	}
	req := helper.reqs[len(helper.reqs)-1]
	if req.Op != "localdns.change" || req.DNSChange == nil || req.DNSChange.Record.Value != "192.0.2.2" {
		t.Fatalf("incorrect DNS request: %v", req.Op)
	}
}

func TestLocalDNSAgentEnrollmentDownload(t *testing.T) {
	const catalog = "sample.catalog.mpn.invalid"
	h, helper, admin, csrf := setup(t, byOp(map[string]string{
		"site.list":             "[]",
		"localdns.status":       `{"Enabled":true,"Running":true,"Agents":["192.0.2.20"]}`,
		"localdns.agent-enroll": `{"Catalog":"sample.catalog.mpn.invalid","Secret":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=","Primary":"192.0.2.10"}`,
	}))
	page := do(h, "GET", "/dns/local?view=agents", nil, cookie(admin))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "192.0.2.20") || strings.Contains(page.Body.String(), catalog) {
		t.Fatalf("unexpected secondary list: %d", page.Code)
	}
	form := url.Values{"csrf": {csrf}, "action": {"agent-enroll"}, "primary": {"192.0.2.10"}, "secondary": {"192.0.2.20"}}
	w := do(h, "POST", "/dns/local?view=agents", form, cookie(admin))
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") ||
		w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), catalog) {
		t.Fatalf("unexpected enrollment download: %d", w.Code)
	}
	req := helper.reqs[len(helper.reqs)-1]
	if req.Op != "localdns.agent-enroll" || req.DNSSecondary != "192.0.2.20" {
		t.Fatalf("unexpected enrollment request: %s", req.Op)
	}
	form.Set("secondary", "--help")
	if w := do(h, "POST", "/dns/local?view=agents", form, cookie(admin)); w.Code != http.StatusBadRequest {
		t.Fatalf("invalid secondary IP returned %d", w.Code)
	}
}

func TestLocalDNSInstallRejectsLocalSSHAndUnconfirmedHost(t *testing.T) {
	h, helper, admin, csrf := setup(t, byOp(map[string]string{"site.list": "[]"}))
	values := url.Values{"csrf": {csrf}, "mode": {"install"}, "secondary": {"127.0.0.1"}, "user": {"root"}, "password": {"temporary"}}
	w := do(h, "POST", "/dns/local/agent-install", values, cookie(admin))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("loopback SSH returned %d", w.Code)
	}
	values.Set("secondary", "192.0.2.20")
	w = do(h, "POST", "/dns/local/agent-install", values, cookie(admin))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed SSH returned %d", w.Code)
	}
	if len(helper.reqs) != 0 {
		t.Fatal("invalid SSH install reached the privileged helper")
	}
}
