package installer

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"mpn/internal/distro"
	"mpn/internal/security"
	"mpn/internal/tune"
)

const AlpineAdminerFront = "/etc/nginx/http.d/04-mpn-adminer.conf"
const AlpinePMAFront = "/etc/nginx/http.d/02-mpn-pma.conf"

// Database browser HTTPS frontends follow the panel access policy. The
// authenticated reverse proxy and local PHP/database sockets are unchanged.
func AlpineBrowserInstallPlan(key string, profile tune.Profile) (Plan,error) {
	if profile.Resource.Limited() { return nil,fmt.Errorf("database browsers require the full memory profile") }
	f:=distro.Alpine
	php:=pmaPHP
	if !distro.AlpineNativePHP(php) { return nil,fmt.Errorf("browser PHP is not native on Alpine") }
	p:=profile.AlpineLowMemory()
	pkgs:=f.PHPPackages(php,[]string{"cli","fpm","mysql","pgsql","sqlite3","opcache","curl","mbstring","xml","zip","gd","session","ctype","iconv","dom","simplexml","xmlreader","xmlwriter","tokenizer","fileinfo","openssl","phar"})
	if len(pkgs)==0 { return nil,fmt.Errorf("missing browser PHP package mapping") }
	acts:=[]Action{
		Run("sh","-ec","test -f /etc/init.d/mpn-web && test -f /etc/nginx/http.d/01-mpn-panel-lab.conf"),
		Run(append([]string{"apk","add","--no-cache","xz","tar"},pkgs...)...),
		WriteFile(f.PHPConfDir(php)+"99-mpn-opcache.ini",p.OpcacheINIFor(php),0644),
		Run("sh","-ec",fmt.Sprintf("[ ! -e %[1]swww.conf ] || mv %[1]swww.conf %[1]swww.conf.disabled",f.PHPPoolDir(php))),
	}
	var pool,front,nginx,sock,port string
	switch key {
	case "adminer":
		acts=append(acts,Run("sh","-ec",adminerUserScript),Run("sh","-ec",adminerInstallScript))
		files:=AdminerFiles(2610)
		for _, path:=range slices.Sorted(maps.Keys(files)) { acts=append(acts,WriteFile(path,files[path],0644)) }
		pool,front,nginx,sock,port=adminerPool(),AlpineAdminerFront,AdminerNginx(2610,2613),"mpn-adminer","2613"
	case "phpmyadmin":
		acts=append(acts,Run("sh","-ec",pmaUserScript),Run("sh","-ec",pmaInstallScript),Run("sh","-ec",pmaStateScript))
		repl:=strings.NewReplacer("@BACKEND@",PanelSocket,"@PANELPORT@","2610")
		acts=append(acts,WriteFile(pmaDir+"/config.inc.php",pmaConfig(),0644),WriteFile(pmaDir+"/signon.php",repl.Replace(pmaSignon),0644),WriteFile(pmaDir+"/logout.php",repl.Replace(pmaLogout),0644))
		files:=pmaThemeFiles()
		for _, path:=range slices.Sorted(maps.Keys(files)) { acts=append(acts,WriteFile(path,files[path],0644)) }
		pool,front,nginx,sock,port=pmaPool(),AlpinePMAFront,PMANginx(2610,2611),"mpn-pma","2611"
	default: return nil,fmt.Errorf("unknown database browser")
	}
	pool=strings.ReplaceAll(pool,"/run/php/"+sock+".sock","/run/"+f.PHPService(php)+"/"+sock+".sock")
	pool=strings.Replace(pool,"listen.owner = "+distro.WebUser(),"listen.owner = nginx",1)
	pool=strings.Replace(pool,"listen.group = "+distro.WebUser(),"listen.group = nginx\nlisten.mode = 0660",1)
	nginx=strings.ReplaceAll(nginx,"/run/php/"+sock+".sock","/run/"+f.PHPService(php)+"/"+sock+".sock")
	if !AlpinePanelPublic() {
		nginx=strings.Replace(nginx,"listen "+port+" ssl;","listen 127.0.0.1:"+port+" ssl;",1)
		nginx=strings.Replace(nginx,"    listen [::]:"+port+" ssl;\n","",1)
	}
	nginx=strings.ReplaceAll(nginx,security.OffInclude,"")
	acts=append(acts,
		WriteFile(f.PHPPoolDir(php)+sock+".conf",p.BrowserPool(pool),0644),
		Run(f.PHPFPMBinary(php),"-t"),Run("rc-update","add",f.PHPService(php),"default"),Run("rc-service",f.PHPService(php),"restart"),
		WriteFile(front,nginx,0644),Run("nginx","-t"),Run("rc-service","nginx","reload"),
		WriteFile("/etc/init.d/mpn-db-browser-clean",alpineBrowserClean,0755),
		Run("rc-update","add","mpn-db-browser-clean","default"),Run("rc-service","mpn-db-browser-clean","restart"),
		// Allow the privileged helper response to finish before recycling the web
		// process. The OpenRC bootstrap reads the root-owned front and tool group.
		Run("sh","-ec","(sleep 4; rc-service mpn-web restart) </dev/null >/dev/null 2>&1 &"),
	)
	return Plan{{Name:"Alpine "+key+" database browser",Actions:acts}},nil
}

const alpineBrowserClean = `#!/sbin/openrc-run
supervisor=supervise-daemon
command=/bin/sh
command_args="-c 'while :; do if [ -f /etc/nginx/http.d/04-mpn-adminer.conf ]; then /usr/local/bin/mpn db adminerclean -apply || true; fi; if [ -f /etc/nginx/http.d/02-mpn-pma.conf ]; then /usr/local/bin/mpn db pmaclean -apply || true; fi; sleep 300; done'"
respawn_delay=5
respawn_max=5
respawn_period=60
depend() { after postgresql mariadb; }
`
