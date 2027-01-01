package main

import (
	"errors"
	"flag"
	"log"
	"mpn/internal/resourceprofile"
	"os"
	"os/user"
	"runtime"
	"strconv"
	"strings"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/distro"
	"mpn/internal/panelkey"
)

// runRoot is the privileged half of the web panel. It listens on a unix socket that only the web user can open, and it
// runs a request only if ctl.Request.Argv accepts it, by starting this same binary with the checked arguments. It does
// not serve HTTP and reads nothing from the network.
func runRoot(args []string) {
	fs := flag.NewFlagSet("root", flag.ExitOnError)
	sock := fs.String("socket", "/run/mpn/root.sock", "unix socket to listen on")
	webUser := fs.String("web-user", "mpn-web", "the only account allowed to send requests; its group owns the socket")
	db := fs.String("db", defaultDB, "the mpn database, which holds the activity log")
	_ = fs.Parse(args)
	if runtime.GOOS != "linux" || os.Geteuid() != 0 {
		fail(errors.New("the root helper needs Linux and root"))
	}
	u, err := user.Lookup(*webUser)
	fail(err)
	uid, err := strconv.ParseUint(u.Uid, 10, 32)
	fail(err)
	if uid == 0 {
		fail(errors.New("the web account must not be root"))
	}
	g, err := user.LookupGroupId(u.Gid)
	fail(err)
	gid, err := strconv.Atoi(u.Gid)
	fail(err)
	created, err := panelkey.Ensure(panelkey.Default, int(uid), gid)
	fail(err)
	if created {
		log.Printf("made the SSH key pair of the web panel; sites with a login need it installed again (mpn site access -panelkey)")
	}
	l, err := ctl.Listen(*sock, g.Name)
	fail(err)
	srv := &ctl.Server{
		Runner:  ctl.ExecRunner{Binary: "/usr/local/bin/mpn", Max: 256 << 10},
		Allow:   ctl.AllowUIDs(uint32(uid)),
		Peer:    ctl.PeerUID,
		Timeout: 20 * time.Minute,
		Audit:   auditWriter(*db),
		Log: func(argv []string, err error) {
			if err != nil {
				log.Printf("failed: mpn %s: %v", strings.Join(argv, " "), err)
				return
			}
			log.Printf("ok: mpn %s", strings.Join(argv, " "))
		},
	}
	profile := resourceprofile.Detect()
	srv.AllowRequest = func(req ctl.Request) bool { return ctl.ResourceAllowed(profile, req) }
	// Do not expose unported mutating commands on the experimental platform.
	if distro.HostFamily() == distro.Alpine {
		srv.AllowOperation = alpineRootOperation
	}
	go pruneAuditDaily(*db)
	log.Printf("listening on %s for user %s (uid %d)", *sock, *webUser, uid)
	fail(srv.Serve(l))
}

// Alpine keeps an explicit allowlist until all platform operations are ported.
func alpineRootOperation(op string) bool {
	switch op {
	case "mail.webmail", "mail.ssl", "mail.status", "mail.records", "mail.enable", "mail.disable", "mail.domainadd", "mail.domaindel", "mail.boxadd", "mail.boxpasswd", "mail.boxquota", "mail.boxdel", "mail.aliasset", "mail.aliasdel",
		"panel.update", "panel.updatecheck", "panel.uninstall", "services.status", "services.control", "services.install", "services.remove", "site.cache", "site.cacheinfo", "site.list", "site.add", "site.apply", "site.info", "site.set", "site.extensions", "site.kind", "site.remove", "site.access", "site.panelkey", "db.list", "db.pma", "db.pmadrop", "db.adminer", "db.adminerdrop", "db.sqlite.list", "db.sqlite.browse", "db.sqlite.create", "db.sqlite.restore", "db.sqlite.remove", "db.sqlite.cell", "db.sqlite.edit", "db.sqlite.manager.read", "db.sqlite.manager.write", "db.add", "db.passwd", "db.remove", "app.install", "wp.status", "wp.run", "wp.search", "site.ssl", "site.sslcustom", "site.csr", "site.sslinfo", "site.ssloff", "site.sslredirect", "site.speed", "backup.list", "backup.create", "backup.restore", "backup.keepinfo", "backup.keep", "backup.prune", "backup.local", "backup.localinfo", "cloud.status", "cloud.connect", "cloud.configure", "cloud.oauthstart", "cloud.oauthfinish", "cloud.finish", "cloud.disconnect", "cloud.enable", "cloud.sync", "cloud.list", "cloud.fetch", "audit.list", "audit.note", "localdns.status", "localdns.enable", "localdns.disable", "localdns.change", "localdns.agent-enroll", "security.status", "security.waf", "security.f2b", "security.unban", "firewall.status", "firewall.enable", "firewall.disable", "firewall.add", "firewall.del", "scan.status", "scan.enable", "scan.disable", "scan.run", "scan.ignore":
		return true
	}
	return false
}
