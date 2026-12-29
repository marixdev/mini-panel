package distro

import (
	"slices"
	"testing"
)

func TestExperimentalAlpinePlatform(t *testing.T) {
	raw := "ID=alpine\nVERSION_ID=\"3.25.1\"\n"
	if DetectFamily(raw) != Alpine || !ExperimentalAlpine(raw) {
		t.Fatal("Alpine detection failed")
	}
	if FromOSRelease(raw) != Debian || ExperimentalAlpine("ID=alpine\nVERSION_ID=3.24") {
		t.Fatal("experimental detection must not change legacy installer selection")
	}
	if DetectFamily("ID=rocky") != EL || DetectFamily("ID=debian") != Debian {
		t.Fatal("supported systems changed")
	}
	f := Alpine
	for _, v := range [][2]string{
		{f.WebUser(), "nginx"}, {f.NginxModuleDir(), "/usr/lib/nginx/modules"},
		{f.PHPService("8.4"), "php-fpm84"}, {f.PHPFPMBinary("8.4"), "/usr/sbin/php-fpm84"},
		{f.PHPCLIBinary("8.4"), "/usr/bin/php84"}, {f.PHPPoolDir("8.4"), "/etc/php84/php-fpm.d/"},
		{f.PHPConfDir("8.4"), "/etc/php84/conf.d/"}, {f.DBConfFile("mariadb"), "/etc/my.cnf.d/zz-mpn.cnf"},
		{f.DBService("mariadb"), "mariadb"}, {f.DBPackage("mariadb"), "mariadb"}, {f.DBPackage("mysql"), ""},
	} {
		if v[0] != v[1] {
			t.Errorf("got %q want %q", v[0], v[1])
		}
	}
	if got := f.PHPPackages("8.4", []string{"cli", "fpm", "mysql", "opcache"}); !slices.Equal(got, []string{"php84", "php84-fpm", "php84-mysqli", "php84-pdo_mysql", "php84-opcache"}) {
		t.Errorf("packages: %v", got)
	}
	if !AlpineSourcePHP("7.4") || !AlpinePHP("7.4") || AlpineNativePHP("7.4") ||
		f.PHPCLIBinary("7.4") != "/opt/mpn/php/7.4/bin/php" ||
		f.PHPFPMBinary("7.4") != "/opt/mpn/php/7.4/sbin/php-fpm" ||
		f.PHPService("7.4") != "mpn-php74-fpm" {
		t.Error("incorrect source runtime paths")
	}
	if f.PHPPackages("7.4", []string{"fpm"}) != nil || f.PHPPackages("8.4", []string{"unported"}) != nil {
		t.Error("unported PHP packages should not be offered")
	}
	if got := f.InstallCommand("nginx"); !slices.Equal(got, []string{"apk", "add", "--no-cache", "nginx"}) {
		t.Errorf("install: %v", got)
	}
}

func TestServiceCommand(t *testing.T) {
	for _, c := range []struct {
		f            Family
		name, action string
		want         []string
	}{
		{Alpine, "nginx", "enable", []string{"rc-update", "add", "nginx", "default"}},
		{Alpine, "php-fpm84", "restart", []string{"rc-service", "php-fpm84", "restart"}},
		{Alpine, "mariadb", "exists", []string{"rc-service", "--exists", "mariadb"}},
		{Debian, "nginx.service", "restart", []string{"systemctl", "restart", "nginx.service"}},
		{EL, "php84-php-fpm.service", "reload", []string{"systemctl", "reload", "php84-php-fpm.service"}},
	} {
		got, err := c.f.ServiceCommand(c.name, c.action)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%v: %v %v", c, got, err)
		}
	}
	for _, s := range []string{"../sshd", "-x", "mpn-web.socket", "nginx;id"} {
		if _, err := Alpine.ServiceCommand(s, "restart"); err == nil {
			t.Errorf("accepted invalid OpenRC name %q", s)
		}
	}
	if _, err := Alpine.ServiceCommand("nginx", "delete"); err == nil {
		t.Error("accepted unknown action")
	}
}
