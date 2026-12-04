package web

import (
	"net/url"
	"strings"
	"testing"
)

func TestTheWholePanelIsUninstalledOnlyWithTheNameOfTheMachine(t *testing.T) {
	h, f, c, tok := setupWith(t, byOp(map[string]string{"panel.uninstall": "the uninstall has started in the background"}), nil)
	w := do(h, "GET", "/uninstall", nil, cookie(c))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `value="backup"`) || !strings.Contains(w.Body.String(), `value="all"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	n := len(f.reqs)
	if w := do(h, "POST", "/uninstall", url.Values{"csrf": {tok}, "mode": {"all"}, "confirm": {"wrong"}}, cookie(c)); w.Code != 400 || len(f.reqs) != n {
		t.Errorf("a wrong name must stop it: %d", w.Code)
	}
	if w := do(h, "POST", "/uninstall", url.Values{"csrf": {tok}, "mode": {"x"}, "confirm": {machineName()}}, cookie(c)); w.Code != 400 || len(f.reqs) != n {
		t.Errorf("an unknown mode must stop it: %d", w.Code)
	}
	do(h, "POST", "/uninstall", url.Values{"csrf": {tok}, "mode": {"backup"}, "confirm": {machineName()}}, cookie(c))
	if r := f.reqs[len(f.reqs)-1]; r.Op != "panel.uninstall" || r.UninstallMode != "backup" || r.Hostname != machineName() {
		t.Errorf("%+v", r)
	}
}
