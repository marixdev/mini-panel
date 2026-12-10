package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"mpn/internal/installer"
	"mpn/internal/security"
)

// addPanelTunnelInclude upgrades an existing socket-based panel without rewriting its listeners or other configuration.
func addPanelTunnelInclude(conf string) (string, error) {
	if strings.Contains(conf, "include "+installer.PanelTunnelInclude+";") {
		return conf, nil
	}
	const serverName = "    server_name _;"
	if strings.Count(conf, serverName) != 1 {
		return "", errors.New("the managed nginx panel server could not be identified")
	}
	conf = strings.Replace(conf, serverName, serverName+"\n    include "+installer.PanelTunnelInclude+";", 1)
	const realIP = "proxy_set_header X-Real-IP $remote_addr;"
	return strings.ReplaceAll(conf, realIP, realIP+"\n        proxy_set_header CF-Connecting-IP \"\";"), nil
}

func migratePanelTunnel(apply bool) error {
	body, err := os.ReadFile(installer.PanelConfFile)
	if err != nil {
		return err
	}
	conf, err := addPanelTunnelInclude(string(body))
	if err != nil {
		return err
	}
	if conf == string(body) {
		return nil
	}
	plan := installer.Plan{{Name: "Cloudflare Tunnel support for nginx", Actions: []installer.Action{
		installer.WriteFile(installer.PanelConfFile, conf, 0o644),
		installer.Run("nginx", "-t"), installer.ReloadNginx(),
	}}}
	if !apply {
		fmt.Print(plan)
		return nil
	}
	return runPlanQuiet(plan)
}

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
