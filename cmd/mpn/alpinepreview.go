package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"mpn/internal/distro"
	"mpn/internal/executor"
	"mpn/internal/installer"
	"mpn/internal/resourceprofile"
	"mpn/internal/tune"
)

const alpinePreviewMarker = "/etc/mpn-alpine-preview"

// runAlpinePreview installs only on a fresh Alpine 3.25 machine. It never
// changes the stable installer, binds public panel ports, opens the firewall,
// or tries to replace an existing installation. A failed install is marked
// and cannot be blindly repeated on the same partially modified host.
func runAlpinePreview(args []string) {
	fs := flag.NewFlagSet("alpine-preview", flag.ExitOnError)
	php := fs.String("php", "none", "optional PHP version (5.6, 7.0–7.4, 8.0–8.5)")
	engine := fs.String("engine", "none", "optional database (mariadb or none)")
	cloudBinary := fs.String("cloud-binary", "", "optional native, trusted mpn-cloud build for the 512 MiB-and-up profile")
	apply := fs.Bool("apply", false, "install the experimental loopback-only panel on this fresh Alpine machine")
	_ = fs.Parse(args)
	if fs.NArg() != 0 || (*php != "none" && !distro.AlpinePHP(*php)) || (*engine != "none" && *engine != "mariadb") {
		fail(fmt.Errorf("invalid Alpine preview arguments"))
	}
	raw, err := os.ReadFile("/etc/os-release")
	fail(err)
	if !distro.ExperimentalAlpine(string(raw)) {
		fail(fmt.Errorf("Alpine preview requires Alpine 3.25"))
	}
	ram := resourceprofile.RAMMiB()
	if ram <= 0 {
		fail(fmt.Errorf("could not determine available host memory"))
	}
	profile := tune.New(tune.Input{RAMMB: ram, CPUs: runtime.NumCPU()})
	plan, err := installer.BuildAlpinePreview(string(raw), selfPath(), *php, *engine, profile)
	fail(err)
	if *cloudBinary != "" {
		if profile.Resource.Limited() || !filepath.IsAbs(*cloudBinary) {
			fail(fmt.Errorf("cloud helper needs an absolute path and at least the 512 MiB profile"))
		}
		fi, err := os.Lstat(*cloudBinary)
		if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0111 == 0 {
			fail(fmt.Errorf("cloud helper must be a trusted executable file"))
		}
		plan = append(plan, installer.Step{Name: "Optional off-site backup helper", Actions: []installer.Action{
			installer.Run("install", "-o", "root", "-g", "root", "-m", "0755", *cloudBinary, cloudHelperPath),
		}})
	}
	if !*apply {
		fmt.Println("# Experimental, loopback-only Alpine preview (dry run)")
		fmt.Print(plan)
		return
	}
	requireLinuxRoot()
	for _, path := range []string{
		alpinePreviewMarker, "/etc/mpn-vps-lab", "/etc/mpn", "/var/lib/mpn",
		"/var/lib/mpn-web", "/usr/local/bin/mpn", cloudHelperPath, "/etc/nginx",
		"/etc/init.d/mpn-root", "/etc/init.d/mpn-web", "/etc/init.d/mpn-ssh",
	} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			fail(fmt.Errorf("refusing to install on a non-fresh host: %s exists or cannot be checked", path))
		}
	}
	// O_EXCL also prevents two invocations from proceeding concurrently.
	marker, err := os.OpenFile(alpinePreviewMarker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	fail(err)
	_, err = marker.WriteString("in-progress\n")
	closeErr := marker.Close()
	fail(err)
	fail(closeErr)
	if err := executor.Apply(plan, &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		fail(fmt.Errorf("preview installation failed; partial state may remain (use a fresh image before retrying): %w", err))
	}
	fail(os.WriteFile(alpinePreviewMarker, []byte("installed\n"), 0600))
	fmt.Println("Alpine preview ready on https://127.0.0.1:2610 (use an SSH tunnel).")
	fmt.Println("Run mpn web setup-link as root for your one-time setup URL. This is not a production installation.")
}
