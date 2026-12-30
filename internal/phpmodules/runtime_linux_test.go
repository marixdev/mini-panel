//go:build linux

package phpmodules

import (
	"context"
	"debug/elf"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"mpn/internal/distro"
)

// This integration test is explicitly enabled only on the disposable Alpine
// workflow after installing the selected native runtime. It never rewrites
// the original php.ini or scan files, nor starts/stops shared PHP services.
func TestRealAlpinePHPProfile(t *testing.T) {
	version := os.Getenv("MPN_TEST_PHP_PROFILE")
	if version == "" {
		t.Skip("requires disposable Alpine with installed PHP")
	}
	if distro.HostFamily() != distro.Alpine || !distro.AlpineNativePHP(version) || os.Geteuid() != 0 {
		t.Fatal("requires root in the Alpine native PHP lab")
	}
	ctx := context.Background()
	original, err := ReadBaseline(distro.Alpine, version)
	if err != nil {
		t.Fatal(err)
	}
	beforeFPM, err := RuntimeModules(ctx, distro.Alpine, version, true, "")
	if err != nil {
		t.Fatal(err)
	}
	beforeCLI, err := RuntimeModules(ctx, distro.Alpine, version, false, "")
	if err != nil {
		t.Fatal(err)
	}
	staged := IonCubeStaged(version)
	overrides := map[string]bool{"sqlite3": false, "pdo_sqlite": false}
	if staged {
		overrides["ioncube"] = true
	}
	profile, err := Build(version, original, beforeFPM, staged, overrides)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("/root", "mpn-php-profile-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	for _, f := range profile {
		if err := os.WriteFile(filepath.Join(dir, f.Name), []byte(f.Text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fpm, err := RuntimeModules(ctx, distro.Alpine, version, true, dir)
	if err != nil {
		// Only the disposable root CI fixture prints runtime diagnostics.
		// The production-facing probe deliberately never relays raw stderr.
		diagnoseProfile(t, distro.Alpine.PHPFPMBinary(version), dir, err)
	}
	cli, err := RuntimeModules(ctx, distro.Alpine, version, false, dir)
	if err != nil {
		diagnoseProfile(t, distro.Alpine.PHPCLIBinary(version), dir, err)
	}
	if err := Verify(beforeFPM, fpm, overrides); err != nil {
		t.Fatal(err)
	}
	if err := Verify(beforeCLI, cli, overrides); err != nil {
		t.Fatal(err)
	}
	after, err := RuntimeModules(ctx, distro.Alpine, version, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(beforeFPM, after, nil); err != nil {
		t.Fatal("shared runtime changed:", err)
	}
	// New profile must leave all distribution scan files byte-for-byte intact.
	again, err := ReadBaseline(distro.Alpine, version)
	if err != nil {
		t.Fatal(err)
	}
	if len(original) != len(again) {
		t.Fatal("distribution scan files changed")
	}
	for i := range original {
		if original[i] != again[i] {
			t.Fatal("distribution scan file changed")
		}
	}
	t.Logf("PHP_PROFILE_PASS version=%s ioncube=%v", version, staged)
}

func diagnoseProfile(t *testing.T, bin, dir string, err error) {
	t.Helper()
	cmd := exec.Command(bin, "-m")
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C", "LC_ALL=C", "HOME=/root", "PHP_INI_SCAN_DIR=" + dir}
	out, runErr := cmd.CombinedOutput()
	t.Fatalf("%v; disposable runtime diagnostic: %v\n%s", err, runErr, out)
}

// Construct a minimal ELF64 dynamic section to exercise vendor metadata
// without executing anything or depending on the test runner's architecture.
func TestIonCubeELFCompatible(t *testing.T) {
	for _, tc := range []struct {
		name    string
		machine elf.Machine
		tag     elf.DynTag
		value   uint64
		want    bool
	}{
		{"aarch64-pic", elf.EM_AARCH64, elf.DT_FLAGS, 0, true},
		{"aarch64-textrel-tag", elf.EM_AARCH64, elf.DT_TEXTREL, 0, false},
		{"aarch64-textrel-flag", elf.EM_AARCH64, elf.DT_FLAGS, uint64(elf.DF_TEXTREL), false},
		{"amd64-unchanged", elf.EM_X86_64, elf.DT_TEXTREL, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := make([]byte, 224)
			copy(b, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
			le := binary.LittleEndian
			le.PutUint16(b[16:], uint16(elf.ET_DYN))
			le.PutUint16(b[18:], uint16(tc.machine))
			le.PutUint32(b[20:], 1)
			le.PutUint64(b[40:], 64)
			le.PutUint16(b[52:], 64)
			le.PutUint16(b[58:], 64)
			le.PutUint16(b[60:], 2)
			// Section 0 is null, section 1 is the dynamic table.
			le.PutUint32(b[128+4:], uint32(elf.SHT_DYNAMIC))
			le.PutUint64(b[128+24:], 192)
			le.PutUint64(b[128+32:], 32)
			le.PutUint64(b[128+48:], 8)
			le.PutUint64(b[128+56:], 16)
			le.PutUint64(b[192:], uint64(tc.tag))
			le.PutUint64(b[200:], tc.value)
			path := filepath.Join(t.TempDir(), "loader.so")
			if err := os.WriteFile(path, b, 0600); err != nil {
				t.Fatal(err)
			}
			if got := ionCubeELFCompatible(path); got != tc.want {
				t.Errorf("ionCubeELFCompatible=%v, want %v", got, tc.want)
			}
		})
	}
	if ionCubeELFCompatible(filepath.Join(t.TempDir(), "missing.so")) {
		t.Fatal("missing loader accepted")
	}
}
