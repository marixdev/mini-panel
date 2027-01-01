package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"mpn/internal/resourceprofile"
	"os"
	"os/exec"
	"strings"
	"time"

	"mpn/internal/distro"
	"mpn/internal/firewall"
	"mpn/internal/installer"
	"mpn/internal/mail"
	"mpn/internal/store"
	"mpn/internal/svcport"
)

func mailUsage() {
	fmt.Fprintln(os.Stderr, "usage: mpn mail <status|enable|disable|ssl|webmail|autoconfig|records|domain-add|domain-del|box-add|box-del|box-passwd|box-quota|alias-set|alias-del> [flags]   (add -h for the flags)")
	os.Exit(2)
}

// mailFirewallComment marks the firewall rules that belong to the mail server, so turning mail off removes exactly those. The web mail
// has a comment of its own, because it can be turned off while the mail server stays on.
const (
	mailFirewallComment = "mpn-mail"
	webmailFirewallTag  = "mpn-mail-web"
	settingWebmail      = "mail_webmail" // "on" or "off"
)

// mailWebInfo is the part of the status that is about the web mail.
type mailWebInfo struct {
	Public    bool   `json:"public"`
	On        bool   `json:"on"`        // a person turned it on
	Installed bool   `json:"installed"` // the program is on the machine
	Active    bool   `json:"active"`    // the socket that starts it is open
	Port      int    `json:"port"`      // where it is reached; 0 when the panel's port is unknown
	URL       string `json:"url"`       // its address without a port, on the name of the mail host, when nginx serves it there
}

func panelPortOf() int {
	if distro.HostFamily() == distro.Alpine {
		if fileExists("/etc/nginx/http.d/01-mpn-panel-lab.conf") {
			return 2610
		}
		return 0
	}
	if p := listenPorts(panelNginx); len(p) > 0 {
		return p[0]
	}
	return 0
}

func currentWebmail(st *store.Store) mailWebInfo {
	v, _ := st.Setting(settingWebmail, "off")
	w := mailWebInfo{On: v == "on", Installed: fileExists(mail.WebmailBinary)}
	if panelPortOf() > 0 {
		w.Port = webmailPortOf(st)
	}
	if in := frontInput(st); distro.HostFamily() != distro.Alpine && in.Domain != "" && in.Webmail { // the panel's name serves it under /webmail/, with no port
		w.URL = "https://" + in.Domain + "/webmail/"
	}
	if distro.HostFamily() == distro.Alpine {
		w.Active = exec.Command("rc-service", "mpn-mail", "status").Run() == nil
		w.Public = mail.AlpineWebmailPublic(w.Port)
		if w.Port > 0 && !w.Public {
			w.URL = fmt.Sprintf("https://127.0.0.1:%d", w.Port)
		}
		return w
	}
	w.Active = out(3*time.Second, "systemctl", "is-active", "mpn-mail.socket") == "active"
	return w
}

// webmailFirewall opens or closes the port of the web mail, the way mailFirewallOpen does for the mail ports. The panel's own ports
// are always open; this one is not, so with the firewall on it needs a rule.
func webmailFirewall(st *store.Store, open bool, port int) error {
	rules, err := st.FirewallRules()
	if err != nil {
		return err
	}
	for _, r := range rules {
		if r.Comment == webmailFirewallTag {
			if err := st.DeleteFirewallRule(r.ID); err != nil {
				return err
			}
		}
	}
	if open && port > 0 {
		r := firewall.Rule{Action: firewall.Allow, Proto: "tcp", Port: fmt.Sprint(port), Comment: webmailFirewallTag}
		if _, err := st.AddFirewallRule(r); err != nil && !errors.Is(err, store.ErrExists) {
			return err
		}
	}
	return mailFirewallReload(st)
}

type mailDomainInfo struct {
	Name      string        `json:"name"`
	HasKey    bool          `json:"has_key"`
	Mailboxes int           `json:"mailboxes"`
	Aliases   int           `json:"aliases"`
	Records   []mail.Record `json:"records"`
}

type mailBoxInfo struct {
	Address string `json:"address"`
	QuotaMB int    `json:"quota_mb"`
}

type mailAliasInfo struct {
	Address string   `json:"address"`
	Targets []string `json:"targets"`
}

// mailStatus is the answer of "mpn mail status -json". Passwords, hashes and private keys are never part of it.
type mailStatus struct {
	On        bool             `json:"on"`
	Host      string           `json:"host"`
	Installed bool             `json:"installed"`
	Services  map[string]bool  `json:"services"` // name -> running
	Ports     []int            `json:"ports"`
	Cert      mailCertInfo     `json:"cert"`
	Webmail   mailWebInfo      `json:"webmail"`
	Domains   []mailDomainInfo `json:"domains"`
	Mailboxes []mailBoxInfo    `json:"mailboxes"`
	Aliases   []mailAliasInfo  `json:"aliases"`
}

func mailInstalled() bool {
	return fileExists("/usr/sbin/postfix") && fileExists("/usr/sbin/dovecot") && fileExists("/usr/sbin/opendkim")
}

func currentMail(st *store.Store) mailStatus {
	on, _ := st.MailOn()
	host, _ := st.MailHost()
	s := mailStatus{On: on, Host: host, Installed: mailInstalled(), Services: map[string]bool{}, Ports: mail.PublicPorts,
		Domains: []mailDomainInfo{}, Mailboxes: []mailBoxInfo{}, Aliases: []mailAliasInfo{}}
	s.Webmail = currentWebmail(st)
	if s.Installed {
		s.Cert = currentMailCert(st, host)
		for _, svc := range []string{"postfix", "dovecot", "opendkim"} {
			if distro.HostFamily() == distro.Alpine {
				name := svc
				if svc == "opendkim" {
					name = "mpn-opendkim"
				}
				s.Services[svc] = exec.Command("rc-service", name, "status").Run() == nil
			} else {
				s.Services[svc] = out(3*time.Second, "systemctl", "is-active", svc) == "active"
			}
		}
	}
	doms, _ := st.MailDomains()
	var senderIPv4 string
	if len(doms) > 0 {
		if ips := publicIPv4s(); len(ips) == 1 {
			senderIPv4 = ips[0]
		}
	}
	for _, d := range doms {
		info := mailDomainInfo{Name: d.Name, HasKey: d.HasKey, Mailboxes: d.Mailboxes, Aliases: d.Aliases, Records: []mail.Record{}}
		if d.HasKey && host != "" {
			if key, err := st.MailDKIMKey(d.Name); err == nil {
				if txt, err := mail.DKIMTextFromPrivate(key); err == nil {
					info.Records = mail.Records(d.Name, host, mail.DefaultSelector, txt, senderIPv4)
				}
			}
		}
		s.Domains = append(s.Domains, info)
	}
	boxes, _ := st.Mailboxes("")
	for _, b := range boxes {
		s.Mailboxes = append(s.Mailboxes, mailBoxInfo{Address: b.Address, QuotaMB: b.QuotaMB})
	}
	aliases, _ := st.MailAliases("")
	for _, a := range aliases {
		s.Aliases = append(s.Aliases, mailAliasInfo{Address: a.Address, Targets: a.Targets})
	}
	return s
}

// readMailPassword takes the password of a mailbox from standard input, one line, and checks it. It never comes from an argument.
func readMailPassword() string {
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	pw := strings.TrimRight(line, "\r\n")
	if pw == "" {
		fail(errors.New("no password on standard input"))
	}
	fail(mail.ValidPassword(pw))
	return pw
}

// mailFirewallOpen adds the rules for the mail ports (a rule that exists is left alone) and, when the firewall is on, loads them.
func mailFirewallOpen(st *store.Store) error {
	for _, p := range mail.PublicPorts {
		r := firewall.Rule{Action: firewall.Allow, Proto: "tcp", Port: fmt.Sprint(p), Comment: mailFirewallComment}
		if _, err := st.AddFirewallRule(r); err != nil && !errors.Is(err, store.ErrExists) {
			return err
		}
	}
	return mailFirewallReload(st)
}

// mailFirewallClose removes only the rules the mail server added.
func mailFirewallClose(st *store.Store) error {
	rules, err := st.FirewallRules()
	if err != nil {
		return err
	}
	for _, r := range rules {
		if r.Comment == mailFirewallComment {
			if err := st.DeleteFirewallRule(r.ID); err != nil {
				return err
			}
		}
	}
	return mailFirewallReload(st)
}

func mailFirewallReload(st *store.Store) error {
	if on, _ := st.FirewallOn(); !on {
		return nil
	}
	rules, err := st.FirewallRules()
	if err != nil {
		return err
	}
	return runPlanQuiet(loadPlan(rules))
}

// mailApplyState writes the files from the stored state and makes the servers read them. It does nothing while mail is off, because
// then nothing is installed and the state is only kept for when it is turned on.
func mailApplyState(st *store.Store) error {
	on, _ := st.MailOn()
	if !on {
		return nil
	}
	state, err := st.MailState()
	if err != nil {
		return err
	}
	state.Dovecot24 = dovecot24()
	plan, err := mail.UpdatePlan(state)
	if distro.HostFamily() == distro.Alpine {
		plan, err = mail.AlpineMailSetupPlan(state)
	}
	if err != nil {
		return err
	}
	return runPlanQuiet(plan)
}

func printPlans(plans ...installer.Plan) {
	for _, p := range plans {
		fmt.Print(p)
	}
}

// runMail manages the mail server: Postfix, Dovecot and OpenDKIM. Nothing is installed until a person turns mail on; turning it off
// stops the servers and keeps every mailbox, key and list.
func runMail(args []string) {
	if len(args) == 0 {
		mailUsage()
	}
	sub := args[0]
	fs := flag.NewFlagSet("mail "+sub, flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	asJSON := fs.Bool("json", false, "status: print JSON")
	host := fs.String("host", "", "enable: the name of this machine as a mail server, such as mail.example.com")
	domain := fs.String("domain", "", "the mail domain")
	address := fs.String("address", "", "the mailbox or alias address")
	targets := fs.String("targets", "", "alias-set: the addresses its mail goes to, separated by commas")
	webPublic := fs.Bool("public", true, "Alpine webmail: bind HTTPS to public interfaces; false keeps it on loopback")
	webOn := fs.Bool("on", true, "webmail: turn the web mail on (false turns it off)")
	binary := fs.String("binary", "", "webmail: install the program from this file on the machine instead of downloading it (the checksum is still checked)")
	email := fs.String("email", "", "ssl: contact address for Let's Encrypt (optional)")
	staging := fs.Bool("staging", false, "ssl: use the Let's Encrypt test CA (for trials; mail clients do not trust the result)")
	quota := fs.Int("quota", 0, "box-add, box-quota: size limit in MB, 0 for none")
	purge := fs.Bool("purge", false, "domain-del, box-del: also delete the stored mail")
	apply := fs.Bool("apply", false, "change this machine (Linux, root); otherwise only check")
	_ = fs.Parse(args[1:])
	if distro.HostFamily() == distro.Alpine {
		if *apply && sub != "disable" && resourceprofile.Detect().Limited() {
			fail(errors.New("mail requires the full memory profile"))
		}
	}
	st := openStore(*db)
	defer st.Close()

	switch sub {
	case "status":
		s := currentMail(st)
		if *asJSON {
			printJSON(s)
			return
		}
		fmt.Printf("mail: on %v, host %q, installed %v, services %v\n", s.On, s.Host, s.Installed, s.Services)
		for _, d := range s.Domains {
			fmt.Printf("domain %s\tmailboxes %d\taliases %d\tdkim %v\n", d.Name, d.Mailboxes, d.Aliases, d.HasKey)
		}
		return

	case "autoconfig":
		on, err := st.MailOn()
		fail(err)
		if !on {
			fail(errors.New("mail-off: turn mail on first"))
		}
		state, err := st.MailState()
		fail(err)
		if *apply {
			if *domain != "" {
				fail(errors.New("-apply refreshes all mail domains; omit -domain"))
			}
			requireLinuxRoot()
			plan, err := mail.AutoconfigPlan(state)
			fail(err)
			fail(runPlanQuiet(plan))
			fail(syncMailDiscovery(st))
			return
		}
		fail(mail.ValidDomain(*domain))
		for _, d := range state.Domains {
			if d == *domain {
				text, err := mail.AutoconfigXML(d, state.Host)
				fail(err)
				fmt.Print(text)
				return
			}
		}
		fail(fmt.Errorf("the domain %s is not set up for mail", *domain))

	case "records":
		fail(mail.ValidDomain(*domain))
		s := currentMail(st)
		for _, d := range s.Domains {
			if d.Name == *domain {
				if *asJSON {
					printJSON(d.Records)
					return
				}
				for _, r := range d.Records {
					fmt.Printf("%s\t%s\t%s\n", r.Type, r.Name, r.Value)
				}
				return
			}
		}
		fail(fmt.Errorf("the domain %s is not set up for mail", *domain))

	case "cf-detect":
		fail(mail.ValidDomain(*domain))
		d, err := cfDetect(*domain)
		fail(err)
		if *asJSON {
			printJSON(d)
			return
		}
		fmt.Printf("cloudflare: %v (zone %q)\n", d.Cloudflare, d.Zone)

	case "cf-add":
		fail(mail.ValidDomain(*domain))
		cfAdd(st, *domain, *apply, *asJSON)

	case "enable":
		h := *host
		if h == "" {
			h, _ = st.MailHost()
		}
		fail(mail.ValidDomain(h))
		if h == "localhost" {
			fail(errors.New("the mail host needs a real name"))
		}
		if !*apply {
			pk, err := mail.PackagesPlan(h)
			if distro.HostFamily() == distro.Alpine {
				pk, err = mail.AlpineMailPackagesPlan(h)
			}
			fail(err)
			state, _ := st.MailState()
			state.Host = h
			state.Dovecot24 = dovecot24()
			setup, err := mail.SetupPlan(state)
			if distro.HostFamily() == distro.Alpine {
				setup, err = mail.AlpineMailSetupPlan(state)
			}
			fail(err)
			printPlans(pk, setup)
			fmt.Printf("# checked only. Mail would open ports %v. Add -apply to install and start it.\n", mail.PublicPorts)
			return
		}
		requireLinuxRoot()
		if distro.HostFamily() == distro.Alpine {
			fail(alpineMailOwnership(true))
		}
		fail(st.SetMailHost(h))
		// The packages step removes Exim, Sendmail and OpenSMTPD first (see mail.ConflictingPackages).
		pk, err := mail.PackagesPlan(h)
		if distro.HostFamily() == distro.Alpine {
			pk, err = mail.AlpineMailPackagesPlan(h)
		}
		fail(err)
		fail(runPlanQuiet(pk))
		if c := conflictingMTA(); c != "" {
			fail(fmt.Errorf("mail-conflict: %s is still running on port 25 after the packages were removed; remove it by hand", c))
		}
		state, err := st.MailState()
		fail(err)
		state.Dovecot24 = dovecot24() // known only now that Dovecot is installed
		setup, err := mail.SetupPlan(state)
		if distro.HostFamily() == distro.Alpine {
			setup, err = mail.AlpineMailSetupPlan(state)
		}
		fail(err)
		if err := runPlanQuiet(setup); err != nil {
			if distro.HostFamily() == distro.Alpine {
				_ = runPlanQuiet(mail.AlpineMailOffPlan())
			}
			fail(err)
		}
		fail(st.SetMailOn(true))
		if distro.HostFamily() != distro.Alpine {
			fail(syncFront(st))
		}
		fail(mailFirewallOpen(st))
		fmt.Printf("mail is on for %s\n", h)

	case "ssl":
		mailSSL(st, *email, *staging, *apply)

	case "webmail":
		if on, _ := st.MailOn(); !on {
			fail(errors.New("mail-off: turn mail on first; the web mail reads the mailboxes of this server"))
		}
		pp := panelPortOf()
		if pp == 0 {
			fail(errors.New("webmail-nopanel: the web mail is served on a port next to the panel's, and the panel is not installed on this machine"))
		}
		if !*webOn {
			if !*apply {
				if distro.HostFamily() == distro.Alpine {
					printPlans(mail.AlpineWebmailOffPlan())
				} else {
					printPlans(mail.WebmailOffPlan())
				}
				fmt.Println("# checked only. Add -apply to turn the web mail off.")
				return
			}
			requireLinuxRoot()
			if distro.HostFamily() == distro.Alpine {
				fail(runPlanQuiet(mail.AlpineWebmailOffPlan()))
			} else {
				fail(runPlanQuiet(mail.WebmailOffPlan()))
			}
			fail(st.SetSetting(settingWebmail, "off"))
			fail(webmailFirewall(st, false, 0))
			if distro.HostFamily() != distro.Alpine {
				fail(syncFront(st))
			}
			fmt.Println("the web mail is off; its settings are kept")
			return
		}
		wp := webmailPortOf(st)
		plan, err := mail.WebmailPlanOn(wp, *binary)
		if distro.HostFamily() == distro.Alpine {
			plan, err = mail.AlpineWebmailPlan(wp, *binary, *webPublic)
		}
		fail(err)
		if !*apply {
			printPlans(plan)
			fmt.Printf("# checked only. The web mail would be at port %d. Add -apply to install it.\n", wp)
			return
		}
		requireLinuxRoot()
		if distro.IsEL() { // the port may not be the one the install labelled (2612 was fixed there before 1.2.3)
			fail(runPlanQuiet(installer.Plan{{Name: "web mail port label", Actions: []installer.Action{installer.Run("sh", "-c", svcport.SELinuxPortScript("http_port_t", wp))}}}))
		}
		if err := runPlanQuiet(plan); err != nil {
			if distro.HostFamily() == distro.Alpine {
				_ = runPlanQuiet(installer.Plan{{Name: "Recover nginx", Actions: []installer.Action{installer.Run("sh", "-ec", mail.AlpineWebmailRebind)}}})
			}
			fail(err)
		}
		fail(st.SetSetting(settingWebmail, "on"))
		if distro.HostFamily() != distro.Alpine {
			fail(syncFront(st))
		}
		fail(webmailFirewall(st, distro.HostFamily() != distro.Alpine || *webPublic, wp))
		fmt.Printf("the web mail is on, at port %d of this server\n", wp)

	case "disable":
		if !*apply {
			if distro.HostFamily() == distro.Alpine {
				printPlans(mail.AlpineMailOffPlan())
			} else {
				printPlans(mail.OffPlan())
			}
			fmt.Println("# checked only. Add -apply to stop the mail servers. Mailboxes and keys are kept.")
			return
		}
		requireLinuxRoot()
		if distro.HostFamily() == distro.Alpine {
			fail(alpineMailOwnership(false))
			fail(runPlanQuiet(mail.AlpineMailOffPlan()))
		} else {
			fail(runPlanQuiet(mail.OffPlan()))
		}
		fail(st.SetMailOn(false))
		fail(mailFirewallClose(st))
		// The web mail has nothing to read once the servers stop, so it goes too. Its settings stay.
		if v, _ := st.Setting(settingWebmail, "off"); v == "on" {
			if distro.HostFamily() == distro.Alpine {
				fail(runPlanQuiet(mail.AlpineWebmailOffPlan()))
			} else {
				fail(runPlanQuiet(mail.WebmailOffPlan()))
			}
			fail(st.SetSetting(settingWebmail, "off"))
			fail(webmailFirewall(st, false, 0))
		}
		if distro.HostFamily() != distro.Alpine {
			fail(syncFront(st))
		}
		fmt.Println("mail is off; mailboxes, keys and lists are kept")

	case "domain-add":
		fail(mail.ValidDomain(*domain))
		priv, _, err := mail.NewDKIMKey()
		fail(err)
		if !*apply {
			fmt.Printf("# checked only. Would set up mail for %s with a new DKIM key.\n", *domain)
			return
		}
		requireLinuxRoot()
		fail(st.AddMailDomain(*domain, priv))
		if err := mailApplyState(st); err != nil {
			_ = st.DeleteMailDomain(*domain)
			fail(fmt.Errorf("the change was undone: %w", err))
		}
		fail(syncMailDiscovery(st))
		fmt.Printf("mail domain %s added\n", *domain)

	case "domain-del":
		fail(mail.ValidDomain(*domain))
		boxes, _ := st.Mailboxes(*domain)
		if !*apply {
			fmt.Printf("# checked only. Would remove %s with %d mailbox(es) and its aliases.\n", *domain, len(boxes))
			return
		}
		requireLinuxRoot()
		fail(st.DeleteMailDomain(*domain))
		fail(mailApplyState(st))
		if *purge {
			fail(runPlanQuiet(installer.Plan{{Name: "delete stored mail", Actions: []installer.Action{installer.Run("rm", "-rf", "--", mail.MailRoot+"/"+*domain)}}}))
		}
		fail(syncMailDiscovery(st))
		fmt.Printf("mail domain %s removed\n", *domain)

	case "box-add":
		_, _, err := mail.SplitAddress(*address)
		fail(err)
		fail(mail.ValidQuota(*quota))
		if !*apply {
			fmt.Printf("# checked only. Would create the mailbox %s (limit %d MB). The password is read from standard input.\n", *address, *quota)
			return
		}
		requireLinuxRoot()
		h, err := mail.HashPassword(readMailPassword())
		fail(err)
		fail(st.AddMailbox(*address, h, *quota))
		if err := mailApplyState(st); err != nil {
			_ = st.DeleteMailbox(*address)
			fail(fmt.Errorf("the change was undone: %w", err))
		}
		fmt.Printf("mailbox %s created\n", *address)

	case "box-del":
		_, _, err := mail.SplitAddress(*address)
		fail(err)
		if !*apply {
			fmt.Printf("# checked only. Would remove the mailbox %s.\n", *address)
			return
		}
		requireLinuxRoot()
		fail(st.DeleteMailbox(*address))
		fail(mailApplyState(st))
		if *purge {
			script, err := mail.MailboxDirScript(*address)
			fail(err)
			fail(runPlanQuiet(installer.Plan{{Name: "delete stored mail", Actions: []installer.Action{installer.Run("sh", "-c", script)}}}))
		}
		fmt.Printf("mailbox %s removed\n", *address)

	case "box-passwd":
		_, _, err := mail.SplitAddress(*address)
		fail(err)
		if !*apply {
			fmt.Printf("# checked only. Would set a new password for %s, read from standard input.\n", *address)
			return
		}
		requireLinuxRoot()
		h, err := mail.HashPassword(readMailPassword())
		fail(err)
		fail(st.SetMailboxPassword(*address, h))
		fail(mailApplyState(st))
		fmt.Printf("the password of %s was changed\n", *address)

	case "box-quota":
		_, _, err := mail.SplitAddress(*address)
		fail(err)
		fail(mail.ValidQuota(*quota))
		if !*apply {
			fmt.Printf("# checked only. Would limit %s to %d MB.\n", *address, *quota)
			return
		}
		requireLinuxRoot()
		fail(st.SetMailboxQuota(*address, *quota))
		fail(mailApplyState(st))
		fmt.Printf("the limit of %s is %d MB\n", *address, *quota)

	case "alias-set":
		_, _, err := mail.SplitAddress(*address)
		fail(err)
		list := strings.Split(*targets, ",")
		if !*apply {
			fmt.Printf("# checked only. Would send mail for %s to %v.\n", *address, list)
			return
		}
		requireLinuxRoot()
		fail(st.SetMailAlias(*address, list))
		fail(mailApplyState(st))
		fmt.Printf("alias %s saved\n", *address)

	case "alias-del":
		_, _, err := mail.SplitAddress(*address)
		fail(err)
		if !*apply {
			fmt.Printf("# checked only. Would remove the alias %s.\n", *address)
			return
		}
		requireLinuxRoot()
		fail(st.DeleteMailAlias(*address))
		fail(mailApplyState(st))
		fmt.Printf("alias %s removed\n", *address)

	default:
		mailUsage()
	}
}

// dovecot24 says whether the Dovecot installed here is 2.4, whose configuration has another syntax. Without Dovecot it is false.
func dovecot24() bool {
	return mail.DovecotIs24(out(5*time.Second, "dovecot", "--version"))
}

// conflictingMTA names a mail server other than the ones mpn manages that is listening on port 25. Installing Postfix next to Exim
// (the default on some images) would leave two servers fighting for the port.
func conflictingMTA() string {
	for _, name := range []string{"exim4", "exim", "sendmail", "opensmtpd"} {
		if distro.HostFamily() == distro.Alpine {
			if exec.Command("rc-service", name, "status").Run() == nil || openRCEnabled(name) {
				return name
			}
			continue
		}
		if out(3*time.Second, "systemctl", "is-active", name) == "active" {
			return name
		}
	}
	return ""
}

// First-time ownership guard prevents the candidate from taking over an
// independently installed mail system. The marker permits retry after failure.
func alpineMailOwnership(create bool) error {
	const marker = "/etc/mpn/mail/.alpine-managed"
	if b, err := os.ReadFile(marker); err == nil && string(b) == "Mini Panel Alpine mail\n" {
		return nil
	}
	if !create {
		return fmt.Errorf("this mail installation is not managed by Mini Panel")
	}
	if c := conflictingMTA(); c != "" {
		return fmt.Errorf("mail-conflict: %s is active or enabled", c)
	}
	for _, name := range []string{"postfix", "dovecot", "opendkim", "mpn-opendkim"} {
		if exec.Command("rc-service", name, "status").Run() == nil || openRCEnabled(name) {
			return fmt.Errorf("mail-conflict: %s is active or enabled", name)
		}
	}
	for _, path := range []string{"/etc/postfix/main.cf", "/etc/dovecot/dovecot.conf", "/etc/opendkim.conf"} {
		if fileExists(path) {
			return fmt.Errorf("mail-conflict: existing configuration %s; migrate it first", path)
		}
	}
	if err := os.MkdirAll("/etc/mpn/mail", 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString("Mini Panel Alpine mail\n")
	return err
}
