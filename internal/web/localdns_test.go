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
