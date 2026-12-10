package web

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Version is the program's version, shown in the footer. The main package sets it at start.
var Version = "dev"

// footerView is what the footer of every page shows: the machine on the left, the copyright on the right.
type footerView struct {
	OS, OSLogo, CPU, RAM string
	Year                 int
	Version              string
}

var debianVersion = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*$`)

func osRelease(path string) (name, id string) {
	f, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	var pretty, version string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, value, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		value = strings.Trim(value, `"'`)
		switch key {
		case "PRETTY_NAME":
			pretty = value
		case "ID":
			id = value
		case "VERSION_ID":
			version = value
		}
	}
	if id != "debian" || !debianVersion.MatchString(version) {
		return pretty, id
	}
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(path), "debian_version")); err == nil {
		point := strings.TrimSpace(string(b))
		major, _, _ := strings.Cut(version, ".")
		if pointMajor, _, _ := strings.Cut(point, "."); pointMajor == major && debianVersion.MatchString(point) && strings.Contains(point, ".") {
			version = point
		}
	}
	return "Debian " + version, id
}

func (s *Server) footer() *footerView {
	f := &footerView{OS: s.HostOS, Year: time.Now().Year(), Version: Version}
	if f.OS == "" {
		var id string
		f.OS, id = osRelease("/etc/os-release")
		f.OSLogo = osBrand(id)
	} else {
		id, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(f.OS)), " ")
		f.OSLogo = osBrand(id)
	}
	if s.Mon != nil {
		m := s.Mon.Machine()
		if m.Cores > 0 {
			f.CPU = fmt.Sprintf("%d", m.Cores)
		}
		if m.MemTotalMB > 0 {
			f.RAM = fmtMB(m.MemTotalMB)
		}
	}
	return f
}
