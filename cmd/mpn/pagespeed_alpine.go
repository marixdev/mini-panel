//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"mpn/internal/distro"
	"mpn/internal/executor"
	"mpn/internal/installer"
	"mpn/internal/provision"
	"mpn/internal/resourceprofile"
	"mpn/internal/site"
	"mpn/internal/store"
)

// Load the module only on first use. Use the same root-only lock as the
// Alpine WAF since both may modify nginx.conf. Keep it loaded after a site
// disables optimization: other sites may still be using it.
func setAlpinePageSpeed(st *store.Store, s site.Site) error {
	if s.Speed && resourceprofile.Detect().Limited() {
		return errors.New("PageSpeed unavailable on the minimum resource profile")
	}
	lock, err := lockAlpineWAF()
	if err != nil {
		return err
	}
	defer lock.Close()
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return err
	}
	if !distro.ExperimentalAlpine(string(raw)) {
		return errors.New("native PageSpeed requires Alpine 3.25")
	}
	if !fileExists(provision.AlpineVhostPath(s)) {
		return errors.New("apply the website before changing PageSpeed")
	}
	vhostPlan, err := provision.AlpineVhostPlan(s)
	if err != nil {
		return err
	}
	var plan installer.Plan
	if s.Speed {
		stage, err := installer.AlpinePageSpeedStagePlan(runtime.GOARCH)
		if err != nil {
			return err
		}
		if err := runPlanQuiet(stage); err != nil {
			return err
		}
		const main = "/etc/nginx/nginx.conf"
		const hook = "/etc/nginx/http.d/02-mpn-pagespeed.conf"
		load := "load_module " + installer.AlpinePageSpeedModule + ";"
		b, err := os.ReadFile(main)
		if err != nil {
			return err
		}
		conf := string(b)
		if !strings.Contains(conf, "include /etc/nginx/http.d/*.conf;") {
			return errors.New("unexpected Alpine nginx http.d configuration")
		}
		if !strings.Contains(conf, load) {
			conf = load + "\n" + conf
		}
		plan = append(plan, installer.Step{Name: "Enable native PageSpeed (off globally)", Actions: []installer.Action{
			installer.WriteFile(main, conf, 0644),
			installer.WriteFile(hook, "pagespeed off;\n", 0644),
		}})
	}
	plan = append(plan, vhostPlan...)
	runner := &executor.OS{Out: os.Stdout}
	err = executor.Apply(plan, runner, os.Stdout)
	if err == nil {
		if err = st.SetDomain(s); err == nil {
			return nil
		}
		err = errors.Join(err, runner.Rollback())
	}
	if b, e := exec.Command("nginx", "-t").CombinedOutput(); e != nil {
		return errors.Join(err, fmt.Errorf("PageSpeed rollback validation: %s: %w", b, e))
	}
	if b, e := exec.Command("rc-service", "nginx", "reload").CombinedOutput(); e != nil {
		return errors.Join(err, fmt.Errorf("PageSpeed rollback reload: %s: %w", b, e))
	}
	return err
}
