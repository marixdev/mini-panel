package main

import (
	"os"

	"mpn/internal/installer"
	"mpn/internal/mail"
	"mpn/internal/store"
	"mpn/internal/vhost"
)

// syncMailDiscovery takes the directory from stored state and writes a small
// static response. Requests never open the database or call the root helper.
func syncMailDiscovery(st *store.Store) error {
	on, err := st.MailOn()
	if err != nil {
		return err
	}
	webmail, err := st.Setting(settingWebmail, "off")
	if err != nil {
		return err
	}
	var data string
	if on && webmail == "on" {
		host, err := st.MailHost()
		if err != nil {
			return err
		}
		domains, err := st.MailDomains()
		if err != nil {
			return err
		}
		names := make([]string, 0, len(domains))
		for _, d := range domains {
			names = append(names, d.Name)
		}
		sites, err := st.ListSites()
		if err != nil {
			return err
		}
		data, err = mail.DiscoveryJSON(true, host, names, sites)
		if err != nil {
			return err
		}
	} else {
		if !fileExists(vhost.MailDiscoveryFile) {
			return nil
		}
		data, err = mail.DiscoveryJSON(false, "", nil, nil)
		if err != nil {
			return err
		}
	}
	if old, err := os.ReadFile(vhost.MailDiscoveryFile); err == nil && string(old) == data {
		return nil
	}
	return runPlanQuiet(installer.Plan{{Name: "publish Android mail directory", Actions: []installer.Action{
		installer.Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", vhost.MailAutoconfigDir),
		installer.WriteFile(vhost.MailDiscoveryFile, data, 0o644),
	}}})
}
