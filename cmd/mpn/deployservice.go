package main

import (
	"fmt"
	"os"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/provision"
	"mpn/internal/site"
)

func deploySocket(s site.Site) string { return "/run/mpn-deploy-" + s.Name + "/upload.sock" }

func enableDeploy(s site.Site, db string) {
	fail(s.Validate())
	if !s.TLS || s.CustomVhost != "" || !site.SafePath(db) {
		fail(fmt.Errorf("deployment requires a managed HTTPS site"))
	}
	bin, err := os.Executable()
	fail(err)
	if !site.SafePath(bin) {
		fail(fmt.Errorf("invalid Mini Panel executable path"))
	}
	name := "mpn-deploy-" + s.Name
	socket := deploySocket(s)
	unit := fmt.Sprintf(`[Unit]
Description=Mini Panel static deployment for %s

[Service]
Group=%s
RuntimeDirectory=%s
RuntimeDirectoryMode=0750
ExecStart=%s site deploy -action=serve -db=%s -name=%s -socket=%s
Restart=on-failure
NoNewPrivileges=yes
PrivateTmp=yes

[Install]
WantedBy=multi-user.target
`, s.Name, distro.WebUser(), name, bin, db, s.Name, socket)
	snippet := fmt.Sprintf(`location = /.mpn-deploy {
    client_max_body_size 64m;
    proxy_http_version 1.1;
    proxy_set_header Connection "";
    proxy_read_timeout 190s;
    proxy_pass http://unix:%s:/;
}
`, socket)
	conf := "/etc/mpn/deploy-nginx/" + s.Name
	vhost, err := provision.VhostPlan(s, "")
	fail(err)
	plan := installer.Plan{{Name: "Deployment service", Actions: []installer.Action{
		installer.Run("install", "-d", "-m", "0755", conf),
		installer.WriteFile(conf+"/upload.conf", snippet, 0o644),
		installer.WriteFile("/etc/systemd/system/"+name+".service", unit, 0o644),
	}}}
	if distro.IsEL() {
		plan[0].Actions = append(plan[0].Actions, deploySELinuxActions(name)...)
	}
	plan[0].Actions = append(plan[0].Actions,
		installer.Run("systemctl", "daemon-reload"),
		installer.Run("systemctl", "enable", "--now", name+".service"),
	)
	runApply(append(plan, vhost...))
}
