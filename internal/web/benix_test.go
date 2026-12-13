package web

import (
	"mpn/internal/ctl"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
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

func TestBenixBenchmarkStaysPrivateUntilExplicitPublish(t *testing.T) {
	const raw = `{"schema":2,"version":"2.0.1","system":{"os":"Linux","arch":"amd64"},"metrics":[{"group":"cpu","name":"sha256","value":42,"unit":"MiB/s"},{"group":"disk","name":"Sequential write average","value":338000000,"unit":"B/s"}],"network":[{"server":"Singapore","download_bps":25000000}]}`
	h, helper, session, csrf := setupWith(t, byOp(map[string]string{
		"benix.run":     raw,
		"site.list":     `[{"name":"benix-app","kind":"go","app":"benix","tls":true,"hostnames":["benix.app"]}]`,
		"benix.publish": "https://benix.app/r/0123456789abcdef0123456789abcdef\n",
	}), nil)
	run := do(h, "POST", "/benix/run", url.Values{"csrf": {csrf}}, cookie(session))
	if run.Code != 303 {
		t.Fatalf("run: %d %s", run.Code, run.Body)
	}
	var body string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		page := do(h, "GET", "/benix", nil, cookie(session))
		body = page.Body.String()
		if strings.Contains(body, "42.00 MiB/s") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, op := range helper.ops() {
		if op == "benix.publish" {
			t.Fatal("benchmark published automatically")
		}
	}
	if !strings.Contains(body, "42.00 MiB/s") || !strings.Contains(body, "338.00 MB/s") || !strings.Contains(body, "200.00 Mbps") || strings.Contains(body, "https://benix.app/r/") {
		t.Fatalf("unexpected preview")
	}
	match := regexp.MustCompile(`name="result" value="([^"]+)"`).FindStringSubmatch(body)
	if len(match) != 2 {
		t.Fatal("missing result identifier")
	}
	form := url.Values{"csrf": {csrf}, "site": {"benix-app"}, "result": {match[1]}}
	if got := do(h, "POST", "/benix/publish", form, cookie(session)); got.Code != 303 {
		t.Fatalf("publish: %d %s", got.Code, got.Body)
	}
	req, ok := lastOp(helper, "benix.publish")
	if !ok || req.Site != "benix-app" || req.BenixReport != raw {
		t.Fatalf("incorrect publish request: %+v", req)
	}
	body = do(h, "GET", "/benix", nil, cookie(session)).Body.String()
	if !strings.Contains(body, "https://benix.app/r/0123456789abcdef0123456789abcdef") {
		t.Fatal("public report link missing")
	}
	before := len(helper.ops())
	do(h, "POST", "/benix/publish", form, cookie(session))
	if len(helper.ops()) != before {
		t.Fatal("published the same result again")
	}
}

func TestBenixProgressAvailableBeforeReport(t *testing.T) {
	started := make(chan struct{})
	finish := make(chan struct{})
	defer close(finish)
	h, _, session, csrf := setupWith(t, appAnswers("[]"), func(s *Server) {
		s.CallBenixProgress = func(_ ctl.Request, progress func(string)) (ctl.Response, error) {
			progress("▶ Disk · direct I/O (fio)")
			close(started)
			<-finish
			return ctl.Response{OK: true, Output: `{"schema":2,"metrics":[{"group":"disk","name":"I/O latency","value":10,"unit":"us"}]}`}, nil
		}
	})
	run := do(h, http.MethodPost, "/benix/run", url.Values{"csrf": {csrf}}, cookie(session))
	if run.Code != http.StatusSeeOther {
		t.Fatalf("start status: %d", run.Code)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("benchmark did not start")
	}
	page := do(h, http.MethodGet, "/benix", nil, cookie(session))
	match := regexp.MustCompile(`data-benix-progress="([^"]+)"`).FindStringSubmatch(page.Body.String())
	if len(match) != 2 {
		t.Fatal("missing progress console")
	}
	output := do(h, http.MethodGet, "/benix/progress?id="+match[1], nil, cookie(session))
	if output.Code != http.StatusOK || !strings.Contains(output.Body.String(), "direct I/O") || !strings.Contains(output.Body.String(), `"running":true`) {
		t.Fatalf("progress: %d %s", output.Code, output.Body.String())
	}
	wrong := do(h, http.MethodGet, "/benix/progress?id=wrong", nil, cookie(session))
	if wrong.Code != http.StatusNotFound {
		t.Fatalf("wrong run status: %d", wrong.Code)
	}
}
