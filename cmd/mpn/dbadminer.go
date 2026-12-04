package main

import (
	"flag"
	"fmt"
	"time"

	"mpn/internal/dbadmin"
)

// The temporary roles of Adminer, the web tool of PostgreSQL. They work as the temporary users of phpMyAdmin do (dbpma.go): one role
// for one visit to one database, gone at the end of the visit or after dbadmin.TempTTL.

func dbAdminer(args []string) {
	fs := flag.NewFlagSet("db adminer", flag.ExitOnError)
	db := fs.String("db", defaultDB, "mpn database path")
	name := fs.String("name", "", "PostgreSQL database to open in Adminer")
	apply := fs.Bool("apply", false, "make the role on the server (Linux, root); otherwise only describe it")
	_ = fs.Parse(args)
	st := openStore(*db)
	defer st.Close()
	d, err := st.GetDatabase(*name)
	fail(err)
	if d.Engine != dbadmin.EnginePostgres {
		fail(fmt.Errorf("database %q is on MariaDB/MySQL: open it with phpMyAdmin", d.Name))
	}
	if !*apply {
		fmt.Printf("would make a temporary role for database %q (a member of its owner, valid for %s)\n(dry run: add -apply to do it)\n", d.Name, dbadmin.TempTTL)
		return
	}
	adm := pgAdmin()
	_, _ = adm.CleanTemp(time.Now())
	u, err := adm.CreateTemp(d.Name, time.Now())
	fail(err)
	printJSON(pmaVisit{User: u.Name, Password: u.Password, Database: d.Name, Expires: u.Expires.Unix()})
}

func dbAdminerDrop(args []string) {
	fs := flag.NewFlagSet("db adminerdrop", flag.ExitOnError)
	user := fs.String("user", "", "temporary role to drop")
	apply := fs.Bool("apply", false, "drop it on the server (Linux, root); otherwise only describe it")
	_ = fs.Parse(args)
	if !dbadmin.ValidTempName(*user) {
		fail(fmt.Errorf("%q is not a temporary role", *user))
	}
	if !*apply {
		fmt.Printf("would drop the temporary role %q\n(dry run: add -apply to do it)\n", *user)
		return
	}
	fail(pgAdmin().DropTemp(*user))
	fmt.Printf("temporary role %q dropped\n", *user)
}

func dbAdminerClean(args []string) {
	fs := flag.NewFlagSet("db adminerclean", flag.ExitOnError)
	apply := fs.Bool("apply", false, "drop them on the server (Linux, root); otherwise only describe it")
	all := fs.Bool("all", false, "drop every temporary role, also those still valid (when Adminer is removed)")
	_ = fs.Parse(args)
	if !*apply {
		fmt.Println("would drop every temporary Adminer role whose time has passed\n(dry run: add -apply to do it)")
		return
	}
	if !postgresInstalled() {
		fmt.Println("PostgreSQL is not installed; nothing to drop")
		return
	}
	now := time.Now()
	if *all {
		now = now.Add(24 * time.Hour)
	}
	dropped, err := pgAdmin().CleanTemp(now)
	for _, n := range dropped {
		fmt.Printf("dropped %s\n", n)
	}
	fail(err)
	fmt.Printf("%d temporary role(s) dropped\n", len(dropped))
}
