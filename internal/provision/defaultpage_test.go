package provision

import (
	"strings"
	"testing"

	"mpn/internal/site"
)

func pageSite(kind site.Kind, entry string) site.Site {
	s := base(kind)
	s.Entry = entry
	return s
}

func TestEachKindGetsThePageThatFitsIt(t *testing.T) {
	for _, c := range []struct {
		s    site.Site
		name string
		has  string
	}{
		{pageSite(site.Static, ""), "index.html", "<title>Website đã sẵn sàng | Mini Panel</title>"},
		{pageSite(site.PHP, ""), "index.php", "PHP_VERSION"},
		{pageSite(site.Node, "server.js"), "server.js", "process.env.PORT"},
		{pageSite(site.Node, "app.mjs"), "app.mjs", "import http from 'node:http';"},
		{pageSite(site.Node, "dist/app.js"), "", ""},
		{pageSite(site.Python, "app.py"), "app.py", "ThreadingHTTPServer"},
		{pageSite(site.Python, "-m myapp"), "", ""},
		{pageSite(site.Proxy, ""), "", ""},
	} {
		name, content, ok := DefaultPage(c.s)
		if c.name == "" {
			if ok {
				t.Errorf("%s %q must get no page, got %q", c.s.Kind, c.s.Entry, name)
			}
			continue
		}
		if !ok || name != c.name || !strings.Contains(content, c.has) || !strings.Contains(content, PageMarker) {
			t.Errorf("%s: %q %v\n%s", c.s.Kind, name, ok, content)
		}
	}
}

func TestASiteWithAnInstalledApplicationGetsNoPage(t *testing.T) {
	s := pageSite(site.PHP, "")
	s.App = "wordpress"
	if _, _, ok := DefaultPage(s); ok {
		t.Error("WordPress and the frameworks bring their own index")
	}
}

// The host name comes from the request, so every page must escape it where it is put in.
func TestThePagesEscapeTheHostTheyShow(t *testing.T) {
	_, php, _ := DefaultPage(pageSite(site.PHP, ""))
	if !strings.Contains(php, "htmlspecialchars($_SERVER['HTTP_HOST']") || strings.Contains(php, "{{HOST}}") || strings.Contains(php, "{{RUNTIME}}") {
		t.Errorf("php page:\n%s", php)
	}
	_, node, _ := DefaultPage(pageSite(site.Node, "server.js"))
	if !strings.Contains(node, "escapeHtml(req.headers.host") {
		t.Error("the node page must escape the host")
	}
	_, py, _ := DefaultPage(pageSite(site.Python, "app.py"))
	if !strings.Contains(py, "host=html.escape(host)") {
		t.Error("the python page must escape the host")
	}
	_, static, _ := DefaultPage(pageSite(site.Static, ""))
	if strings.Contains(static, "{{") {
		t.Error("a placeholder is left in the static page")
	}
	if strings.Contains(strings.ToLower(php), "phpinfo") {
		t.Error("the page must not show phpinfo")
	}
}

// A node or python site gets a start script in its own language with the page inside it, not an HTML file or a JSON blob of one.
func TestNodeAndPythonGetTheirPageAsNativeCode(t *testing.T) {
	_, node, _ := DefaultPage(pageSite(site.Node, "server.js"))
	for _, want := range []string{"require('node:http')", "function renderPage({ host, runtime })", "return `<!DOCTYPE html>", "${host}", "${runtime}", "<span>node server.js</span>"} {
		if !strings.Contains(node, want) {
			t.Errorf("node page lacks %q", want)
		}
	}
	_, py, _ := DefaultPage(pageSite(site.Python, "app.py"))
	for _, want := range []string{"PAGE = Template(r'''<!DOCTYPE html>", "def render_page(host, runtime):", "${host}", "${runtime}", "if __name__ == '__main__':", "~/venv/bin/python app.py"} {
		if !strings.Contains(py, want) {
			t.Errorf("python page lacks %q", want)
		}
	}
	for name, page := range map[string]string{"node": node, "python": py} {
		if strings.Contains(page, "{{") || strings.Contains(page, "[[") {
			t.Errorf("a placeholder is left in the %s page", name)
		}
	}
}

// The page is put inside a JS template literal and a Python raw string, so it must not end either of them early.
func TestThePageFitsInsideTheStringsItIsEmbeddedIn(t *testing.T) {
	for _, kind := range []site.Kind{site.Node, site.Python} {
		page := welcomeForApp(kind, "x", "htdocs")
		if strings.Contains(page, "'''") || strings.HasSuffix(page, `\`) {
			t.Errorf("%s: the page would end the Python raw string", kind)
		}
	}
	got := jsTemplate("a`b ${c} \\d {{HOST}}")
	if got != "a\\`b \\${c} \\\\d ${host}" {
		t.Errorf("jsTemplate = %q", got)
	}
	if got := pyTemplate("$x {{RUNTIME}}"); got != "$$x ${runtime}" {
		t.Errorf("pyTemplate = %q", got)
	}
}

func TestEachKindShowsItsOwnNextSteps(t *testing.T) {
	_, node, _ := DefaultPage(pageSite(site.Node, "server.js"))
	_, py, _ := DefaultPage(pageSite(site.Python, "app.py"))
	_, php, _ := DefaultPage(pageSite(site.PHP, ""))
	if !strings.Contains(node, "npm install") || strings.Contains(node, "requirements.txt") {
		t.Error("the node page must tell how to install node packages")
	}
	if !strings.Contains(py, "pip install -r requirements.txt") || strings.Contains(py, "npm install") {
		t.Error("the python page must tell how to install python packages")
	}
	if !strings.Contains(php, "tab SSL") || strings.Contains(php, "npm install") {
		t.Error("the php page must point to SSL, not to a package manager")
	}
}

func TestThePageIsCopiedAsTheSiteUserAndOnlyIntoAnEmptyRoot(t *testing.T) {
	p, err := Plan(pageSite(site.Static, ""), opts)
	if err != nil {
		t.Fatal(err)
	}
	out := p.String()
	for _, want := range []string{"write /usr/local/share/mpn/pages/static-index.html", "multi-line script"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	script := defaultPageScript("demo", "/home/demo/htdocs", PagesDir+"/static-index.html", "/home/demo/htdocs/index.html")
	for _, want := range []string{`[ -z "$(ls -A "$root")" ] || exit 0`, "runuser -u demo --", "umask 022", "set -C", `cat > "$1"`, "< " + PagesDir + "/static-index.html"} {
		if !strings.Contains(script, want) {
			t.Errorf("the copy script lacks %q:\n%s", want, script)
		}
	}
	if strings.Contains(script, " mv ") || strings.Contains(script, "rm ") {
		t.Error("the copy must never delete or move what is there")
	}
}
