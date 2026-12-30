package provision

import (
	"strings"
	"testing"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/site"
	"mpn/internal/tune"
)

func TestSystemdExtensionProfileSwitch(t *testing.T) {
	distro.SetForTest(distro.Debian)
	t.Cleanup(func() { distro.SetForTest(distro.Debian) })
	old := site.Site{Name: "demo", User: "demo", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/demo/htdocs", Hostnames: []string{"demo.example.com"}}
	cur := old
	cur.PHPExtensions = map[string]bool{"sqlite3": false}
	opts := Options{Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1})}
	plan, err := ChangePlan(old, cur, opts)
	if err != nil {
		t.Fatal(err)
	}
	flatten := func(p installer.Plan) string {
		var b strings.Builder
		for _, st := range p {
			for _, a := range st.Actions {
				b.WriteString(a.Path + "\n" + a.Content + "\n" + strings.Join(a.Args, " ") + "\n")
			}
		}
		return b.String()
	}
	body := flatten(plan)
	for _, want := range []string{"Environment=PHP_INI_SCAN_DIR=" + cur.PHPProfileDir() + "/conf.d", "listen = " + cur.NginxPHPSocket(), "fastcgi_pass unix:" + cur.NginxPHPSocket(), "pm = ondemand", "systemctl enable " + cur.PHPProfileName() + ".service"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Index(body, "fastcgi_pass unix:"+cur.NginxPHPSocket()) > strings.Index(body, "rm -f /etc/php/8.4/fpm/pool.d/demo.conf") {
		t.Fatal("retired shared pool before nginx switched")
	}
	back, err := ChangePlan(cur, old, opts)
	if err != nil || !strings.Contains(flatten(back), "mpn-drop-profile "+cur.PHPProfileName()) {
		t.Fatalf("reset %v %v", back, err)
	}
	distro.SetForTest(distro.EL)
	el, err := ChangePlan(old, cur, opts)
	if err != nil {
		t.Fatal(err)
	}
	elText := flatten(el)
	for _, want := range []string{"/opt/remi/php84/root/usr/sbin/php-fpm", "label httpd_config_t '/etc/mpn/php-profiles(/.*)?'", "label lib_t '/opt/mpn/ioncube(/.*)?'", "type=textrel_shlib_t", "semanage fcontext -a -f f -t", "matchpathcon -n", "restorecon /run/php", "mpn-php-profile-selinux " + cur.PHPProfileDir()} {
		if !strings.Contains(elText, want) {
			t.Errorf("EL profile missing %q", want)
		}
	}
	ion := cur
	ion.PHPExtensions = map[string]bool{"ioncube": true}
	ionPlan, err := ChangePlan(old, ion, opts)
	if err != nil {
		t.Fatal(err)
	}
	ionText := flatten(ionPlan)
	probe := strings.Index(ionText, "mpn-ioncube-fpm-probe")
	start := strings.Index(ionText, "systemctl restart "+ion.PHPProfileName()+".service")
	if probe < 0 || start < 0 || probe > start || !strings.Contains(ionText, "systemd-run --quiet --wait --pipe") {
		t.Fatal("EL ionCube must be tested through systemd before switching PHP runtimes")
	}
	if strings.Index(elText, "mpn-php-profile-selinux") > strings.Index(elText, "systemctl restart "+cur.PHPProfileName()+".service") {
		t.Fatal("EL profile starts before SELinux labels are applied")
	}
	legacy := cur
	legacy.PHPVersion = "7.4"
	if _, err := Plan(legacy, opts); err != nil {
		t.Fatal("experimental EL legacy profile plan:", err)
	}
	distro.SetForTest(distro.Debian)
	if _, err := Plan(legacy, opts); err != nil {
		t.Fatal("experimental Debian legacy profile plan:", err)
	}
}
