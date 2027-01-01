package main

import (
	"flag"
	"fmt"
	"mpn/internal/resourceprofile"
	"strings"

	"mpn/internal/dbadmin"
	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/provision"
	"mpn/internal/tune"
)

// siteRemove takes a site off this machine, then deletes its database record. Without -apply it only prints the plan.
func siteRemove(args []string) {
	fs := flag.NewFlagSet("site remove", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	name := fs.String("name", "", "site name")
	apply := fs.Bool("apply", false, "make the changes on this machine (Linux, root); otherwise the plan is only printed")
	purge := fs.Bool("purge", false, "also delete the system account and its home directory, which holds all site files")
	_ = fs.Parse(args)
	st := openStore(*db)
	defer st.Close()
	s, err := st.GetSite(*name)
	fail(err)
	dbs, err := st.ListDatabases(s.Name)
	fail(err)
	var dbNames []string
	for _, d := range dbs {
		dbNames = append(dbNames, d.Name)
	}
	if len(dbNames) > 0 && !*purge {
		fail(fmt.Errorf("site %q still has databases (%s): remove them with 'mpn db remove', or use -purge to drop them together with the site's files", s.Name, strings.Join(dbNames, ", ")))
	}
	if distro.HostFamily() == distro.Alpine {
		plan, err := provision.AlpineRemovePlan(s, *purge)
		fail(err)
		caches, err := st.ListSiteCaches(s.Name)
		fail(err)
		for _, c := range caches {
			p, e := installer.AlpineCacheOffPlan(c.Kind, s.Name)
			fail(e)
			plan = append(p, plan...)
		}
		if !*apply {
			fmt.Print(plan)
			fmt.Printf("# databases to delete: %v\n", dbNames)
			return
		}
		for _, d := range dbs {
			if d.Engine != dbadmin.EnginePostgres {
				fail(alpineLocalDB(dbAdmin(), d.Name))
			}
		}
		runApply(plan)
		for _, d := range dbs {
			fail(adminFor(d.Engine).Drop(d.Name))
			fail(st.DeleteDatabase(d.Name))
		}
		fail(st.DeleteSite(s.Name))
		fmt.Printf("site %q removed\n", s.Name)
		return
	}
	plan, err := provision.RemovePlan(s, *purge)
	fail(err)
	if !*apply {
		fmt.Print(plan)
		if len(dbNames) > 0 {
			fmt.Printf("# would also DELETE the databases and their users: %s\n", strings.Join(dbNames, ", "))
		}
		fmt.Println("# dry run: nothing was changed. With -apply the site is removed and then its database record is deleted.")
		return
	}
	// The website's own Redis and Memcached run as its account, so they stop before the account goes.
	if caches := siteCachesOffActions(st, s.Name); len(caches) > 0 {
		fail(runPlanQuiet(caches))
	}
	runApply(plan)
	for _, d := range dbs {
		fail(adminFor(d.Engine).Drop(d.Name))
		fail(st.DeleteDatabase(d.Name))
	}
	fail(st.DeleteSite(*name))
	fail(syncFront(st))
	fmt.Printf("site %q removed\n", *name)
}

// siteApply builds the plan for a stored site. Without -apply it only prints the plan.
func siteApply(args []string) {
	fs := flag.NewFlagSet("site apply", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	name := fs.String("name", "", "site name")
	apply := fs.Bool("apply", false, "make the changes on this machine (Linux, root); otherwise the plan is only printed")
	r := addRenderFlags(fs)
	_ = fs.Parse(args)
	if *apply {
		var cpus, swap int
		detectHost(fs, r.ram, &cpus, &swap)
	}
	st := openStore(*db)
	defer st.Close()
	s, err := st.GetSite(*name)
	fail(err)
	if *apply {
		mode := resourceprofile.Detect()
		if !mode.Kind(string(s.Kind)) || (mode.Limited() && s.Apache()) {
			fail(fmt.Errorf("website runtime unavailable on this memory profile"))
		}
	}
	build := provision.Plan
	if distro.HostFamily() == distro.Alpine {
		build = provision.AlpinePlan
	}
	plan, err := build(s, provision.Options{
		Profile: tune.New(tune.Input{RAMMB: *r.ram, CPUs: 1}),
		TLS:     *r.tls, CertDir: *r.certDir, NodeMemMB: *r.nodeMem,
	})
	fail(err)
	if *apply {
		runApply(plan)
		return
	}
	fmt.Print(plan)
}
