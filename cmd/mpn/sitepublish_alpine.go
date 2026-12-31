package main

import (
 "flag"
 "fmt"
 "os"

 "mpn/internal/distro"
 "mpn/internal/installer"
 "mpn/internal/provision"
)

// siteAlpinePublish is an explicit root-only opt-in. It does not publish the
// control panel, database browsers, SSH, or alter a provider firewall.
func siteAlpinePublish(args []string) {
 fs := flag.NewFlagSet("site publish", flag.ExitOnError)
 apply := fs.Bool("apply", false, "publish configured Alpine websites on IPv4 and IPv6")
 _ = fs.Parse(args)
 if fs.NArg()!=0 || distro.HostFamily()!=distro.Alpine { fail(fmt.Errorf("site publish is for Alpine only")) }
 st := openStore(defaultDB); defer st.Close()
 sites, err := st.ListSites(); fail(err)
 actions := []installer.Action{installer.WriteFile(provision.AlpinePublicDefault, provision.AlpinePublicDefaultText, 0644)}
 for _, s := range sites {
  path := provision.AlpineVhostPath(s)
  fi, err := os.Lstat(path)
  if os.IsNotExist(err) { continue }; fail(err)
  if !fi.Mode().IsRegular() { fail(fmt.Errorf("refusing non-regular site config %s", path)) }
  conf, err := provision.AlpineVhostFor(s,true); fail(err)
  actions=append(actions,installer.WriteFile(path,conf,0644))
 }
 actions=append(actions,installer.Run("nginx","-t"),installer.Run("sh","-ec", alpineNginxRebind))
 plan:=installer.Plan{{Name:"Daily certificate renewal",Actions:[]installer.Action{
  installer.Run("apk","add","--no-cache","busybox-openrc"),
  installer.Run("sh","-ec", "grep -Eq '^[^#].*run-parts[[:space:]]+/etc/periodic/daily([[:space:]]|$)' /etc/crontabs/root"),
  installer.WriteFile("/etc/periodic/daily/mpn-ssl-renew", "#!/bin/sh\nexec nice -n 10 /usr/local/bin/mpn site ssl-renew -apply\n",0755),
  installer.Run("rc-update","add","crond","default"),installer.Run("rc-service","crond","start"),
 }},{Name:"Public website listeners (80/443 only)",Actions:actions}}
 if !*apply { fmt.Println(plan.String()); return }
 requireLinuxRoot()
 // A package or third-party default server must not be silently removed.
 if fi, err:=os.Lstat(provision.AlpinePublicDefault); err==nil && (!fi.Mode().IsRegular() || !provision.AlpinePublicEnabled()) { fail(fmt.Errorf("existing unmanaged public default configuration")) } else if err!=nil && !os.IsNotExist(err) { fail(err) }
 if err:=runPlanQuiet(plan);err!=nil {
  // The executor restores managed configuration files first. A failed restart
  // must not leave the previous panel/website listener stopped.
  recovery:=runPlanQuiet(installer.Plan{{Name:"Restore previous nginx listeners",Actions:[]installer.Action{installer.Run("nginx","-t"),installer.Run("sh","-ec", alpineNginxRebind)}}})
  if recovery!=nil {fail(fmt.Errorf("publish failed: %v; nginx recovery also failed: %w",err,recovery))}
  fail(err)
 }
 fmt.Println("Alpine websites published; provider and host firewall must allow HTTP/HTTPS.")
}

// OpenRC may report nginx stopped while the old master or workers still hold
// the loopback sockets. A wildcard bind cannot coexist with those sockets.
const alpineNginxRebind = `set -e
if rc-service nginx status >/dev/null 2>&1; then rc-service nginx stop; fi
for i in $(seq 1 100); do
  if ! pidof nginx >/dev/null; then break; fi
  sleep 0.1
done
if pidof nginx >/dev/null; then echo "previous nginx processes did not exit" >&2; exit 1; fi
rc-service nginx start
rc-service nginx status`
