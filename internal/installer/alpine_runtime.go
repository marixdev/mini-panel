package installer

import (
	"fmt"

	"mpn/internal/distro"
)

// Python uses the native repository interpreter. Node.js versions use the
// separately verified musl archives so multiple majors can coexist.
const AlpinePythonMinor = "3.14"

func AlpineRuntimePlan(kind, version string) (Plan, error) {
	switch kind {
	case "node":
		return AlpineNodePlan(version)
	case "python":
		if version != AlpinePythonMinor {
			return nil, fmt.Errorf("Alpine 3.25 provides native Python %s", AlpinePythonMinor)
		}
		return Plan{{Name: "Native Python " + version, Actions: []Action{
			Run("sh", "-ec", "test ! -e /usr/bin/python3"),
			Run(distro.Alpine.InstallCommand("python3~"+version, "py3-pip")...),
			Run("sh", "-ec", `case "$(python3 --version)" in "Python $1."*) python3 -m pip --version ;; *) exit 1 ;; esac`, "mpn-python-version", version),
		}}}, nil
	default:
		return nil, fmt.Errorf("unknown Alpine runtime %q", kind)
	}
}
