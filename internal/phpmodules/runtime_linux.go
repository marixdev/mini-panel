//go:build linux

package phpmodules

import (
	"bytes"
	"context"
	"debug/elf"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"mpn/internal/distro"
	"mpn/internal/site"
)

func rootOwned(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == 0 && info.Mode().Perm()&0022 == 0
}

// trustedDir ensures the resolved directory cannot be changed by a website
// account. Only platform-owned paths or root-created profile paths are valid.
func trustedDir(dir string) error {
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("invalid PHP scan directory")
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	if filepath.Clean(dir) != resolved {
		return fmt.Errorf("PHP scan directory must not traverse symlinks")
	}
	for p := resolved; ; p = filepath.Dir(p) {
		info, err := os.Stat(p)
		if err != nil {
			return err
		}
		if !info.IsDir() || !rootOwned(info) {
			return fmt.Errorf("untrusted PHP scan directory")
		}
		if p == "/" {
			break
		}
	}
	return nil
}

// ReadBaseline reads only the distribution's root-owned scan directory for
// the pinned PHP version; no supplied paths from websites are accepted.
func ReadBaseline(f distro.Family, version string) ([]File, error) {
	if !site.ValidPHPVersion(version) {
		return nil, fmt.Errorf("invalid PHP version")
	}
	dir := f.PHPConfDir(version)
	if err := trustedDir(dir); err != nil {
		return nil, err
	}
	ent, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	if len(ent) > 256 {
		return nil, fmt.Errorf("too many PHP scan entries")
	}
	var out []File
	total := 0
	for _, e := range ent {
		if !strings.HasSuffix(e.Name(), ".ini") {
			continue
		}
		if !fileName.MatchString(e.Name()) {
			return nil, fmt.Errorf("invalid PHP scan filename")
		}
		path, err := filepath.EvalSymlinks(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		if err := trustedDir(filepath.Dir(path)); err != nil {
			return nil, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || !rootOwned(info) || info.Size() > 256<<10 {
			return nil, fmt.Errorf("untrusted or oversized PHP scan file")
		}
		fd, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		data, readErr := io.ReadAll(io.LimitReader(fd, (256<<10)+1))
		closeErr := fd.Close()
		if readErr != nil {
			return nil, readErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		total += len(data)
		if len(data) > 256<<10 || total > 2<<20 {
			return nil, fmt.Errorf("oversized PHP scan profile")
		}
		out = append(out, File{Name: e.Name(), Text: string(data)})
	}
	return out, nil
}

// IonCubeStaged checks the fixed installer-owned location, never a custom
// filename. A true result still requires successful PHP startup validation.
func IonCubeStaged(version string) bool {
	if !site.ValidPHPVersion(version) {
		return false
	}
	path := "/opt/mpn/ioncube/" + version + "/ioncube_loader.so"
	if trustedDir(filepath.Dir(path)) != nil {
		return false
	}
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && rootOwned(info) && info.Size() > 0
}

// ionCubeAvailable distinguishes a staged vendor binary from one that
// can safely be offered to a website. The pinned AArch64 legacy loaders
// containing text relocations fail in confined EL 9/10 FPM even when
// correctly labeled textrel_shlib_t. Keep them staged for diagnostics but
// never loosen SELinux's executable-memory policy to make them load.
// Position-independent loaders and other families still use normal probes.
func ionCubeAvailable(f distro.Family, version string) bool {
	if !IonCubeStaged(version) {
		return false
	}
	if f != distro.EL {
		return true
	}
	return ionCubeELFCompatible("/opt/mpn/ioncube/" + version + "/ioncube_loader.so")
}

func ionCubeELFCompatible(path string) bool {
	file, err := elf.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	if file.Machine != elf.EM_AARCH64 {
		return true
	}
	rel, err := file.DynValue(elf.DT_TEXTREL)
	if err != nil || len(rel) != 0 {
		return false
	}
	flags, err := file.DynValue(elf.DT_FLAGS)
	if err != nil {
		return false
	}
	for _, flag := range flags {
		if flag&uint64(elf.DF_TEXTREL) != 0 {
			return false
		}
	}
	return true
}

// RuntimeModules runs the selected platform-owned PHP binary's -m probe,
// without executing website files or inheriting PHPRC / PHP_INI_SCAN_DIR.
// A nonempty profile must already be in a root-owned trusted directory.
func RuntimeModules(ctx context.Context, f distro.Family, version string, fpm bool, profile string) ([]string, error) {
	if !site.ValidPHPVersion(version) {
		return nil, fmt.Errorf("invalid PHP version")
	}
	if profile != "" {
		if err := trustedDir(profile); err != nil {
			return nil, err
		}
		entries, err := os.ReadDir(profile)
		if err != nil {
			return nil, err
		}
		if len(entries) > 256 {
			return nil, fmt.Errorf("too many profile files")
		}
		total := int64(0)
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil || !fileName.MatchString(entry.Name()) || !info.Mode().IsRegular() || !rootOwned(info) || info.Size() > 256<<10 {
				return nil, fmt.Errorf("untrusted PHP profile file")
			}
			total += info.Size()
			if total > 2<<20 {
				return nil, fmt.Errorf("oversized PHP profile")
			}
		}
	}
	bin := f.PHPCLIBinary(version)
	if fpm {
		bin = f.PHPFPMBinary(version)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-m")
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C", "LC_ALL=C", "HOME=/root"}
	if profile != "" {
		cmd.Env = append(cmd.Env, "PHP_INI_SCAN_DIR="+profile)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil || stderr.Len() != 0 || len(data) > 256<<10 {
		// Do not relay raw runtime output to delegated website users.
		return nil, fmt.Errorf("PHP module startup probe failed")
	}
	return ParseModules(string(data))
}
