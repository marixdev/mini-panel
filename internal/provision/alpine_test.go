package provision

import (
	"strings"
	"testing"

	"mpn/internal/distro"
	"mpn/internal/site"
	"mpn/internal/tune"
)

func TestAlpineSitePlan(t *testing.T) {
	s := site.Site{Name: "lab-php", User: "labphp", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/labphp/htdocs", Hostnames: []string{"php.example.test"}}
	o := Options{Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1})}
	p, err := AlpinePlan(s, o)
	if err != nil {
		t.Fatal(err)
	}
	var text string
	for _, step := range p {
		for _, a := range step.Actions {
			text += a.Path + "\n" + a.Content + "\n" + strings.Join(a.Args, " ") + "\n"
		}
	}
	for _, want := range []string{"listen.owner = nginx", "listen.mode = 0660", "pm.max_children = 2", "disable_symlinks on from=/home", "/etc/nginx/http.d/mpn-site-lab-php.conf", "/etc/php84/php-fpm.d/mpn-site-lab-php.conf", "rc-service php-fpm84 restart", "rc-service nginx reload"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(text, "systemctl") {
		t.Fatal("systemd leaked into Alpine plan")
	}
	s.PHPVersion = "8.2"
	if _, err := AlpinePlan(s, o); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(AlpinePoolPath(s), "/opt/mpn/php/8.2/") {
		t.Fatal("source PHP pool path")
	}
	s.PHPVersion = "7.5"
	if _, err := AlpinePlan(s, o); err == nil {
		t.Fatal("unsupported PHP version")
	}
	s.PHPVersion = "8.4"
	s.Root = "/etc"
	if _, err := AlpinePlan(s, o); err == nil {
		t.Fatal("unsafe document root")
	}
}

func TestAlpineTLSPlan(t *testing.T) {
	s := site.Site{Name: "lab-php", User: "labphp", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/labphp/htdocs", Hostnames: []string{"php.example.test"}, TLS: true, SSLMode: site.SSLCustom}
	p, err := AlpineTLSPlan(s, []byte("test certificate"), []byte("test key"))
	if err != nil {
		t.Fatal(err)
	}
	var text string
	for _, step := range p {
		for _, a := range step.Actions {
			text += a.Path + "\n" + a.Content + "\n" + strings.Join(a.Args, " ") + "\n"
		}
	}
	for _, want := range []string{"listen 127.0.0.1:443 ssl", "return 301 https://php.example.test$request_uri", "privkey.pem", "fastcgi_param HTTPS", "rc-service nginx reload"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(text, "systemctl") {
		t.Fatal("systemd leaked into Alpine TLS")
	}
	s.AllowHTTP = true
	conf, err := AlpineVhost(s)
	if err != nil || strings.Contains(conf, "return 301") || !strings.Contains(conf, "listen 127.0.0.1:80;") {
		t.Fatalf("unexpected dual protocol: %v", err)
	}
	s.SSLMode = site.SSLLetsEncrypt
	if _, err := AlpineVhost(s); err == nil {
		t.Fatal("unported automatic TLS accepted")
	}
}

func TestAlpineChangePlanStagesNewRuntimeBeforeRetiringOld(t *testing.T) {
	old := site.Site{Name: "lab", User: "lab", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/lab/htdocs", Hostnames: []string{"lab.example.test"}, Generation: "unchanged"}
	cur := old
	cur.PHPVersion = "8.2"
	o := Options{Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1})}
	p, err := AlpineChangePlan(old, cur, o)
	if err != nil {
		t.Fatal(err)
	}
	var text string
	for _, step := range p {
		for _, a := range step.Actions {
			text += a.Path + "\n" + a.Content + "\n" + strings.Join(a.Args, " ") + "\n"
		}
	}
	last := -1
	for _, want := range []string{AlpinePoolPath(cur), "rc-service " + distro.Alpine.PHPService(cur.PHPVersion) + " restart", AlpinePHPSocket(cur), AlpineVhostPath(cur), "rc-service nginx reload", "rm -f " + AlpinePoolPath(old)} {
		i := strings.Index(text[last+1:], want)
		if i < 0 {
			t.Fatalf("missing/out of order %q", want)
		}
		last += i + 1
	}
	for _, bad := range []string{"systemctl", "useradd ", "welcome page", "privkey.pem", "userdel "} {
		if strings.Contains(text, bad) {
			t.Errorf("unexpected %q in settings change", bad)
		}
	}
	cur = old
	cur.Kind, cur.PHPVersion = site.Static, ""
	p, err = AlpineChangePlan(old, cur, o)
	if err != nil || len(p) != 2 || p[0].Name != "Alpine nginx vhost" || p[1].Name != "Remove PHP pool" {
		t.Fatalf("static conversion: %v %v", p, err)
	}
	conf, err := AlpineVhost(cur)
	if err != nil || !strings.Contains(conf, `location ~* \.(?:php[0-9]*|phtml|phar|inc)(?:[./]|$)`) || strings.Contains(conf, "fastcgi_pass") {
		t.Fatal("static must refuse executable source")
	}
	cur.Generation = "different"
	if _, err := AlpineChangePlan(old, cur, o); err == nil {
		t.Fatal("identity change accepted")
	}
	cur = old
	cur.Root = "/home/lab/htdocs/public"
	if _, err := AlpineChangePlan(old, cur, o); err == nil {
		t.Fatal("unported root change accepted")
	}
	cur = old
	cur.PHPBackend = "apache"
	if p, err := AlpineChangePlan(old, cur, o); err != nil || !strings.Contains(p.String(), "rc-service mpn-apache-lab restart") {
		t.Fatalf("Apache conversion: %v", err)
	}
	if _, err := AlpineChangePlan(old, cur, Options{Profile: tune.New(tune.Input{RAMMB: 256, CPUs: 1})}); err == nil {
		t.Fatal("Apache accepted on compact RAM")
	}
}

func TestAlpineProxyLifecycle(t *testing.T) {
	s := site.Site{Name: "proxy", User: "proxyuser", Kind: site.Proxy, Root: "/home/proxyuser/htdocs", Hostnames: []string{"proxy.example.test"}, Upstream: "http://127.0.0.1:18081"}
	conf, err := AlpineVhost(s)
	if err != nil || !strings.Contains(conf, "proxy_pass http://127.0.0.1:18081;") || strings.Contains(conf, "fastcgi_pass") {
		t.Fatalf("proxy config: %v %s", err, conf)
	}
	o := Options{Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1})}
	if _, err := AlpinePlan(s, o); err != nil {
		t.Fatal(err)
	}
	if _, err := AlpineRemovePlan(s, true); err != nil {
		t.Fatal(err)
	}
	cur := s
	cur.Kind, cur.Upstream = site.Static, ""
	if _, err := AlpineChangePlan(s, cur, o); err != nil {
		t.Fatal(err)
	}
	s.Upstream = "http://127.0.0.1; include /etc/passwd"
	if _, err := AlpineVhost(s); err == nil {
		t.Fatal("unsafe upstream accepted")
	}
}

func TestAlpinePublicVhost(t *testing.T) {
	s := site.Site{Name: "public", User: "public", Kind: site.Static, Root: "/home/public/htdocs", Hostnames: []string{"public.example.test"}}
	conf, err := AlpineVhostFor(s, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"listen 80;", "listen [::]:80;", "location ^~ /.well-known/acme-challenge/", "root /var/lib/mpn/acme;", "try_files $uri =404"} {
		if !strings.Contains(conf, want) {
			t.Errorf("missing %s", want)
		}
	}
	s.TLS = true
	s.SSLMode = site.SSLLetsEncrypt
	conf, err = AlpineVhostFor(s, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(conf, "listen [::]:443 ssl;") || !strings.Contains(conf, "location / { return 301 https://public.example.test$request_uri; }") {
		t.Fatal(conf)
	}
	if _, err = AlpineVhostFor(s, false); err == nil {
		t.Fatal("automatic TLS accepted without public mode")
	}
	if !strings.Contains(AlpinePublicDefaultText, "ssl_reject_handshake on;") || !strings.Contains(AlpinePublicDefaultText, "return 444;") {
		t.Fatal("unknown host not rejected")
	}
}

func TestAlpinePageSpeedVhost(t *testing.T) {
	s := site.Site{Name: "speed", User: "speed", Kind: site.Static, Root: "/home/speed/htdocs", Hostnames: []string{"speed.example.test"}}
	off, err := AlpineVhostFor(s, true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(off, "pagespeed ") {
		t.Fatal("PageSpeed enabled by default")
	}
	s.Speed = true
	on, err := AlpineVhostFor(s, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(on, "pagespeed on;") {
		t.Fatal("missing PageSpeed directive")
	}
}

func TestAlpineApplicationRootsAndPHPBB(t *testing.T) {
	for _, app := range site.Apps {
		s := site.Site{Name: "lab", User: "lab", Kind: site.PHP, PHPVersion: "8.4", App: app, Root: site.RootFor("lab", site.AppDocumentRoot(app)), Hostnames: []string{"lab.example.test"}}
		conf, err := AlpineVhostFor(s, true)
		if err != nil {
			t.Fatalf("%s: %v", app, err)
		}
		if !strings.Contains(conf, "root "+s.Root+";") {
			t.Fatal("wrong root")
		}
		if app == "phpbb" {
			if !strings.Contains(conf, "index app.php;") || !strings.Contains(conf, "rewrite ^/install/(.*)$ /install/app.php/$1 last;") || !strings.Contains(conf, "fastcgi_param PATH_INFO") {
				t.Fatal("missing installer")
			}
			s.AppReady = true
			conf, err = AlpineVhostFor(s, true)
			if err != nil || !strings.Contains(conf, "location ^~ /install/ { return 404; }") {
				t.Fatal("installer still exposed")
			}
		}
		s.PHPBackend = "apache"
		s.PHPVersion = "8.2"
		conf, err = AlpineVhostFor(s, true)
		if err != nil || !strings.Contains(conf, "proxy_pass http://unix:") {
			t.Fatalf("%s source PHP hybrid: %v", app, err)
		}
		if app == "phpbb" && !strings.Contains(conf, "location ^~ /install/ { return 404; }") {
			t.Fatal("Apache installer still exposed")
		}
		s.Root = "/home/lab/htdocs/other"
		if _, err := AlpineVhostFor(s, true); err == nil {
			t.Fatal("unexpected root accepted")
		}
	}
}

func TestAlpinePHPBBGuardBeforeInstall(t *testing.T) {
	for _, backend := range []string{"nginx", "apache"} {
		s := site.Site{Name: "lab", User: "lab", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/lab/htdocs", Hostnames: []string{"lab.example.test"}, PHPBackend: backend}
		plan, err := AlpinePHPBBGuardPlan(s)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan) != 2 || plan[1].Name != "Wait for phpBB credential protection" {
			t.Fatalf("%s: missing reload verification", backend)
		}
		var text string
		for _, step := range plan {
			for _, a := range step.Actions {
				text += a.Content + "\n" + strings.Join(a.Args, " ") + "\n"
			}
		}
		for _, want := range []string{"config\\.php", "rc-service nginx reload", "--resolve", "127.0.0.1", "403", "/config.php"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %s", backend, want)
			}
		}
		if s.App != "" {
			t.Fatal("guard mutated the original site")
		}
	}
}
