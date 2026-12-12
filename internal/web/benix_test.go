package web

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestBenixDeployUsesGoWithoutEnablingSSH(t *testing.T) {
	h, helper, session, csrf := setupWith(t, appAnswers("[]"), nil)
	menu := do(h, "GET", "/benix", nil, cookie(session))
	if menu.Code != 200 || !strings.Contains(menu.Body.String(), "preset=benix") {
		t.Fatalf("Benix menu: %d %s", menu.Code, menu.Body)
	}
	form := url.Values{"csrf": {csrf}, "kind": {"go"}, "preset": {"benix"}, "hosts": {"benix.app"}}
	followed(h, do(h, "POST", "/sites/add", form, cookie(session)), session)
	if got := helper.ops(); !reflect.DeepEqual(got, []string{"site.list", "site.list", "site.add", "site.apply"}) {
		t.Fatalf("operations: %v", got)
	}
	req, _ := lastOp(helper, "site.add")
	if req.Site != "benix-app" || req.Entry != "benix-server" || req.App != "benix" || req.Kind != "go" {
		t.Fatalf("request: %+v", req)
	}
}
