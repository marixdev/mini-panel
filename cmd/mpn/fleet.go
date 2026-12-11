package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"mpn/internal/approval"
	"mpn/internal/ctl"
	"mpn/internal/executor"
	"mpn/internal/fleet"
	"mpn/internal/hubweb"
	"mpn/internal/installer"
	"mpn/internal/monitor"
	"mpn/internal/update"
	"mpn/internal/webauth"
)

func fleetUsage() {
	fmt.Fprintln(os.Stderr, `usage: mpn fleet <command>
  on a machine:  join | leave | status | policy | agent
  on the hub:    hub install | hub keys | hub user | hub serve | hub add | hub code | hub servers | hub jobs | hub revoke`)
	os.Exit(2)
}

// runFleet is the fleet of RFC-001: a hub that manages other machines through an agent on each.
func runFleet(args []string) {
	if len(args) == 0 {
		fleetUsage()
	}
	switch args[0] {
	case "join":
		fleetJoin(args[1:])
	case "leave":
		fleetLeave(args[1:])
	case "status":
		fleetStatus(args[1:])
	case "policy":
		fleetPolicy(args[1:])
	case "agent":
		fleetAgent(args[1:])
	case "hub":
		runFleetHub(args[1:])
	default:
		fleetUsage()
	}
}

// agentConfig is /etc/mpn/fleet-agent.json: where the hub is and which key it shows.
type agentConfig struct {
	Hub  string `json:"hub"`
	Pin  string `json:"pin"`
	Node string `json:"node"`
}

const (
	agentKeyFile  = installer.FleetAgentDir + "/key.pem"
	agentCertFile = installer.FleetAgentDir + "/cert.pem"
	agentJournal  = installer.FleetAgentDir + "/agent.db"
)

// fleetJoin joins the hub of a join code, read from standard input so it never shows in ps.
func fleetJoin(args []string) {
	fs := flag.NewFlagSet("fleet join", flag.ExitOnError)
	_ = fs.Parse(args)
	requireLinuxRoot()
	if _, err := os.Stat(approval.DefaultTrustPath); err == nil {
		fail(errors.New("this machine is in a fleet already; run mpn fleet leave first"))
	}
	code, err := fleet.ReadCode(readSecret())
	fail(err)

	keyPEM, csrPEM, err := fleet.NewNodeKey(code.Node)
	fail(err)
	body, _ := json.Marshal(fleet.EnrollRequest{Secret: code.Secret, Node: code.Node, CSR: string(csrPEM)})
	client := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{Proxy: nil, TLSClientConfig: fleet.ClientTLS(code.Pin, nil)}}
	resp, err := client.Post(code.URL+"/fleet/v1/enroll", "application/json", bytes.NewReader(body))
	fail(err)
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != http.StatusOK {
		fail(fmt.Errorf("the hub refused: %s", strings.TrimSpace(string(raw))))
	}
	var er fleet.EnrollResponse
	fail(json.Unmarshal(raw, &er))
	cert, err := fleet.ParseCert([]byte(er.Cert))
	fail(err)
	if node, err := fleet.NodeOf(cert); err != nil || node != code.Node {
		fail(errors.New("the hub sent a certificate for another machine"))
	}

	keys := []approval.Key{{Role: approval.RoleOwner, Pub: code.Keys[0]}}
	if len(code.Keys) > 1 {
		keys = append(keys, approval.Key{Role: approval.RoleRecovery, Pub: code.Keys[1]})
	}
	trust, _ := json.MarshalIndent(approval.TrustFile{Version: 1, Node: code.Node, Keys: keys}, "", "  ")
	cfg, _ := json.MarshalIndent(agentConfig{Hub: code.URL, Pin: code.Pin, Node: code.Node}, "", "  ")
	plan := installer.FleetJoinPlan(string(trust)+"\n", string(ctl.MarshalPolicy(ctl.DefaultPolicy())), string(cfg)+"\n")
	// The key and the certificate go in before the agent starts; the folder is made by the plan, so they are written after its
	// first steps and before the units start.
	plan = withAgentFiles(plan, keyPEM, []byte(er.Cert))
	fail(executor.Apply(plan, &executor.OS{Out: os.Stderr}, os.Stderr))
	pub, _ := base64.StdEncoding.DecodeString(code.Keys[0])
	fmt.Printf("joined: node=%s key=%s\n", code.Node, approval.KeyID(pub))
}

func withAgentFiles(p installer.Plan, key, cert []byte) installer.Plan {
	acts := p[0].Actions
	at := 0
	for i, a := range acts {
		if a.Path == "/etc/mpn/fleet-trust.json" {
			at = i
		}
	}
	extra := []installer.Action{
		installer.WriteFile(agentKeyFile, string(key), 0o600),
		installer.WriteFile(agentCertFile, string(cert), 0o644),
		installer.Run("chown", installer.FleetAgentUser+":"+installer.FleetAgentUser, agentKeyFile, agentCertFile),
	}
	out := append([]installer.Action{}, acts[:at]...)
	out = append(out, extra...)
	out = append(out, acts[at:]...)
	return installer.Plan{{Name: p[0].Name, Actions: out}}
}

func fleetLeave(args []string) {
	fs := flag.NewFlagSet("fleet leave", flag.ExitOnError)
	_ = fs.Parse(args)
	requireLinuxRoot()
	fail(executor.Apply(installer.FleetLeavePlan(), &executor.OS{Out: os.Stderr}, os.Stderr))
	fmt.Println("this machine left its fleet; the hub sees it offline and can revoke it")
}

func fleetStatus(args []string) {
	fs := flag.NewFlagSet("fleet status", flag.ExitOnError)
	_ = fs.Parse(args)
	b, err := os.ReadFile(approval.DefaultTrustPath)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("this machine is not in a fleet")
		return
	}
	fail(err)
	var tf approval.TrustFile
	fail(json.Unmarshal(b, &tf))
	fmt.Printf("node: %s\n", tf.Node)
	if c, err := os.ReadFile(installer.FleetAgentConfig); err == nil {
		var cfg agentConfig
		if json.Unmarshal(c, &cfg) == nil {
			fmt.Printf("hub:  %s (key %s…)\n", cfg.Hub, cfg.Pin[:16])
		}
	}
	for _, k := range tf.Keys {
		pub, _ := base64.StdEncoding.DecodeString(k.Pub)
		fmt.Printf("approval key: %-8s %s\n", k.Role, approval.KeyID(pub))
	}
	if p, err := os.ReadFile(ctl.DefaultPolicyPath); err == nil {
		if g, err := ctl.ParsePolicy(p); err == nil {
			for _, name := range ctl.Groups {
				fmt.Printf("policy: %-8s %s\n", name, g[name])
			}
		}
	}
}

// fleetPolicy shows or changes what the hub may do on this machine. Only root at the machine can change it.
func fleetPolicy(args []string) {
	fs := flag.NewFlagSet("fleet policy", flag.ExitOnError)
	_ = fs.Parse(args)
	if fs.NArg() == 0 {
		fleetStatus(nil)
		return
	}
	requireLinuxRoot()
	b, err := os.ReadFile(ctl.DefaultPolicyPath)
	fail(err)
	groups, err := ctl.ParsePolicy(b)
	fail(err)
	for _, a := range fs.Args() {
		g, mode, ok := strings.Cut(a, "=")
		if !ok {
			fail(fmt.Errorf("write group=mode, such as destroy=local"))
		}
		groups[g] = mode
	}
	out := ctl.MarshalPolicy(groups)
	if _, err := ctl.ParsePolicy(out); err != nil {
		fail(err)
	}
	fail((&executor.OS{Out: os.Stderr}).WriteFile(ctl.DefaultPolicyPath, out, 0o644))
	fmt.Print(string(out))
}

// fleetAgent is the service of the agent (mpn-agent.service).
func fleetAgent(args []string) {
	fs := flag.NewFlagSet("fleet agent", flag.ExitOnError)
	socket := fs.String("socket", "/run/mpn/root.sock", "the socket of the root helper")
	_ = fs.Parse(args)
	c, err := os.ReadFile(installer.FleetAgentConfig)
	fail(err)
	var cfg agentConfig
	fail(json.Unmarshal(c, &cfg))
	cert, err := tls.LoadX509KeyPair(agentCertFile, agentKeyFile)
	fail(err)
	j, err := fleet.OpenJournal(agentJournal)
	fail(err)
	defer j.Close()
	// The agent measures the machine itself (it reads /proc, as the web panel does) and keeps nothing on disk: the hub keeps the history.
	mon := monitor.New(monitor.ProcSource, "")
	a := &fleet.Agent{HubURL: cfg.Hub, Pin: cfg.Pin, Cert: cert, Journal: j, Version: version, Log: log.Default(), Mon: mon,
		Call: func(r ctl.Request) (ctl.Response, error) { return ctl.Call(*socket, r, 25*time.Minute) }}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go mon.Run(ctx)
	_ = a.Run(ctx)
}

// ---- the hub ----

const (
	hubDB            = installer.FleetHubDir + "/hub.db"
	hubCACert        = installer.FleetHubDir + "/ca.pem"
	hubCAKey         = installer.FleetHubDir + "/ca.key"
	hubTLSCert       = installer.FleetHubDir + "/tls.pem"
	hubTLSKey        = installer.FleetHubDir + "/tls.key"
	hubDefaultListen = ":2620"
	hubDefaultWeb    = ":2621" // the pages of the hub, on a port of their own
)

func runFleetHub(args []string) {
	if len(args) == 0 {
		fleetUsage()
	}
	switch args[0] {
	case "install":
		hubInstall(args[1:])
	case "keys":
		hubKeys(args[1:])
	case "user":
		hubUser(args[1:])
	case "serve":
		hubServe(args[1:])
	case "code":
		hubCode(args[1:])
	case "add":
		hubAdd(args[1:])
	case "servers":
		hubServers(args[1:])
	case "revoke":
		hubRevoke(args[1:])
	case "jobs":
		hubJobs(args[1:])
	default:
		fleetUsage()
	}
}

func hubInstall(args []string) {
	fs := flag.NewFlagSet("fleet hub install", flag.ExitOnError)
	listen := fs.String("listen", hubDefaultListen, "address of the agents' endpoint")
	_ = fs.Parse(args)
	requireLinuxRoot()
	f, err := os.Open("/proc/meminfo")
	fail(err)
	err = fleet.CheckHubMemory(f)
	f.Close()
	fail(err)
	fail(executor.Apply(installer.FleetHubPlan(*listen), &executor.OS{Out: os.Stderr}, os.Stderr))
	fmt.Println("the hub runs; make the approval keys with: sudo -u mpn-hub mpn fleet hub keys")
}

// hubPaths lets the commands of the hub run against another folder in tests and development.
func hubPath(dir, file string) string { return filepath.Join(dir, filepath.Base(file)) }

func openHub(dir string) *fleet.HubStore {
	st, err := fleet.OpenHubStore(hubPath(dir, hubDB))
	fail(err)
	return st
}

// hubKeys makes the owner's approval key and the recovery key. The passphrase comes on standard input; the recovery key is printed
// once and never kept.
func hubKeys(args []string) {
	fs := flag.NewFlagSet("fleet hub keys", flag.ExitOnError)
	dir := fs.String("dir", installer.FleetHubDir, "folder of the hub")
	_ = fs.Parse(args)
	st := openHub(*dir)
	defer st.Close()
	if _, _, err := st.ApprovalKeys(); err == nil {
		fail(errors.New("the hub has its approval keys already"))
	}
	pass := readSecret()
	params := approval.Calibrate(time.Second)
	sealed, pub, err := approval.NewSealedKey([]byte(pass), params)
	fail(err)
	sb, _ := json.Marshal(sealed)
	recoveryPub, recoverySeed, err := approval.NewRecoveryKey()
	fail(err)
	now := time.Now()
	fail(st.AddApprovalKey(approval.KeyID(pub), approval.RoleOwner, base64.StdEncoding.EncodeToString(pub), string(sb), now))
	// Only the public half of the recovery key is kept; its private half is printed once.
	fail(st.AddApprovalKey(approval.KeyID(recoveryPub), approval.RoleRecovery, base64.StdEncoding.EncodeToString(recoveryPub), "", now))
	fmt.Printf("owner key:    %s (Argon2id %d MiB, %d passes)\n", approval.KeyID(pub), params.Memory>>10, params.Time)
	fmt.Printf("recovery key: %s\n", approval.KeyID(recoveryPub))
	fmt.Println("Write down the recovery key below and keep it offline. It is shown only this once:")
	fmt.Println(recoverySeed)
}

func hubServe(args []string) {
	fs := flag.NewFlagSet("fleet hub serve", flag.ExitOnError)
	listen := fs.String("listen", hubDefaultListen, "address of the agents' endpoint")
	web := fs.String("web", "", "address of the pages of the hub (for example :2621); empty serves no pages")
	dir := fs.String("dir", installer.FleetHubDir, "folder of the hub")
	var names hostList
	fs.Var(&names, "name", "name of the hub in its certificate, repeat for several")
	_ = fs.Parse(args)
	st := openHub(*dir)
	defer st.Close()
	// Jobs left open by the hub's last run: never sent ones expire, sent ones are unknown until their machine says.
	fail(st.RecoverJobs(time.Now()))
	ca := loadOrMakeCA(*dir)
	tlsCert := loadOrMakeServerCert(*dir, names)
	h := &fleet.Hub{Store: st, CA: ca, Log: log.Default()}
	srv := &http.Server{
		Addr:              *listen,
		Handler:           h.Handler(),
		TLSConfig:         ca.ServerTLS(tlsCert, st.Revoked),
		ReadHeaderTimeout: 10 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	leaf, _ := fleet.ParseCert(mustRead(hubPath(*dir, hubTLSCert)))
	log.Printf("hub: agents on %s, key %s", *listen, fleet.PinOf(leaf))
	if *web != "" {
		ui := hubweb.New(h, *dir)
		ui.Sessions.File = ""
		wsrv := &http.Server{
			Addr:              *web,
			Handler:           ui.Handler(),
			TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{tlsCert}},
			ReadHeaderTimeout: 10 * time.Second,
			MaxHeaderBytes:    16 << 10,
		}
		go func() { log.Printf("hub: pages on %s", *web); fail(wsrv.ListenAndServeTLS("", "")) }()
	}
	fail(srv.ListenAndServeTLS("", ""))
}

// hubUser makes the account of the owner of the pages of the hub: the name and the password come on standard input (two lines), so
// they are not in a command line. With -2fa it also prints the secret of an authenticator app, once.
func hubUser(args []string) {
	fs := flag.NewFlagSet("fleet hub user", flag.ExitOnError)
	dir := fs.String("dir", installer.FleetHubDir, "folder of the hub")
	name := fs.String("name", "owner", "name of the account")
	twofa := fs.Bool("2fa", false, "also turn on the two-step sign-in and print its secret")
	_ = fs.Parse(args)
	pw := readSecret()
	if len(pw) < webauth.MinPasswordLen || len(pw) > 256 {
		fail(fmt.Errorf("the password needs between %d and 256 characters, on standard input", webauth.MinPasswordLen))
	}
	if !webauth.ValidUserName(*name) {
		fail(errors.New("the name is not valid"))
	}
	hash, err := webauth.Hash(pw)
	fail(err)
	acct := webauth.Account{User: *name, Hash: hash}
	secret := ""
	if *twofa {
		secret, err = webauth.NewTOTPSecret()
		fail(err)
		acct.TOTP = secret
	}
	path := hubPath(*dir, hubweb.AccountFile)
	fail(webauth.SaveAccount(path, acct, -1, -1))
	fmt.Printf("account %q is ready; sign in at the pages of the hub\n", *name)
	if secret != "" {
		fmt.Println("secret of the authenticator app (shown once):", webauth.GroupSecret(secret))
	}
}

func mustRead(p string) []byte {
	b, err := os.ReadFile(p)
	fail(err)
	return b
}

func loadOrMakeCA(dir string) *fleet.CA {
	certP, keyP := hubPath(dir, hubCACert), hubPath(dir, hubCAKey)
	if c, err := os.ReadFile(certP); err == nil {
		ca, err := fleet.LoadCA(c, mustRead(keyP))
		fail(err)
		return ca
	}
	ca, c, k, err := fleet.NewCA(fleet.NewID())
	fail(err)
	fail(os.WriteFile(keyP, k, 0o600))
	fail(os.WriteFile(certP, c, 0o644))
	return ca
}

func loadOrMakeServerCert(dir string, names []string) tls.Certificate {
	certP, keyP := hubPath(dir, hubTLSCert), hubPath(dir, hubTLSKey)
	if _, err := os.Stat(certP); err != nil {
		c, k, err := fleet.NewServerCert(names)
		fail(err)
		fail(os.WriteFile(keyP, k, 0o600))
		fail(os.WriteFile(certP, c, 0o644))
	}
	cert, err := tls.LoadX509KeyPair(certP, keyP)
	fail(err)
	return cert
}

// hubJoinCode records a new machine and writes its join code.
func hubJoinCode(st *fleet.HubStore, dir, url, label string) (fleet.JoinCode, error) {
	owner, recovery, err := st.ApprovalKeys()
	if err != nil {
		return fleet.JoinCode{}, err
	}
	leaf, err := fleet.ParseCert(mustRead(hubPath(dir, hubTLSCert)))
	if err != nil {
		return fleet.JoinCode{}, err
	}
	node, secret, err := st.NewEnrollment(label, time.Now())
	if err != nil {
		return fleet.JoinCode{}, err
	}
	keys := []string{owner}
	if recovery != "" {
		keys = append(keys, recovery)
	}
	return fleet.JoinCode{URL: url, Pin: fleet.PinOf(leaf), Secret: secret, Node: node, Keys: keys}, nil
}

// hubCode prints a join code for the fallback: a person pastes it into mpn fleet join on the machine.
func hubCode(args []string) {
	fs := flag.NewFlagSet("fleet hub code", flag.ExitOnError)
	dir := fs.String("dir", installer.FleetHubDir, "folder of the hub")
	url := fs.String("url", "", "address the machines reach the hub at, https://name-or-ip:2620")
	label := fs.String("label", "", "name of the machine on the hub")
	_ = fs.Parse(args)
	st := openHub(*dir)
	defer st.Close()
	c, err := hubJoinCode(st, *dir, *url, *label)
	fail(err)
	if _, err := fleet.ReadCode(c.Encode()); err != nil {
		fail(err)
	}
	fmt.Fprintf(os.Stderr, "valid for %s; on the machine run: sudo mpn fleet join   and paste:\n", fleet.EnrollValid)
	fmt.Println(c.Encode())
}

// hubAdd adds a machine by its address and a root or sudo password: the hub logs in once over SSH, installs the agent when mpn is
// not there, and joins it. The password is read from standard input, used for this session only, and kept nowhere. The host key must
// be confirmed: the first run prints it and stops; the second passes it with -host-key.
func hubAdd(args []string) {
	fs := flag.NewFlagSet("fleet hub add", flag.ExitOnError)
	dir := fs.String("dir", installer.FleetHubDir, "folder of the hub")
	url := fs.String("url", "", "address the machine reaches the hub at, https://name-or-ip:2620")
	label := fs.String("label", "", "name of the machine on the hub")
	host := fs.String("host", "", "address of the server")
	port := fs.Int("port", 22, "SSH port of the server")
	user := fs.String("user", "root", "account to log in with: root, or one that can sudo")
	hostKey := fs.String("host-key", "", "SHA256 fingerprint of the server's host key, as the first run printed it")
	_ = fs.Parse(args)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	t := fleet.Target{Host: *host, Port: *port, User: *user}
	if *hostKey == "" {
		fp, err := fleet.ScanHostKey(ctx, t)
		fail(err)
		fmt.Printf("host key of %s: %s\n", *host, fp)
		fmt.Println("Compare it with the server's own (ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub), then run again with -host-key", fp)
		return
	}
	t.HostKey = *hostKey
	pass := readSecret()
	t.Password = pass
	say := func(f string, a ...any) { fmt.Fprintf(os.Stderr, "==> "+f+"\n", a...) }

	// One login per run, and no retry: a wrong password ends the command, so it never feeds fail2ban on the server.
	c, err := fleet.Login(ctx, t)
	fail(err)
	defer c.Close()
	facts, err := fleet.Preflight(ctx, c, pass)
	fail(err)
	say("server: %s %s %s, %d MiB, mpn %q", facts.OSID, facts.OSVersion, facts.Arch, facts.MemKiB/1024, facts.Installed)
	fail(facts.Check())
	run := fleet.Runner{Client: c, Password: pass, Root: facts.Root, NoPass: facts.SudoNoPass}

	if facts.Installed == "" {
		asset, err := fleet.AssetFor(facts.Arch)
		fail(err)
		rel := latestCheckedRelease(ctx, asset)
		say("installing the agent: mpn %s, signature checked here, SHA-256 checked on the server", rel.Version)
		script, err := fleet.InstallScript(rel)
		fail(err)
		out, err := run.Run(ctx, script, nil)
		if err != nil {
			fail(fmt.Errorf("installing failed: %v\n%s", err, tail(out)))
		}
	}
	st := openHub(*dir)
	defer st.Close()
	code, err := hubJoinCode(st, *dir, *url, *label)
	fail(err)
	say("joining %s as %s", *host, code.Node)
	out, err := run.Run(ctx, fleet.JoinScript, []byte(code.Encode()+"\n"))
	if err != nil {
		fail(fmt.Errorf("mpn fleet join failed: %v\n%s", err, tail(out)))
	}
	node, key, err := fleet.ParseJoined(out)
	fail(err)
	if node != code.Node {
		fail(errors.New("the server joined as another machine"))
	}
	say("joined; the server trusts approval key %s (check with: mpn fleet status on the server)", key)
}

// latestCheckedRelease reads the newest release and checks its SHA256SUMS with the release key built into this program.
func latestCheckedRelease(ctx context.Context, asset string) fleet.Release {
	tag, err := latestTag(ctx)
	fail(err)
	base := "https://github.com/" + update.Repo + "/releases/download/v" + tag + "/"
	sums, err := fetch(ctx, base+"SHA256SUMS", 64<<10)
	fail(err)
	sig, err := fetch(ctx, base+"SHA256SUMS.minisig", 4<<10)
	fail(err)
	rel, err := fleet.CheckRelease(update.ReleaseKey, sums, sig, asset)
	fail(err)
	if rel.Version != tag {
		fail(fmt.Errorf("the signature is for %s, not %s", rel.Version, tag))
	}
	return rel
}

func tail(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > 20 {
		lines = lines[len(lines)-20:]
	}
	return strings.Join(lines, "\n")
}

func hubServers(args []string) {
	fs := flag.NewFlagSet("fleet hub servers", flag.ExitOnError)
	dir := fs.String("dir", installer.FleetHubDir, "folder of the hub")
	_ = fs.Parse(args)
	st := openHub(*dir)
	defer st.Close()
	nodes, err := st.Nodes()
	fail(err)
	for _, n := range nodes {
		seen := "never"
		if n.LastSeen > 0 {
			seen = time.Since(time.Unix(n.LastSeen, 0)).Round(time.Second).String() + " ago"
		}
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\n", n.ID, n.Label, n.State, n.Version, n.OS, seen)
	}
}

// hubJobs lists the newest jobs, of one machine with -node.
func hubJobs(args []string) {
	fs := flag.NewFlagSet("fleet hub jobs", flag.ExitOnError)
	dir := fs.String("dir", installer.FleetHubDir, "folder of the hub")
	node := fs.String("node", "", "only the jobs of this machine")
	limit := fs.Int("n", 50, "how many")
	_ = fs.Parse(args)
	st := openHub(*dir)
	defer st.Close()
	jobs, err := st.Jobs(*node, *limit)
	fail(err)
	for _, j := range jobs {
		signed := "-"
		if j.SignedBy != "" {
			signed = j.SignedBy
		}
		fmt.Printf("%s\t%s\t%s\t%-10s\t%s\t%s\n", time.Unix(j.CreatedAt, 0).Format(time.DateTime), j.ID, j.Node, j.State, j.Op, signed)
	}
}

func hubRevoke(args []string) {
	fs := flag.NewFlagSet("fleet hub revoke", flag.ExitOnError)
	dir := fs.String("dir", installer.FleetHubDir, "folder of the hub")
	_ = fs.Parse(args)
	if fs.NArg() != 1 || !fleet.ValidNode(fs.Arg(0)) {
		fail(errors.New("usage: mpn fleet hub revoke <node>"))
	}
	st := openHub(*dir)
	defer st.Close()
	fail(st.SetNodeState(fs.Arg(0), "revoked", time.Now()))
	fmt.Println("revoked; its certificates no longer connect")
}
