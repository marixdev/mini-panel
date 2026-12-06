package web

import (
	"net/url"
	"strings"
	"testing"

	"mpn/internal/ctl"
)

const noDatabaseStatus = `[
 {"key":"nginx","label":"nginx","group":"service","installed":true,"unit":"nginx.service","state":"active","active":true,"actions":["start","restart","reload"]},
 {"key":"mariadb","label":"MariaDB","group":"database","installable":true,"series":["10.11","11.4","11.8","12.3"],"default_series":"11.8"},
 {"key":"mysql","label":"MySQL","group":"database","installable":true,"series":["8.0","8.4"],"default_series":"8.4"}
]`

func TestTheServicesPageOffersTheVersionsOfEachDatabaseServer(t *testing.T) {
	h, _, c, _ := setup(t, byOp(map[string]string{"services.status": noDatabaseStatus}))
	page := do(h, "GET", "/services", nil, cookie(c)).Body.String()
	for _, want := range []string{
		`<select id="series-mariadb" name="series"`, `<option value="10.11">`, `<option value="11.8" selected>`, `<option value="12.3">`,
		`<select id="series-mysql" name="series"`, `<option value="8.0">`, `<option value="8.4" selected>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(page, `<option value="9.`) {
		t.Error("a version the release does not offer is shown")
	}
}

func TestTheChosenVersionReachesTheHelperAndAWrongOneDoesNot(t *testing.T) {
	h2, f2, c2, csrf2 := setupWith(t, byOp(map[string]string{"services.status": noDatabaseStatus, "services.install": "ok"}), nil)

	r := do(h2, "POST", "/services/mariadb/install", url.Values{"csrf": {csrf2}, "series": {"10.11"}}, cookie(c2))
	if r.Code != 303 {
		t.Fatalf("install with a version: %d", r.Code)
	}
	var got ctl.Request
	for _, q := range f2.reqs {
		if q.Op == "services.install" {
			got = q
		}
	}
	if got.SvcKey != "mariadb" || got.DBSeries != "10.11" {
		t.Errorf("the helper got %+v", got)
	}
	argv, err := got.Argv()
	if err != nil || !strings.Contains(strings.Join(argv, " "), "-series=10.11") {
		t.Errorf("argv %v, %v", argv, err)
	}

	n := len(f2.reqs)
	for name, form := range map[string]url.Values{
		"shell text":       {"series": {"11.8; id"}},
		"a path":           {"series": {"../8.4"}},
		"a version of php": {"series": {"8.4"}},
	} {
		form.Set("csrf", csrf2)
		key := "mariadb"
		if name == "a version of php" {
			key = "php-8.4"
		}
		do(h2, "POST", "/services/"+key+"/install", form, cookie(c2))
		for _, q := range f2.reqs[n:] {
			if q.Op == "services.install" {
				t.Errorf("%s reached the helper: %+v", name, q)
			}
		}
	}
}

func TestPostgreSQLInstallTakesAMajorVersion(t *testing.T) {
	h, f, c, csrf := setupWith(t, byOp(map[string]string{"services.install": "ok"}), nil)
	r := do(h, "POST", "/services/postgresql/install", url.Values{"csrf": {csrf}, "series": {"17"}}, cookie(c))
	if r.Code != 303 {
		t.Fatalf("install of PostgreSQL 17: %d", r.Code)
	}
	var got ctl.Request
	for _, q := range f.reqs {
		if q.Op == "services.install" {
			got = q
		}
	}
	if got.SvcKey != "postgresql" || got.DBSeries != "17" {
		t.Errorf("the helper got %+v", got)
	}
	n := len(f.reqs)
	for _, bad := range []string{"17; id", "../17", "11.8", ""} {
		if bad == "" {
			continue
		}
		do(h, "POST", "/services/postgresql/install", url.Values{"csrf": {csrf}, "series": {bad}}, cookie(c))
	}
	for _, q := range f.reqs[n:] {
		if q.Op == "services.install" {
			t.Errorf("a wrong version reached the helper: %+v", q)
		}
	}
}

func TestADatabaseInstallWithoutAVersionUsesTheDefault(t *testing.T) {
	h, f, c, csrf := setupWith(t, byOp(map[string]string{"services.install": "ok"}), nil)
	do(h, "POST", "/services/mysql/install", url.Values{"csrf": {csrf}}, cookie(c))
	for _, q := range f.reqs {
		if q.Op == "services.install" {
			if q.DBSeries != "" {
				t.Errorf("no version was chosen but %q was sent", q.DBSeries)
			}
			return
		}
	}
	t.Error("the install did not reach the helper")
}

func TestOldPHPOnMySQLIsOfferedWithOneNoteAboveTheList(t *testing.T) {
	status := `[
 {"key":"database","label":"MySQL","group":"database","installed":true,"unit":"mysql.service","state":"active","active":true},
 {"key":"php-7.4","label":"PHP-FPM 7.4","group":"php","installable":true},
 {"key":"php-7.3","label":"PHP-FPM 7.3","group":"php","installable":true,"note":"legacyauth"},
 {"key":"php-5.6","label":"PHP-FPM 5.6","group":"php","installable":true,"note":"legacyauth"}
]`
	h, _, c, _ := setup(t, byOp(map[string]string{"services.status": status}))
	page := do(h, "GET", "/services", nil, cookie(c)).Body.String()
	for _, k := range []string{"php-7.4", "php-7.3", "php-5.6"} {
		if !strings.Contains(page, `action="/services/`+k+`/install"`) {
			t.Errorf("%s has no install button", k)
		}
	}
	if n := strings.Count(page, `role="note"`); n != 1 {
		t.Errorf("the note about the old password plugin is shown %d times, want once", n)
	}
	maria := `[{"key":"php-7.3","label":"PHP-FPM 7.3","group":"php","installable":true}]`
	h2, _, c2, _ := setup(t, byOp(map[string]string{"services.status": maria}))
	if strings.Contains(do(h2, "GET", "/services", nil, cookie(c2)).Body.String(), `role="note"`) {
		t.Error("no note without MySQL")
	}
}

func TestServicesShowsApacheBackendsAndEmptyState(t *testing.T) {
	for _, tc := range []struct {
		name, status string
		want         []string
	}{
		{"empty", "[]", []string{"Apache hybrid", "Chưa có website nào dùng Apache hybrid."}},
		{"active", `[{"key":"mpn-apache-demo.service","label":"demo","group":"apache","installed":true,"unit":"mpn-apache-demo.service","state":"active","active":true,"link":"/sites/demo"}]`,
			[]string{"Apache hybrid", "mpn-apache-demo.service", `href="/sites/demo"`, `class="badge-teal"`}},
		{"unavailable", `[{"group":"apache","label":"demo","state":"unavailable","link":"/sites/demo"}]`, []string{"Không sẵn sàng", `href="/sites/demo"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _, c, _ := setup(t, byOp(map[string]string{"services.status": tc.status}))
			res := do(h, "GET", "/services", nil, cookie(c))
			for _, want := range tc.want {
				if res.Code != 200 || !strings.Contains(res.Body.String(), want) {
					t.Errorf("GET /services = %d, missing %q", res.Code, want)
				}
			}
			if strings.Contains(res.Body.String(), `action="/services/mpn-apache-`) {
				t.Error("Apache unit actions must go through the website settings")
			}
		})
	}
}
