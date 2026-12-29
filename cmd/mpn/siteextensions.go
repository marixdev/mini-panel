package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"mpn/internal/distro"
	"mpn/internal/phpmodules"
	"mpn/internal/provision"
	"mpn/internal/resourceprofile"
	"mpn/internal/site"
	"mpn/internal/tune"
)

func parseExtensionFlags(flags []string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, kv := range flags {
		id, val, ok := strings.Cut(kv, "=")
		if !ok || !site.ValidPHPExtension(id) || (val != "true" && val != "false") {
			return nil, fmt.Errorf("invalid PHP extension override")
		}
		if _, exists := out[id]; exists {
			return nil, fmt.Errorf("duplicate PHP extension override")
		}
		out[id] = val == "true"
	}
	return out, site.ValidatePHPExtensions(out)
}

// Internal provisioning command. It never accepts a path; it cannot be
// invoked through ctl, and it refuses non-root and non-supported runtimes.
func sitePHPProfilePrepare(args []string) {
	fs := flag.NewFlagSet("site php-profile-prepare", flag.ExitOnError)
	name := fs.String("name", "", "website name")
	php := fs.String("php", "", "PHP version")
	var overrides iniList
	fs.Var(&overrides, "extension", "optional module ID=true|false")
	_ = fs.Parse(args)
	requireLinuxRoot()
	values, err := parseExtensionFlags(overrides)
	fail(err)
	fail(phpmodules.Prepare(context.Background(), distro.HostFamily(), site.Site{Name: *name, PHPVersion: *php, PHPExtensions: values}))
}

// siteExtensions replaces only startup module overrides. The form's PHP
// version must still match the stored site. A failure restores the previous
// routing and master, even when the DB write itself fails.
func siteExtensions(args []string) {
	fs := flag.NewFlagSet("site extensions", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	name := fs.String("name", "", "website name")
	php := fs.String("php", "", "expected current PHP version")
	var flags iniList
	fs.Var(&flags, "extension", "override module ID=true|false; omit all to inherit")
	apply := fs.Bool("apply", false, "change the website (Linux, root)")
	_ = fs.Parse(args)
	if !site.ValidName(*name) || !site.ValidPHPVersion(*php) {
		fail(errors.New("invalid website or PHP version"))
	}
	overrides, err := parseExtensionFlags(flags)
	fail(err)
	if *apply {
		requireLinuxRoot()
		lock, err := lockSiteSettings(*name)
		fail(err)
		defer lock.Close()
	}
	st := openStore(*db)
	defer st.Close()
	old, err := st.GetSite(*name)
	fail(err)
	if old.Kind != site.PHP || old.PHPVersion != *php || old.App != "" || old.Apache() || old.CustomVhost != "" || !phpmodules.Supported(distro.HostFamily(), old.PHPVersion) {
		fail(errors.New("PHP extension profiles are unavailable for this website or PHP version changed"))
	}
	if len(overrides) > 0 && resourceprofile.Detect().Limited() {
		fail(errors.New("isolated PHP extension profiles require at least the 512 MiB tier"))
	}
	// Normalize choices equal to the inherited baseline to avoid starting a
	// needless second FPM master. Build will independently validate changes.
	if len(overrides) > 0 {
		rows, err := phpmodules.Discover(context.Background(), distro.HostFamily(), old.PHPVersion)
		fail(err)
		items := map[string]phpmodules.Item{}
		for _, item := range rows {
			items[item.ID] = item
		}
		for id, value := range overrides {
			item, ok := items[id]
			if !ok || !item.CanSet {
				fail(fmt.Errorf("extension %q cannot be changed for this PHP runtime", id))
			}
			if value == item.Loaded {
				delete(overrides, id)
			}
		}
	}
	cur := old
	cur.PHPExtensions = overrides
	fail(cur.Validate())
	build := provision.ChangePlan
	if distro.HostFamily() == distro.Alpine {
		fail(provision.AlpineValidate(cur))
		build = provision.AlpineChangePlan
	}
	opts := provision.Options{Profile: tune.New(tune.Input{RAMMB: resourceprofile.RAMMiB(), CPUs: 1})}
	plan, err := build(old, cur, opts)
	fail(err)
	if !*apply {
		fmt.Print(plan)
		return
	}
	if old.PHPProfileName() == cur.PHPProfileName() {
		fmt.Println("PHP extension profile unchanged")
		return
	}
	err = runPlanQuiet(plan)
	if err == nil {
		err = st.UpdateSite(cur)
	}
	if err != nil {
		recovery, rerr := build(cur, old, opts)
		if rerr == nil {
			rerr = runPlanQuiet(recovery)
		}
		if rerr != nil {
			fail(fmt.Errorf("%w; PHP profile recovery failed: %v", err, rerr))
		}
		fail(fmt.Errorf("%w; restored previous PHP profile", err))
	}
	fmt.Printf("PHP extension profile of website %q updated\n", cur.Name)
}
