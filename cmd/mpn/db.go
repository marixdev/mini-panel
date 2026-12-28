package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"mpn/internal/dbadmin"
	"mpn/internal/distro"
)

func runDB(args []string) {
	if len(args) == 0 {
		dbUsage()
	}
	if distro.HostFamily() == distro.Alpine {
		switch args[0] {
		case "add", "list", "passwd", "remove":
		default:
			fail(errors.New("only local MariaDB management is ported on Alpine"))
		}
	}
	switch args[0] {
	case "add":
		dbAdd(args[1:])
	case "list":
		dbList(args[1:])
	case "passwd":
		dbPasswd(args[1:])
	case "remove":
		dbRemove(args[1:])
	case "pma":
		dbPma(args[1:])
	case "pmadrop":
		dbPmaDrop(args[1:])
	case "pmaclean":
		dbPmaClean(args[1:])
	case "adminer":
		dbAdminer(args[1:])
	case "adminerdrop":
		dbAdminerDrop(args[1:])
	case "adminerclean":
		dbAdminerClean(args[1:])
	case "remote":
		dbRemote(args[1:])
	case "settings":
		dbSettings(args[1:])
	default:
		dbUsage()
	}
}

func dbUsage() {
	fmt.Fprintln(os.Stderr, "usage: mpn db <add|list|passwd|remove|remote|settings|pma|pmadrop|pmaclean|adminer|adminerdrop|adminerclean> [flags]   (add -h for the flags)")
	os.Exit(2)
}

// dbAdmin returns the admin for the database server on this machine. Callers use it only after -apply was given.
func dbAdmin() dbadmin.Admin {
	requireLinuxRoot()
	client, err := dbadmin.Detect()
	fail(err)
	// With the old password plugin of MySQL on, a password that is set again also moves the user to it, so PHP older than 7.4 can use it.
	return dbadmin.Admin{R: dbadmin.ExecRunner{Client: client}, Native: distro.HostFamily() != distro.Alpine && mysqlLegacyAuthOn()}
}

func dbAdd(args []string) {
	fs := flag.NewFlagSet("db add", flag.ExitOnError)
	db := fs.String("db", defaultDB, "mpn database path")
	siteName := fs.String("site", "", "site the database belongs to")
	name := fs.String("name", "", "database and user name (default: the site name with - turned into _)")
	engine := fs.String("engine", dbadmin.EngineMySQL, "the server to make it on: mysql (MariaDB or MySQL) or postgresql")
	apply := fs.Bool("apply", false, "create it on the database server (Linux, root); otherwise only describe it")
	_ = fs.Parse(args)
	if *engine != dbadmin.EngineMySQL && *engine != dbadmin.EnginePostgres {
		fail(fmt.Errorf("-engine must be mysql or postgresql"))
	}
	if distro.HostFamily() == distro.Alpine && *engine != dbadmin.EngineMySQL {
		fail(errors.New("only MariaDB is supported on Alpine"))
	}
	st := openStore(*db)
	defer st.Close()
	if _, err := st.GetSite(*siteName); err != nil {
		fail(err)
	}
	if *name == "" {
		*name = dbadmin.BaseName(*siteName)
	}
	if !dbadmin.ValidName(*name) {
		fail(fmt.Errorf("invalid name %q: use a-z, 0-9 and _, at most 32 characters", *name))
	}
	if !dbadmin.OwnedBy(*name, *siteName) {
		fail(fmt.Errorf("the name must be %q or start with %q so that it is clearly this site's", dbadmin.BaseName(*siteName), dbadmin.BaseName(*siteName)+"_"))
	}
	// "blog_shop" fits the site blog and also the site blog-shop. A name that fits another site better belongs to that site's names.
	sites, err := st.ListSites()
	fail(err)
	var names []string
	for _, s := range sites {
		names = append(names, s.Name)
	}
	if other := dbadmin.CloserOwner(*name, *siteName, names); other != "" {
		fail(fmt.Errorf("the name %q is among the names of the site %q; choose another one for %q", *name, other, *siteName))
	}
	if !*apply {
		fmt.Printf("would create database %q and user %q for site %q, with all privileges on that database only and a generated password\n(dry run: add -apply to do it)\n", *name, *name, *siteName)
		return
	}
	adm := adminFor(*engine)
	pw, err := dbadmin.NewPassword()
	fail(err)
	// The record of a database can outlive the database: somebody dropped it with the mysql command or phpMyAdmin. The
	// record would then refuse the name for good. When the server has neither a database nor a user of that name, and the
	// record is this site's own, it is stale and goes.
	if old, gerr := st.GetDatabase(*name); gerr == nil && old.Site == *siteName {
		used, uerr := adminFor(old.Engine).InUse(*name)
		fail(uerr)
		if !used {
			fail(st.DeleteDatabase(*name))
			fmt.Printf("note: the record of %q was left from a database that no longer exists on the server; it was replaced\n", *name)
		}
	}
	if distro.HostFamily() != distro.Alpine && *engine == dbadmin.EngineMySQL && postgresInstalled() { // names are unique across the two servers
		if used, uerr := pgAdmin().InUse(*name); uerr == nil && used {
			fail(fmt.Errorf("a database or role named %q already exists on the PostgreSQL server", *name))
		}
	}
	if *engine == dbadmin.EnginePostgres && unitOf("database") != "" {
		if used, uerr := dbAdmin().InUse(*name); uerr == nil && used {
			fail(fmt.Errorf("a database or user named %q already exists on the MariaDB/MySQL server", *name))
		}
	}
	fail(st.AddDatabaseOn(*siteName, *name, *engine)) // first, so a name that is taken is refused before the server is touched
	if err := adm.Create(*name, pw); err != nil {
		_ = st.DeleteDatabase(*name)
		fail(err)
	}
	fmt.Printf("database created for site %q\n\n  host:     localhost (the server listens on this machine only)\n  database: %s\n  user:     %s\n  password: %s\n\n", *siteName, *name, *name, pw)
	fmt.Printf("Save the password now: mpn does not keep it anywhere.\nIf it is ever lost, set a new one with:  mpn db passwd -name %s -apply\n", *name)
}

func dbList(args []string) {
	fs := flag.NewFlagSet("db list", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	db := fs.String("db", defaultDB, "mpn database path")
	siteName := fs.String("site", "", "only this site's databases")
	_ = fs.Parse(args)
	st := openStore(*db)
	defer st.Close()
	list, err := st.ListDatabases(*siteName)
	fail(err)
	if *asJSON {
		rows := []dbRow{}
		for _, d := range list {
			rows = append(rows, dbRow{Name: d.Name, Site: d.Site, Engine: d.Engine})
		}
		printJSON(rows)
		return
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "DATABASE\tSITE")
	for _, d := range list {
		fmt.Fprintf(w, "%s\t%s\n", d.Name, d.Site)
	}
	fail(w.Flush())
}

func dbPasswd(args []string) {
	fs := flag.NewFlagSet("db passwd", flag.ExitOnError)
	db := fs.String("db", defaultDB, "mpn database path")
	name := fs.String("name", "", "database (and user) name")
	stdin := fs.Bool("stdin", false, "read the new password from the first line of standard input instead of generating one")
	apply := fs.Bool("apply", false, "change it on the database server (Linux, root); otherwise only describe it")
	_ = fs.Parse(args)
	st := openStore(*db)
	defer st.Close()
	d, err := st.GetDatabase(*name)
	fail(err)
	if distro.HostFamily() == distro.Alpine && d.Engine != dbadmin.EngineMySQL {
		fail(errors.New("only MariaDB is supported on Alpine"))
	}
	if !*apply {
		fmt.Printf("would give user %q (site %q) a new password; the old one stops working at once\n(dry run: add -apply to do it)\n", d.Name, d.Site)
		return
	}
	adm := adminFor(d.Engine)
	if distro.HostFamily() == distro.Alpine {
		fail(alpineLocalDB(dbAdmin(), d.Name))
	}
	var pw string
	if *stdin {
		line, rerr := bufio.NewReader(os.Stdin).ReadString('\n')
		pw = strings.TrimRight(line, "\r\n")
		if pw == "" {
			fail(errors.New("no password on standard input"))
		}
		_ = rerr
	} else {
		pw, err = dbadmin.NewPassword()
		fail(err)
	}
	fail(adm.SetPassword(d.Name, pw))
	if *stdin {
		fmt.Printf("password of %q changed\n", d.Name)
	} else {
		fmt.Printf("new password for %q:  %s\n\nSave it now: mpn does not keep it anywhere.\n", d.Name, pw)
	}
	fmt.Printf("The site's own settings (a config file, an .env file) still hold the old password and must be updated.\n")
}

func dbRemove(args []string) {
	fs := flag.NewFlagSet("db remove", flag.ExitOnError)
	db := fs.String("db", defaultDB, "mpn database path")
	name := fs.String("name", "", "database (and user) name")
	apply := fs.Bool("apply", false, "delete it on the database server (Linux, root); otherwise only describe it")
	_ = fs.Parse(args)
	st := openStore(*db)
	defer st.Close()
	d, err := st.GetDatabase(*name)
	fail(err)
	if distro.HostFamily() == distro.Alpine && d.Engine != dbadmin.EngineMySQL {
		fail(errors.New("only MariaDB is supported on Alpine"))
	}
	if !*apply {
		fmt.Printf("would DELETE database %q with all its data, and its user (site %q); this cannot be undone\n(dry run: add -apply to do it)\n", d.Name, d.Site)
		return
	}
	if d.Engine == dbadmin.EnginePostgres {
		fail(pgAdmin().Drop(d.Name))
		fail(st.DeleteDatabase(d.Name))
		fmt.Printf("database %q and its role were deleted\n", d.Name)
		return
	}
	adm := dbAdmin()
	if distro.HostFamily() == distro.Alpine {
		fail(alpineLocalDB(adm, d.Name))
	}
	hosts, _ := adm.Hosts(d.Name)
	fail(adm.Drop(d.Name))
	fail(st.DeleteDatabase(d.Name))
	if len(hosts) > 0 { // its firewall rules go, and the server stops listening outside when it was the last one
		if engine, err := dbEngine(); err == nil {
			fail(dbRemoteSync(st, engine))
		}
	}
	fmt.Printf("database %q and its user were deleted\n", d.Name)
}

// alpineLocalDB refuses to modify a database with remote accounts in the lab.
func alpineLocalDB(adm dbadmin.Admin, name string) error {
	hosts, err := adm.Hosts(name)
	if err != nil { return err }
	if len(hosts) != 0 { return fmt.Errorf("database %q has remote accounts; unsupported on Alpine", name) }
	return nil
}
