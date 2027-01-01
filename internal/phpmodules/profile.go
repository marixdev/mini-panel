// Package phpmodules builds site-local PHP startup configurations. It never
// modifies a platform's shared php.ini, conf.d directory, or FPM service.
package phpmodules

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"mpn/internal/site"
)

// File is an INI file from the root-owned runtime configuration. The caller
// must ensure it is a trusted regular file (including its symlink target).
type File struct {
	Name string
	Text string
}

// Optional is the deliberately small set of modules eligible for per-site
// controls. Dependencies such as PDO, OpenSSL, mbstring, XML, and sessions
// remain mandatory/inherited. A module may still be built-in or have an
// ambiguous INI file, in which case the compiler refuses to toggle it.
var optional = map[string]bool{
	"bcmath": true, "curl": true, "exif": true, "ftp": true, "gd": true,
	"intl": true, "soap": true, "sockets": true, "sqlite3": true,
	"pdo_sqlite": true, "zip": true, "ioncube": true, "redis": true, "memcached": true,
}

func ValidID(id string) bool { return site.ValidPHPExtension(id) }

var (
	fileName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}\.ini$`)
	// Only recognize an entire standalone assignment. No interpreted PHP ini
	// syntax is emitted from user input. If there are other directives, the
	// file is not eligible for removal; the post-build runtime check is
	// mandatory because a module can also be loaded from the main php.ini.
	extensionLine = regexp.MustCompile(`(?i)^(?:zend_)?extension[ \t]*=[ \t]*([a-zA-Z0-9_./+-]+|"[a-zA-Z0-9_./+-]+"|'[a-zA-Z0-9_./+-]+')[ \t]*(?:;[^\r\n]*)?$`)
)

func moduleID(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "ioncube loader", "the ioncube php loader", "the ioncube php loader + ioncube24", "ioncube":
		return "ioncube"
	case "zend opcache":
		return "opcache"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

func extensionID(line string) string {
	m := extensionLine.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return ""
	}
	name := strings.Trim(m[1], "\"'")
	name = strings.TrimSuffix(filepath.Base(name), ".so")
	if strings.HasPrefix(name, "ioncube_loader_") || name == "ioncube_loader" {
		return "ioncube"
	}
	return moduleID(name)
}

// splitModules recognizes which INI file is a dedicated module snippet. Even
// two uncommented directives make that file ineligible, so user toggles can
// never remove unrelated PHP settings.
func splitModules(text string) (ids []string, dedicated bool) {
	lines := 0
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		lines++
		if id := extensionID(line); id != "" {
			ids = append(ids, id)
		}
	}
	return ids, lines == 1 && len(ids) == 1
}

type Item struct {
	ID     string `json:"id"`
	Loaded bool   `json:"loaded"`
	CanSet bool   `json:"can_set"`
	Reason string `json:"reason,omitempty"`
}

// Catalog describes the runtime's discovered modules. Module names are
// normalized, but never used as filesystem paths or shell fragments.
func Catalog(files []File, loaded []string, ionCubeStaged bool) []Item {
	seen := map[string]bool{}
	count := map[string]int{}
	dedicated := map[string]bool{}
	for _, f := range files {
		ids, single := splitModules(f.Text)
		for _, id := range ids {
			count[id]++
			dedicated[id] = single
		}
	}
	for _, n := range loaded {
		seen[moduleID(n)] = true
	}
	for id := range optional {
		if id == "ioncube" || count[id] > 0 {
			if _, ok := seen[id]; !ok {
				seen[id] = false
			}
		}
	}
	var rows []Item
	for id, on := range seen {
		if id == "" {
			continue
		}
		item := Item{ID: id, Loaded: on}
		switch {
		case !ValidID(id):
			item.Reason = "inherited_or_required"
		case id == "ioncube" && !on && ionCubeStaged && count[id] == 0:
			item.CanSet = true
		case on && count[id] == 1 && dedicated[id]:
			item.CanSet = true
		case id == "ioncube" && !on:
			item.Reason = "no_compatible_loader"
		default:
			item.Reason = "not_a_unique_dynamic_module"
		}
		rows = append(rows, item)
	}
	slices.SortFunc(rows, func(a, b Item) int { return strings.Compare(a.ID, b.ID) })
	return rows
}

// Build clones the runtime's scan files and applies only supported changes.
// The ionCube path is derived exclusively from the known PHP version; there
// is no path, INI syntax or module filename in the request. Other extensions
// may be disabled only when they have a unique standalone enabled snippet.
// Passing true for an inherited loaded module restores the default.
func Build(version string, files []File, loaded []string, ionCubeStaged bool, overrides map[string]bool) ([]File, error) {
	if !site.ValidPHPVersion(version) {
		return nil, fmt.Errorf("unknown PHP version")
	}
	if len(files) > 256 || len(overrides) > len(optional) {
		return nil, fmt.Errorf("PHP profile is too large")
	}
	seen := map[string]bool{}
	total := 0
	for _, f := range files {
		total += len(f.Text)
		if !fileName.MatchString(f.Name) || len(f.Text) > 256<<10 || total > 2<<20 || seen[f.Name] {
			return nil, fmt.Errorf("invalid or duplicate PHP scan file")
		}
		seen[f.Name] = true
	}
	items := map[string]Item{}
	for _, x := range Catalog(files, loaded, ionCubeStaged) {
		items[x.ID] = x
	}
	for id, wanted := range overrides {
		x, ok := items[id]
		if !ValidID(id) || !ok || !x.CanSet {
			return nil, fmt.Errorf("extension %q cannot be changed for this PHP runtime", id)
		}
		if wanted && !x.Loaded && id != "ioncube" {
			return nil, fmt.Errorf("extension %q is not enabled by the installed runtime", id)
		}
	}
	var profile []File
	for _, f := range files {
		ids, dedicated := splitModules(f.Text)
		if dedicated {
			if enabled, set := overrides[ids[0]]; set && !enabled {
				continue
			}
		}
		profile = append(profile, f)
	}
	if on, set := overrides["ioncube"]; set && on && !items["ioncube"].Loaded {
		// Load before the distribution's numbered Zend extension snippets.
		const name = "00-mpn-ioncube.ini"
		if seen[name] {
			return nil, fmt.Errorf("ionCube scan filename already exists")
		}
		profile = append(profile, File{Name: name, Text: "zend_extension=/opt/mpn/ioncube/" + version + "/ioncube_loader.so\n"})
		// ionCube installs opcode handlers incompatible with JIT. Keep
		// OPcache itself enabled, and turn JIT off only in this profile.
		const jitName = "zzzz-mpn-ioncube-jit.ini"
		if seen[jitName] {
			return nil, fmt.Errorf("ionCube JIT scan filename already exists")
		}
		profile = append(profile, File{Name: jitName, Text: "opcache.jit=off\nopcache.jit_buffer_size=0\n"})
	}
	slices.SortFunc(profile, func(a, b File) int { return strings.Compare(a.Name, b.Name) })
	return profile, nil
}

// Verify checks the actual FPM (and separately CLI) module list after using a
// generated profile. Reject missing or added unrelated modules, including
// built-in dependencies or modules also configured in the main php.ini.
// Configuration errors must be checked by the caller before this comparison.
func Verify(before, after []string, overrides map[string]bool) error {
	want := map[string]bool{}
	for _, name := range before {
		want[moduleID(name)] = true
	}
	for id, enabled := range overrides {
		if !ValidID(id) {
			return fmt.Errorf("invalid extension ID")
		}
		if enabled {
			want[id] = true
		} else {
			delete(want, id)
		}
	}
	for _, name := range after {
		id := moduleID(name)
		if !want[id] {
			return fmt.Errorf("unexpected PHP extension %q", id)
		}
		delete(want, id)
	}
	if len(want) != 0 {
		return fmt.Errorf("PHP extension profile did not produce the requested module set")
	}
	return nil
}

// ParseModules parses the output of php(-fpm) -m; callers must reject startup
// warnings from stderr rather than treat a partially loaded runtime as valid.
func ParseModules(output string) ([]string, error) {
	inList, seenHeader := false, false
	var list []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if line == "[PHP Modules]" || line == "[Zend Modules]" {
			inList, seenHeader = true, true
			continue
		}
		if !inList || strings.HasPrefix(line, "[") || len(line) > 128 || strings.ContainsAny(line, ":/\\=\t") {
			return nil, fmt.Errorf("unexpected PHP module output")
		}
		id := moduleID(line)
		if !seen[id] {
			list = append(list, id)
			seen[id] = true
		}
	}
	if !seenHeader || len(list) == 0 {
		return nil, fmt.Errorf("PHP did not report modules")
	}
	slices.Sort(list)
	return list, nil
}
