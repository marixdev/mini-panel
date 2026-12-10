package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"mpn/internal/installer"
	"mpn/internal/security"
)

func setPanelTunnelIP(on bool) error {
	panel, err := os.ReadFile(panelNginx)
	if err != nil {
		return err
	}
	if !strings.Contains(string(panel), installer.PanelTunnelInclude) {
		return errors.New("update the managed nginx panel configuration with mpn panel migrate -apply first")
	}
	before, err := os.ReadFile(installer.PanelTunnelConf)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	remove := installer.Run("rm", "-f", installer.PanelTunnelConf)
	restore := remove
	if err == nil {
		restore = installer.WriteFile(installer.PanelTunnelConf, string(before), 0o644)
	}
	action := remove
	if on {
		text := security.CloudflareText() + "set_real_ip_from 127.0.0.1;\nset_real_ip_from ::1;\n"
		action = installer.WriteFile(installer.PanelTunnelConf, text, 0o644)
	}
	apply := func(a installer.Action) error {
		return runPlanQuiet(installer.Plan{{Name: "panel tunnel visitor IP", Actions: []installer.Action{
			a, installer.Run("nginx", "-t"), installer.ReloadNginx(),
		}}})
	}
	if err := apply(action); err != nil {
		if rollback := apply(restore); rollback != nil {
			return fmt.Errorf("%w (restoring nginx configuration: %v)", err, rollback)
		}
		return err
	}
	return nil
}
