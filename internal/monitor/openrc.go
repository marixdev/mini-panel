package monitor

import (
	"context"
	"errors"
	"os/exec"
	"time"

	"mpn/internal/distro"
)

// OpenRCState uses the same JSON state names as SystemdState. It accepts only
// validated OpenRC service names and distinguishes a missing service from a
// service that exists but whose status could not be read.
func OpenRCState(name string) (string, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	f := distro.Alpine
	exists, err := f.ServiceCommand(name, "exists")
	if err != nil || exec.CommandContext(ctx, exists[0], exists[1:]...).Run() != nil {
		return "", ""
	}
	status, err := f.ServiceCommand(name, "status")
	if err != nil {
		return name, "unavailable"
	}
	err = exec.CommandContext(ctx, status[0], status[1:]...).Run()
	if err == nil {
		return name, "active"
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return name, openRCExitState(exit.ExitCode())
	}
	return name, "unavailable"
}

// Codes from OpenRC's openrc-run default status implementation.
func openRCExitState(code int) string {
	switch code {
	case 0:
		return "active"
	case 3, 16:
		return "inactive"
	case 4:
		return "deactivating"
	case 8:
		return "activating"
	case 32:
		return "failed"
	default:
		return "unavailable"
	}
}
