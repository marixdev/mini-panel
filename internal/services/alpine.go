package services

import (
	"fmt"
	"slices"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/monitor"
)

// The Alpine allowlist includes only services with a native adapter. Unported
// installers, per-site caches, and systemd socket-based units must not appear
// as installable or controllable in a partially ported service page.
func alpineDefs() []Def {
	f := distro.Alpine
	defs := []Def{
		{Key: "nginx", Label: "nginx", Group: GroupService, Units: []string{"nginx"}, Actions: []string{Start, Restart, Reload}},
		{Key: "database", Label: "MariaDB", Group: GroupDatabase, Units: []string{f.DBService("mariadb")}, Actions: []string{Start, Stop, Restart}},
		{Key: Postgres, Label: "PostgreSQL", Group: GroupDatabase, Units: []string{"postgresql"}, Actions: []string{Start, Stop, Restart, Reload}},
	}
	for _, v := range distro.AlpinePHPVersions() {
		defs = append(defs, Def{Key: PHPKey(v), Label: "PHP-FPM " + v, Group: GroupPHP, Units: []string{f.PHPService(v)}, Actions: []string{Start, Stop, Restart, Reload}})
	}
	return defs
}

func AlpineStatus(state monitor.UnitState) []Item {
	var out []Item
	for _, d := range alpineDefs() {
		id, st := state(d.Units[0])
		it := Item{Key: d.Key, Label: d.Label, Group: d.Group, Installed: id != "", Unit: id, State: st, Active: st == "active"}
		if it.Installed {
			it.Actions = d.Actions
		} else if d.Key == Postgres {
			it.Installable = true
			it.Series, it.DefaultSeries = PGSeries, "18"
		} else if d.Group == GroupPHP {
			it.Installable = true
		}
		out = append(out, it)
	}
	return out
}

// AlpineControl returns a plan only for an installed, allowlisted service.
// The public key, not a caller-supplied init script name, selects the service.
func AlpineControl(key, action string, state monitor.UnitState) (installer.Plan, error) {
	for _, d := range alpineDefs() {
		if d.Key != key {
			continue
		}
		if !slices.Contains(d.Actions, action) {
			return nil, fmt.Errorf("Alpine service %q cannot be asked to %q", key, action)
		}
		name := d.Units[0]
		id, st := state(name)
		if id != name || st == "unavailable" {
			return nil, fmt.Errorf("Alpine service %q is missing or unavailable", key)
		}
		args, err := distro.Alpine.ServiceCommand(name, action)
		if err != nil {
			return nil, err
		}
		var acts []installer.Action
		if key == "nginx" {
			check, err := distro.Alpine.ServiceCommand(name, "checkconfig")
			if err != nil {
				return nil, err
			}
			acts = append(acts, installer.Run(check...))
		}
		acts = append(acts, installer.Run(args...))
		return installer.Plan{{Name: action + " " + key, Actions: acts}}, nil
	}
	return nil, fmt.Errorf("service %q is not supported by the experimental Alpine adapter", key)
}
