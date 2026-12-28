package installer

import (
	"fmt"

	"mpn/internal/distro"
)

// SQLitePlan installs the OS-maintained CLI and its library dependencies only.
// SQLite is embedded; there is no service to start or port to expose.
func SQLitePlan(f distro.Family) (Plan, error) {
	pkg := "sqlite3"
	switch f {
	case distro.Debian:
	case distro.EL, distro.Alpine:
		pkg = "sqlite"
	default:
		return nil, fmt.Errorf("SQLite is not supported for this platform")
	}
	return Plan{{Name: "SQLite", Actions: []Action{
		Run("sh", "-c", f.RefreshScript()),
		Run(f.InstallCommand(pkg)...),
		Run("/usr/bin/sqlite3", "--version"),
	}}}, nil
}
