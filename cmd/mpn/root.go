package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"os/user"
	"runtime"
	"strconv"
	"strings"
	"time"

	"mpn/internal/approval"
	"mpn/internal/ctl"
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
	sockGroup := fs.String("socket-group", "", "the group that owns the socket; the web account's group when empty")
	agentUser := fs.String("agent-user", "", "the account of mpn agent (fleet); empty when this machine is not in a fleet")
	policyPath := fs.String("fleet-policy", ctl.DefaultPolicyPath, "what the agent may do (fleet)")
	trustPath := fs.String("fleet-trust", approval.DefaultTrustPath, "whose approvals count (fleet)")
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
	group := g.Name
	if *sockGroup != "" {
		group = *sockGroup
	}
	allowed := []uint32{uint32(uid)}
	var agentUID uint32
	if *agentUser != "" {
		a, err := user.Lookup(*agentUser)
		fail(err)
		n, err := strconv.ParseUint(a.Uid, 10, 32)
		fail(err)
		if n == 0 || n == uid {
			fail(errors.New("the agent account must be its own account, not root or the web account"))
		}
		agentUID = uint32(n)
		allowed = append(allowed, agentUID)
		log.Printf("fleet: requests of %s (uid %d) follow %s", *agentUser, agentUID, *policyPath)
	}
	l, err := ctl.Listen(*sock, group)
	fail(err)
	srv := &ctl.Server{
		Runner:   ctl.ExecRunner{Binary: "/usr/local/bin/mpn", Max: 256 << 10},
		Allow:    ctl.AllowUIDs(allowed...),
		AgentUID: agentUID,
		Policy:   func() (*ctl.Policy, error) { return ctl.LoadPolicy(*policyPath, *trustPath) },
		Nonces:   &approval.Nonces{},
		Peer:     ctl.PeerUID,
		Timeout:  20 * time.Minute,
		Audit:    auditWriter(*db),
		Log: func(argv []string, err error) {
			if err != nil {
				log.Printf("failed: mpn %s: %v", strings.Join(argv, " "), err)
				return
			}
			log.Printf("ok: mpn %s", strings.Join(argv, " "))
		},
	}
	go pruneAuditDaily(*db)
	log.Printf("listening on %s for user %s (uid %d)", *sock, *webUser, uid)
	fail(srv.Serve(l))
}
