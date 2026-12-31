//go:build linux

package phpmodules

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"mpn/internal/distro"
	"mpn/internal/site"
)

// Supported includes the pinned Alpine source runtimes for discovery and
// their staged ionCube loader. Their compiled-in modules remain immutable.
// Debian and EL modern runtimes use independently supervised systemd
// masters. This experimental branch also tests Debian and EL legacy runtimes. Do not
// merge until the complete native lifecycle matrix has passed.
func Supported(f distro.Family, v string) bool {
	return (f == distro.Alpine && distro.AlpinePHP(v)) ||
		((f == distro.Debian || f == distro.EL) && site.ValidPHPVersion(v))
}

// Discover returns the inherited catalog, not a list inferred from package
// names. Each selected override is still validated by the compiler and probes.
func Discover(ctx context.Context, f distro.Family, version string) ([]Item, error) {
	if !Supported(f, version) {
		return nil, fmt.Errorf("PHP extension profiles unavailable for this runtime")
	}
	files, err := ReadBaseline(f, version)
	if err != nil {
		return nil, err
	}
	loaded, err := RuntimeModules(ctx, f, version, true, "")
	if err != nil {
		return nil, err
	}
	rows := Catalog(files, loaded, ionCubeAvailable(f, version))
	if f == distro.Alpine && distro.AlpineSourcePHP(version) {
		for i := range rows {
			if !distro.AlpineSourceExtension(rows[i].ID) && rows[i].CanSet {
				rows[i].CanSet = false
				rows[i].Reason = "not_a_unique_dynamic_module"
			}
		}
	}
	return rows, nil
}

// Prepare writes an independently verified scan directory into the
// fixed, root-owned site profile path. A failed probe leaves an existing
// profile intact. No user-controlled filenames or PHP syntax are accepted.
func Prepare(ctx context.Context, f distro.Family, s site.Site) error {
	if os.Geteuid() != 0 || !Supported(f, s.PHPVersion) || !site.ValidName(s.Name) || len(s.PHPExtensions) == 0 {
		return fmt.Errorf("unsupported PHP extension profile")
	}
	if err := site.ValidatePHPExtensions(s.PHPExtensions); err != nil {
		return err
	}
	if f == distro.Alpine && distro.AlpineSourcePHP(s.PHPVersion) {
		for id := range s.PHPExtensions {
			if !distro.AlpineSourceExtension(id) {
				return fmt.Errorf("source PHP module %q cannot be overridden", id)
			}
		}
	}
	files, err := ReadBaseline(f, s.PHPVersion)
	if err != nil {
		return err
	}
	beforeFPM, err := RuntimeModules(ctx, f, s.PHPVersion, true, "")
	if err != nil {
		return err
	}
	beforeCLI, err := RuntimeModules(ctx, f, s.PHPVersion, false, "")
	if err != nil {
		return err
	}
	profile, err := Build(s.PHPVersion, files, beforeFPM, ionCubeAvailable(f, s.PHPVersion), s.PHPExtensions)
	if err != nil {
		return err
	}
	dir := s.PHPProfileDir()
	for _, p := range []string{"/etc/mpn", "/etc/mpn/php-profiles", dir} {
		if err := os.Mkdir(p, 0700); err != nil && !os.IsExist(err) {
			return err
		}
		if err := trustedDir(p); err != nil {
			return err
		}
	}
	tmp, err := os.MkdirTemp(dir, ".scan-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, file := range profile {
		if err := os.WriteFile(filepath.Join(tmp, file.Name), []byte(file.Text), 0600); err != nil {
			return err
		}
	}
	for _, probe := range []struct {
		fpm    bool
		before []string
	}{{true, beforeFPM}, {false, beforeCLI}} {
		after, err := RuntimeModules(ctx, f, s.PHPVersion, probe.fpm, tmp)
		if err != nil {
			return err
		}
		if err := Verify(probe.before, after, s.PHPExtensions); err != nil {
			return err
		}
	}
	// Avoid replacing identical content on normal site re-apply. Keep the old
	// scan until the candidate has passed both startup checks.
	dest := filepath.Join(dir, "conf.d")
	if _, err := os.Lstat(dest); err == nil {
		if err := trustedDir(dest); err != nil {
			return err
		}
		entries, err := os.ReadDir(dest)
		if err != nil {
			return err
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		want := make([]string, 0, len(profile))
		same := true
		for _, p := range profile {
			want = append(want, p.Name)
			b, e := os.ReadFile(filepath.Join(dest, p.Name))
			if e != nil || string(b) != p.Text {
				same = false
			}
		}
		if same && slices.Equal(names, want) {
			return nil
		}
		old, err := os.MkdirTemp(dir, ".previous-")
		if err != nil {
			return err
		}
		if err := os.Rename(dest, filepath.Join(old, "conf.d")); err != nil {
			os.RemoveAll(old)
			return err
		}
		if err := os.Rename(tmp, dest); err != nil {
			if e := os.Rename(filepath.Join(old, "conf.d"), dest); e != nil {
				// Preserve old files for manual recovery.
				return fmt.Errorf("could not restore previous PHP scan directory")
			}
			os.RemoveAll(old)
			return err
		}
		os.RemoveAll(old)
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Rename(tmp, dest)
}
