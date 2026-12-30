package phpmodules

import (
	"slices"
	"strings"
	"testing"
)

func TestCompilerOnlyChangesDedicatedOptionalModules(t *testing.T) {
	base := []File{
		{"10-pdo.ini", "extension=pdo.so\n"},
		{"20-pdo_sqlite.ini", "extension=pdo_sqlite.so\n"},
		{"20-sqlite3.ini", "; module\nextension = sqlite3.so ; package\n"},
		{"30-gd.ini", "extension=gd.so\n"},
		{"40-zip.ini", "extension=zip.so\nzip.setting=1\n"},
		{"99-mpn.ini", "memory_limit=128M\n"},
	}
	loaded := []string{"PDO", "SQLite3", "pdo_sqlite", "gd", "zip", "Core", "Zend OPcache"}
	override := map[string]bool{"sqlite3": false, "ioncube": true}
	p, err := Build("8.4", base, loaded, true, override)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != len(base)+1 || p[0].Name != "00-mpn-ioncube.ini" || !strings.Contains(p[0].Text, "/opt/mpn/ioncube/8.4/ioncube_loader.so") {
		t.Fatalf("unexpected profile: %+v", p)
	}
	if !slices.Contains(p, File{"zzzz-mpn-ioncube-jit.ini", "opcache.jit=off\nopcache.jit_buffer_size=0\n"}) {
		t.Fatal("ionCube profile must explicitly disable incompatible JIT only")
	}
	if plain, err := Build("8.4", base, loaded, true, nil); err != nil || !slices.Equal(plain, base) {
		t.Fatalf("inherited config changed: %v %v", plain, err)
	}
	for _, f := range p {
		if f.Name == "20-sqlite3.ini" {
			t.Fatal("requested extension still in scan")
		}
	}
	for _, f := range base {
		if f.Name != "20-sqlite3.ini" && !slices.Contains(p, f) {
			t.Fatalf("unrelated file changed: %s", f.Name)
		}
	}
	after := []string{"PDO", "pdo_sqlite", "gd", "zip", "Core", "Zend OPcache", "ionCube Loader"}
	if err := Verify(loaded, after, override); err != nil {
		t.Fatal(err)
	}
	if err := Verify(loaded, append(after, "SQLite3"), override); err == nil {
		t.Fatal("missed module still loaded")
	}
	if err := Verify(loaded, after[1:], override); err == nil {
		t.Fatal("missed dependency removed")
	}
	for _, bad := range []map[string]bool{{"pdo": false}, {"zip": false}, {"../../../x": true}, {"ioncube": true, "gd.so": false}} {
		if _, err := Build("8.4", base, loaded, true, bad); err == nil {
			t.Fatalf("accepted invalid override %v", bad)
		}
	}
	if _, err := Build("8.4", base, loaded, false, map[string]bool{"ioncube": true}); err == nil {
		t.Fatal("unstaged loader accepted")
	}
	if _, err := Build("../etc", base, loaded, true, override); err == nil {
		t.Fatal("invalid version accepted")
	}
	duplicate := append(slices.Clone(base), File{"80-again.ini", "extension=sqlite3.so\n"})
	if _, err := Build("8.4", duplicate, loaded, true, map[string]bool{"sqlite3": false}); err == nil {
		t.Fatal("ambiguous module accepted")
	}
	if _, err := Build("8.4", append(slices.Clone(base), File{"../../x.ini", ""}), loaded, true, nil); err == nil {
		t.Fatal("unsafe filename accepted")
	}
}

func TestParseModules(t *testing.T) {
	got, err := ParseModules("[PHP Modules]\nCore\nPDO\nionCube Loader\nZend OPcache\n\n[Zend Modules]\nthe ionCube PHP Loader\nZend OPcache\n")
	if err != nil || !slices.Equal(got, []string{"core", "ioncube", "opcache", "pdo"}) {
		t.Fatalf("%v %v", got, err)
	}
	for _, bad := range []string{"PHP: startup warning\n[PHP Modules]\nCore", "[PHP Modules]\n", "[PHP Modules]\nWarning: broken module"} {
		if _, err := ParseModules(bad); err == nil {
			t.Fatalf("accepted invalid output %q", bad)
		}
	}
}

func TestLegacyIonCube24ModuleAlias(t *testing.T) {
	before, err := ParseModules("[PHP Modules]\nCore\nPDO\n[Zend Modules]\n")
	if err != nil {
		t.Fatal(err)
	}
	after, err := ParseModules("[PHP Modules]\nCore\nPDO\n[Zend Modules]\nthe ionCube PHP Loader + ionCube24\n")
	if err != nil || !slices.Equal(after, []string{"core", "ioncube", "pdo"}) {
		t.Fatalf("legacy ionCube alias: %v %v", after, err)
	}
	if err := Verify(before, after, map[string]bool{"ioncube": true}); err != nil {
		t.Fatal(err)
	}
	if err := Verify(before, after, nil); err == nil {
		t.Fatal("unrequested ionCube accepted")
	}
	if err := Verify(before, append(after, "the ionCube PHP Loader + unrelated"), map[string]bool{"ioncube": true}); err == nil {
		t.Fatal("unrelated extension accepted")
	}
	if err := Verify(after, before, map[string]bool{"ioncube": false}); err != nil {
		t.Fatal(err)
	}
}
