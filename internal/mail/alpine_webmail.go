package mail

import (
 "fmt"
 "strings"

 "mpn/internal/installer"
)

const AlpineWebmailNginxFile="/etc/nginx/http.d/03-mpn-webmail.conf"
const alpineWebmailService=`#!/sbin/openrc-run
description="Mini Panel on-demand webmail"
command="/usr/local/bin/mpn"
command_args="webmail-listen"
command_user="mpn-mail:mpn-mail"
command_background=true
pidfile="/run/mpn-mail-listener.pid"
depend() { need net; use dovecot postfix; }
start_post() {
 for i in $(seq 1 50); do
  if [ -s "$pidfile" ] && kill -0 "$(cat "$pidfile")" 2>/dev/null && netstat -lnt | grep -Eq '127[.]0[.]0[.]1:8781[[:space:]]'; then return 0; fi
  sleep 0.1
 done
 eerror "webmail listener did not become ready"
 return 1
}
`

// Keep the inherited socket loopback-only and preserve the pinned, verified
// webmail binary and its existing idle-exit behavior.
func AlpineWebmailPlan(port int, localBinary string)(installer.Plan,error){
 p,err:=WebmailPlanOn(port,localBinary);if err!=nil{return nil,err}
 for i:=range p {
  var acts []installer.Action
  for _,a:=range p[i].Actions {
   if a.Path==WebmailSocketUnit || a.Path==WebmailServiceUnit {continue}
   if len(a.Args)>0 && a.Args[0]=="systemctl"{continue}
   if a.Path==WebmailNginxFile {
    a.Path=AlpineWebmailNginxFile
    a.Content=strings.ReplaceAll(a.Content,fmt.Sprintf("listen %d ssl;",port),fmt.Sprintf("listen 127.0.0.1:%d ssl;",port))
    a.Content=strings.ReplaceAll(a.Content,fmt.Sprintf("listen [::]:%d ssl;",port),fmt.Sprintf("listen [::1]:%d ssl;",port))
   }
   if len(a.Args)==3 && a.Args[0]=="sh" && strings.Contains(a.Args[2],"useradd --system") {a.Args[2]=strings.ReplaceAll(a.Args[2],"/usr/sbin/nologin","/sbin/nologin")}
   // Alpine has no systemd; the config step does an explicit OpenRC reload.
   if len(a.Args)>1 && a.Args[0]=="nginx" && a.Args[1]=="-s" {continue}
   if len(a.Args)==3 && a.Args[0]=="sh" && strings.Contains(a.Args[2],"systemctl") {continue}
   acts=append(acts,a)
  }
  p[i].Actions=acts
 }
 p[2].Actions=append(p[2].Actions,installer.WriteFile("/etc/init.d/mpn-mail",alpineWebmailService,0755),installer.Run("rc-update","-u"),installer.Run("rc-service","nginx","reload"))
 p[3].Actions=append(p[3].Actions,installer.Run("sh","-ec","if rc-service mpn-mail status >/dev/null 2>&1; then rc-service mpn-mail restart; else rc-service mpn-mail start; fi"),installer.Run("rc-update","add","mpn-mail","default"))
 return p,nil
}

func AlpineWebmailOffPlan()installer.Plan{
 return installer.Plan{{Name:"Stop Alpine webmail",Actions:[]installer.Action{
  installer.Run("sh","-ec","if rc-service mpn-mail status >/dev/null 2>&1; then rc-service mpn-mail stop; fi; if rc-update show default | grep -q mpn-mail; then rc-update del mpn-mail default; fi"),
  installer.Run("rm","-f",AlpineWebmailNginxFile),installer.Run("nginx","-t"),installer.Run("rc-service","nginx","reload"),
 }}}
}
