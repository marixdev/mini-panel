package installer

import (
	"fmt"

	"mpn/internal/distro"
)

// Native runtime majors in the Alpine 3.25 repositories. Never fetch a
// glibc binary for Alpine, nor replace an already installed runtime.
const AlpineNodeMajor = "26"
const AlpinePythonMinor = "3.14"

func AlpineRuntimePlan(kind, version string) (Plan, error) {
	switch kind {
	case "node":
		if version != AlpineNodeMajor {
			return nil, fmt.Errorf("Alpine 3.25 provides native Node.js %s", AlpineNodeMajor)
		}
		return Plan{{Name: "Native Node.js " + version, Actions: []Action{
			Run("sh", "-ec", "test ! -e /usr/bin/node"),
			Run(distro.Alpine.InstallCommand("nodejs~"+version, "npm")...),
			Run("sh", "-ec", `case "$(node --version)" in "v$1."*) npm --version ;; *) exit 1 ;; esac`, "mpn-node-version", version),
		}}}, nil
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
