package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"mpn/internal/background"
	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/monitor"
	"mpn/internal/resourceprofile"
	"mpn/internal/site"
	"mpn/internal/store"
)

// A website's own Redis or Memcached (installer/cache.go).

// siteCacheRow is one line of "mpn site cache -name X -json": a kind of cache, whether the program is on the machine, and whether the
// website runs it.
type siteCacheRow struct {
	Kind      string `json:"kind"`
	Backend   string `json:"backend,omitempty"`
	Installed bool   `json:"installed"` // the program is on the machine (Services page)
	On        bool   `json:"on"`
	MemoryMB  int    `json:"memory_mb,omitempty"`
	DefaultMB int    `json:"default_mb,omitempty"`
	State     string `json:"state,omitempty"` // what systemd says of the website's unit
	Socket    string `json:"socket,omitempty"`
}

func cacheMemoryDefault(ram int) int {
	if resourceprofile.EconomyRAM(ram) {
		return 32
	}
	return installer.CacheDefaultMB
}

func siteCache(args []string) {
	fs := flag.NewFlagSet("site cache", flag.ExitOnError)
	db := fs.String("db", defaultDB, "mpn database path")
	name := fs.String("name", "", "site name")
	kind := fs.String("kind", "", "redis or memcached; without it the caches of the site are listed")
	mem := fs.Int("memory", cacheMemoryDefault(memTotalMB()), fmt.Sprintf("memory of the cache in MB (%d to %d)", installer.CacheMinMB, installer.CacheMaxMB))
	off := fs.Bool("off", false, "turn the cache off instead")
	asJSON := fs.Bool("json", false, "list: print JSON")
	apply := fs.Bool("apply", false, "change this machine (Linux, root); otherwise only describe it")
	_ = fs.Parse(args)
	st := openStore(*db)
	defer st.Close()
	s, err := st.GetSite(*name)
	fail(err)
	if *kind == "" {
		rows, err := siteCacheRows(st, s)
		fail(err)
		if *asJSON {
			printJSON(rows)
			return
		}
		for _, r := range rows {
			fmt.Printf("%-10s installed=%v on=%v memory=%dMB %s\n", r.Kind, r.Installed, r.On, r.MemoryMB, r.Socket)
		}
		return
	}
	if !installer.ValidCacheKind(*kind) {
		fail(fmt.Errorf("-kind must be redis or memcached"))
	}
	alpine := distro.HostFamily() == distro.Alpine
	if *apply && !*off && resourceprofile.Detect().Limited() {
		fail(fmt.Errorf("cache unavailable on this memory profile"))
	}
	if *off {
		offPlan := installer.CacheOffPlan
		if alpine {
			offPlan = installer.AlpineCacheOffPlan
		}
		plan, err := offPlan(*kind, s.Name)
		fail(err)
		if !*apply {
			fmt.Print(plan)
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(plan))
		fail(st.DeleteSiteCache(s.Name, *kind))
		fmt.Printf("%s of %q is off\n", *kind, s.Name)
		return
	}
	fail(installer.ValidCacheMB(*mem))
	var plan installer.Plan
	if alpine {
		plan, err = installer.AlpineCacheOnPlan(*kind, s, *mem)
	} else {
		t, e := thisTarget()
		if e != nil && *apply {
			fail(e)
		}
		plan, err = installer.CacheOnPlan(*kind, s, *mem, t)
	}
	fail(err)
	// A cache can be the first unit in the shared slice. Create its budget
	// on economy hosts if no previously configured slice exists.
	if !alpine && resourceprofile.EconomyRAM(memTotalMB()) {
		if _, err := os.Stat(background.SliceFile); os.IsNotExist(err) {
			bgPercent = bgLoadPercent(st)
			if a, ok := bgSliceAction(); ok {
				plan = append(installer.Plan{{Name: "background memory budget", Actions: []installer.Action{a}}}, plan...)
			}
		}
	}
	if !*apply {
		fmt.Print(plan)
		return
	}
	requireLinuxRoot()
	if !alreadyInstalled(*kind) {
		fail(fmt.Errorf("%s is not installed on this machine: install it on the Services page first", *kind))
	}
	fail(st.SetSiteCache(s.Name, *kind, *mem))
	if err := runPlanQuiet(plan); err != nil {
		fail(err)
	}
	fmt.Printf("%s of %q runs with %d MB on %s\n", *kind, s.Name, *mem, installer.CacheSocket(*kind, s.Name))
}

func siteCacheRows(st *store.Store, s site.Site) ([]siteCacheRow, error) {
	list, err := st.ListSiteCaches(s.Name)
	if err != nil {
		return nil, err
	}
	rows := []siteCacheRow{}
	for _, k := range []string{installer.CacheRedis, installer.CacheMemcached} {
		r := siteCacheRow{Kind: k, Installed: alreadyInstalled(k), DefaultMB: cacheMemoryDefault(memTotalMB())}
		if distro.HostFamily() == distro.Alpine && k == installer.CacheRedis {
			r.Backend = "Valkey"
		}
		for _, c := range list {
			if c.Kind == k {
				r.On, r.MemoryMB, r.Socket = true, c.MemoryMB, installer.CacheSocket(k, s.Name)
				probe, unit := monitor.SystemdState, installer.CacheUnitName(k, s.Name)
				if distro.HostFamily() == distro.Alpine {
					probe, unit = monitor.OpenRCState, installer.AlpineCacheService(k, s.Name)
				}
				if _, state := probe(unit); state != "" {
					r.State = strings.TrimSpace(state)
				}
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// siteCachesOffActions stop and remove the caches of a website that is being removed.
func siteCachesOffActions(st *store.Store, siteName string) installer.Plan {
	var plan installer.Plan
	list, _ := st.ListSiteCaches(siteName)
	for _, c := range list {
		offPlan := installer.CacheOffPlan
		if distro.HostFamily() == distro.Alpine {
			offPlan = installer.AlpineCacheOffPlan
		}
		if p, err := offPlan(c.Kind, siteName); err == nil {
			plan = append(plan, p...)
		}
	}
	return plan
}
