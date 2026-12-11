package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"mpn/internal/acme"
	"mpn/internal/cfdns"
	"mpn/internal/executor"
	"mpn/internal/provision"
	"mpn/internal/site"
)

func acmeConfig(email string, staging bool) acme.Config {
	if staging {
		return acme.Config{Directory: acme.Staging, Email: email, AccountKey: "/etc/mpn/acme/account-staging.key", WebRoot: acmeWebRoot, PrepareHTTP: prepareACMEWebRoot}
	}
	return acme.Config{Directory: acme.Production, Email: email, AccountKey: "/etc/mpn/acme/account.key", WebRoot: acmeWebRoot, PrepareHTTP: prepareACMEWebRoot}
}

// siteRenew renews the certificate of every HTTPS site that expires within -within days.
// It exits with status 1 if any site could not be checked or renewed, so a timer unit shows the failure.
func siteRenew(args []string) {
	fs := flag.NewFlagSet("site ssl-renew", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	within := fs.Int("within", 30, "renew certificates that expire within this many days")
	email := fs.String("email", "", "contact address for Let's Encrypt (optional)")
	apply := fs.Bool("apply", false, "contact the CA and replace certificates (Linux, root); otherwise only report")
	_ = fs.Parse(args)
	if *apply {
		requireLinuxRoot()
	}
	st := openStore(*db)
	defer st.Close()
	list, err := st.ListSites()
	fail(err)
	failed := 0
	for _, s := range list {
		if !s.TLS || s.SSLMode != site.SSLLetsEncrypt {
			continue // a certificate the person brought is theirs to replace
		}
		pemBytes, err := os.ReadFile(provision.CertDir(s.Name) + "/fullchain.pem")
		if err == nil {
			var days int
			if days, err = acme.DaysLeft(pemBytes, time.Now()); err == nil {
				due, why := acme.ShouldRenew(context.Background(), acme.Production, pemBytes, time.Now(), *within)
				switch {
				case !due:
					fmt.Printf("%s: %d days left, nothing to do\n", s.Name, days)
					continue
				case !*apply:
					fmt.Printf("%s: %d days left, would renew: %s (run with -apply)\n", s.Name, days, why)
					continue
				}
				fmt.Printf("%s: %d days left, renewing: %s\n", s.Name, days, why)
				err = renewOne(acmeConfig(*email, false), s)
			}
		}
		if err != nil {
			fmt.Printf("%s: FAILED: %v\n", s.Name, err)
			failed++
			continue
		}
		fmt.Printf("%s: renewed\n", s.Name)
	}
	failed += renewPanelCert(st, *within, *apply, *email)
	failed += renewMailCert(st, *within, *apply, *email)
	if failed > 0 {
		os.Exit(1)
	}
}

// renewOne gets a new certificate and installs it. The executor restores the old files if nginx rejects the result.
func renewOne(cfg acme.Config, s site.Site) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	// A site whose certificate was had through the DNS of Cloudflare renews the same way, with the token saved for it.
	if tok, ok := siteCFToken(s.Name); ok {
		cfg.DNS = cfdns.ACME{Client: cfdns.Client{Token: tok}}
	}
	chain, key, err := acme.Issue(ctx, cfg, s.Hostnames)
	if err != nil {
		return err
	}
	plan, err := provision.TLSPlan(s, chain, key, true)
	if err != nil {
		return err
	}
	return executor.Apply(plan, &executor.OS{Out: os.Stdout}, os.Stdout)
}
