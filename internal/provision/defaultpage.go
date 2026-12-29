package provision

import (
	_ "embed"
	"fmt"
	"html"
	"path"
	"strings"
	"text/template"

	"mpn/internal/installer"
	"mpn/internal/site"
)

// welcomeHTML is the one design every welcome page shares. It is a text/template with [[ ]] delimiters for what is known when the site
// is made (kind, file, start command); {{HOST}} and {{RUNTIME}} are left in the output and filled in by the runtime that serves it.
//
//go:embed pages/welcome.html
var welcomeHTML string

var welcomeTmpl = template.Must(template.New("welcome").Delims("[[", "]]").Parse(welcomeHTML))

// PageMarker is in every welcome page. A page that still has it was not written by a person, so installing an application over it is
// allowed; a file without it is the person's own and is never replaced.
const PageMarker = "mpn-default-page"

// PagesDir holds the welcome pages. It belongs to root; a page is copied from here into the web root by the site's own user, so root
// never writes inside a directory the user controls.
const PagesDir = "/usr/local/share/mpn/pages"

const (
	hostSlot    = "{{HOST}}"
	runtimeSlot = "{{RUNTIME}}"
)

// pageData is what the template knows when the site is made. Every field is HTML-escaped by newPageData.
type pageData struct {
	Kind    string // static, php, node or python
	File    string // the file that serves the page, and that the person replaces
	Root    string // the web root as the person sees it in the panel, such as "htdocs" or "htdocs/public"
	Command string // how the app is started; empty for a site nginx or PHP-FPM serves
	Server  string // what serves a site without a start command
	App     bool   // node and python run as a service of their own
}

func newPageData(kind site.Kind, file, root string) pageData {
	d := pageData{Kind: string(kind), File: file, Root: root}
	switch kind {
	case site.Node:
		d.Command, d.App = "node "+file, true
	case site.Python:
		d.Command, d.App = "~/venv/bin/python "+file, true
	case site.PHP:
		d.Server = "nginx + PHP-FPM"
	default:
		d.Server = "nginx"
	}
	d.File, d.Root, d.Command, d.Server = html.EscapeString(d.File), html.EscapeString(d.Root), html.EscapeString(d.Command), html.EscapeString(d.Server)
	return d
}

// renderWelcome returns the page for the kind with {{HOST}} and {{RUNTIME}} still in it.
func renderWelcome(d pageData) string {
	var b strings.Builder
	if err := welcomeTmpl.Execute(&b, d); err != nil {
		panic("welcome page: " + err.Error()) // the template is embedded and the data is fixed, so this is a bug
	}
	return b.String()
}

// rootLabel is the web root relative to the home directory, the way the Files tab shows it.
func rootLabel(s site.Site) string {
	if sub, ok := s.RootSub(); ok && sub != "" {
		return "htdocs/" + sub
	}
	return "htdocs"
}

// PHPWelcome is the welcome page of a PHP site: the host and the PHP version are filled in by PHP itself. file is the name the page
// tells the person to replace.
func PHPWelcome(file string) string {
	return phpPage(file, "htdocs")
}

func phpPage(file, root string) string {
	return strings.NewReplacer(
		hostSlot, `<?= htmlspecialchars($_SERVER['HTTP_HOST'] ?? '', ENT_QUOTES) ?>`,
		runtimeSlot, `PHP <?= PHP_VERSION ?>`,
	).Replace(renderWelcome(newPageData(site.PHP, file, root)))
}

// staticPage has no server code: the page itself fills in the host from the address bar.
func staticPage(root string) string {
	return strings.NewReplacer(hostSlot, "", runtimeSlot, "Static HTML").Replace(renderWelcome(newPageData(site.Static, "index.html", root)))
}

// jsTemplate turns the page into the body of a JavaScript template literal, with ${host} and ${runtime} where the runtime fills in.
func jsTemplate(page string) string {
	page = strings.NewReplacer(`\`, `\\`, "`", "\\`", "${", `\${`).Replace(page)
	return strings.NewReplacer(hostSlot, "${host}", runtimeSlot, "${runtime}").Replace(page)
}

// nodePage is a real Node.js server: the page is a template literal inside renderPage, so it reads and edits like any other JS file.
// A .mjs entry is an ES module and gets import; .js and .cjs get require, since the empty web root has no package.json with "type".
func nodePage(file, root string) string {
	load := `const http = require('node:http');`
	if strings.HasSuffix(file, ".mjs") {
		load = `import http from 'node:http';`
	}
	return fmt.Sprintf(`// %[1]s: Mini Panel created this welcome page. Replace this file with your own app.
%[2]s

const escapeHtml = (value) =>
  String(value).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);

function renderPage({ host, runtime }) {
  return `+"`"+`%[3]s`+"`"+`;
}

const server = http.createServer((req, res) => {
  if (req.method !== 'GET' && req.method !== 'HEAD') {
    res.writeHead(405, { Allow: 'GET, HEAD' });
    res.end();
    return;
  }
  const body = renderPage({
    host: escapeHtml(req.headers.host || ''),
    runtime: escapeHtml('Node.js ' + process.version),
  });
  res.writeHead(200, {
    'Content-Type': 'text/html; charset=utf-8',
    'Content-Length': Buffer.byteLength(body),
    'Cache-Control': 'no-store',
    'X-Content-Type-Options': 'nosniff',
  });
  res.end(req.method === 'HEAD' ? undefined : body);
});

// Mini Panel gives the app a Unix socket in SOCKET, or a port in PORT on 127.0.0.1.
if (process.env.SOCKET) {
  server.listen(process.env.SOCKET);
} else {
  server.listen(Number(process.env.PORT) || 3000, '127.0.0.1');
}
`, PageMarker, load, jsTemplate(welcomeForApp(site.Node, file, root)))
}

// pyTemplate turns the page into the body of a string.Template, with ${host} and ${runtime} where the runtime fills in.
func pyTemplate(page string) string {
	page = strings.ReplaceAll(page, "$", "$$")
	return strings.NewReplacer(hostSlot, "${host}", runtimeSlot, "${runtime}").Replace(page)
}

// pythonPage is a real Python server on the standard library: the page is a string.Template, so it reads and edits like any other module.
func pythonPage(file, root string) string {
	return fmt.Sprintf(`# %[1]s: Mini Panel created this welcome page. Replace this file with your own app.
import html
import os
import platform
import socket
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from string import Template

PAGE = Template(r'''%[2]s''')


def render_page(host, runtime):
    return PAGE.substitute(host=html.escape(host), runtime=html.escape(runtime))


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        body = render_page(self.headers.get('Host', ''), 'Python ' + platform.python_version()).encode('utf-8')
        self.send_response(200)
        self.send_header('Content-Type', 'text/html; charset=utf-8')
        self.send_header('Content-Length', str(len(body)))
        self.send_header('Cache-Control', 'no-store')
        self.send_header('X-Content-Type-Options', 'nosniff')
        self.end_headers()
        if self.command != 'HEAD':
            self.wfile.write(body)

    do_HEAD = do_GET

    def log_message(self, *args):
        pass


class UnixHTTPServer(ThreadingHTTPServer):
    address_family = socket.AF_UNIX

    def server_bind(self):
        self.socket.bind(self.server_address)
        self.server_name, self.server_port = 'localhost', 0


# Mini Panel gives the app a Unix socket in SOCKET, or a port in PORT on 127.0.0.1.
if __name__ == '__main__':
    if os.environ.get('SOCKET'):
        UnixHTTPServer(os.environ['SOCKET'], Handler).serve_forever()
    else:
        ThreadingHTTPServer(('127.0.0.1', int(os.environ.get('PORT', '8000'))), Handler).serve_forever()
`, PageMarker, pyTemplate(welcomeForApp(site.Python, file, root)))
}

func welcomeForApp(kind site.Kind, file, root string) string {
	return renderWelcome(newPageData(kind, file, root))
}

// simpleFile reports whether e is a plain file name with one of the extensions.
func simpleFile(e string, exts ...string) bool {
	if e == "" || strings.ContainsAny(e, "/ ") || strings.HasPrefix(e, "-") {
		return false
	}
	for _, x := range exts {
		if strings.HasSuffix(e, x) {
			return true
		}
	}
	return false
}

// DefaultPage returns the name and the content of the welcome page a new site gets, or ok=false when it gets none. A site that has an
// application of mpn, a proxy, and a node or python site whose start script is not a plain file name get no page. A node or python site
// gets its page as a working start script in its own language, not as HTML.
func DefaultPage(s site.Site) (name, content string, ok bool) {
	if s.App != "" {
		return "", "", false
	}
	root := rootLabel(s)
	switch s.Kind {
	case site.Static:
		return "index.html", staticPage(root), true
	case site.PHP:
		return "index.php", phpPage("index.php", root), true
	case site.Node:
		if simpleFile(s.Entry, ".js", ".cjs", ".mjs") {
			return s.Entry, nodePage(s.Entry, root), true
		}
	case site.Python:
		if simpleFile(s.Entry, ".py") {
			return s.Entry, pythonPage(s.Entry, root), true
		}
	}
	return "", "", false
}

// defaultPageScript copies the page into the web root, as the site's user, only when the web root is empty. Anything a person put there
// first stays, and a site that is applied again gets no second page.
// Root opens the root-owned staging file before switching users. This also works
// when a restrictive root umask makes a newly created staging ancestor private.
func defaultPageScript(user, root, stage, dest string) string {
	return fmt.Sprintf(`root=%[2]s
[ -d "$root" ] && [ -z "$(ls -A "$root")" ] || exit 0
runuser -u %[1]s -- sh -c 'umask 022; set -C; cat > "$1"' sh %[4]s < %[3]s`, user, root, stage, dest)
}

// defaultPageStep is the step that gives a new site its welcome page, or false when the site gets none. It runs before the service of a
// node or python site starts, so that the start script exists.
func defaultPageStep(s site.Site) (installer.Step, bool) {
	name, content, ok := DefaultPage(s)
	if !ok {
		return installer.Step{}, false
	}
	stage := path.Join(PagesDir, string(s.Kind)+"-"+name)
	return installer.Step{Name: "welcome page", Actions: []installer.Action{
		installer.Run("install", "-d", "-m", "0755", "-o", "root", "-g", "root", PagesDir),
		installer.WriteFile(stage, content, 0o644),
		installer.Run("sh", "-c", defaultPageScript(s.User, s.Root, stage, path.Join(s.Root, name))),
	}}, true
}
