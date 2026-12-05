#!/usr/bin/env python3
"""Disposable Debian 13 VM only. Run as root; creates/removes test sites."""
import concurrent.futures, json, os, pathlib, socket, sqlite3, subprocess, sys, time, traceback
P=pathlib.Path
report={'status':'running','checks':[],'memory':{}}
log=P('/var/log/mpn-apache-vm-test.log')
def run(*args,check=True,input=None):
 r=subprocess.run(args,text=True,input=input,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=240)
 with log.open('a') as f:f.write('$ '+' '.join(args)+'\n'+r.stdout+'\n')
 if check and r.returncode:raise RuntimeError('command failed: '+' '.join(args)+'\n'+r.stdout[-4000:])
 return r

def mpn(*args,**kw):return run('/usr/local/bin/mpn',*args,**kw)
def check(name,condition):
 if not condition:raise AssertionError(name)
 report['checks'].append(name);save()
def save():
 p=P('/var/www/html/apache-test-report.json');p.parent.mkdir(parents=True,exist_ok=True)
 p.write_text(json.dumps(report,indent=2));p.chmod(0o644)
 if P('/usr/local/sbin/mpn-apache-send-report').exists():
  subprocess.run(['/usr/local/sbin/mpn-apache-send-report'],timeout=30,check=False)
def request(path='/',host='alpha.example.com',headers=()):
 r=run('curl','--silent','--show-error','--max-time','10','-H','Host: '+host,*headers,'-w','\n%{http_code}','http://127.0.0.1'+path)
 body,_,status=r.stdout.rpartition('\n');return int(status),body

def memory(name):
 d={}
 for unit in ['mpn-apache-'+name+'.service','mpn-apache-front-'+name+'.service']:
  out=run('systemctl','show',unit,'-p','MemoryCurrent','-p','MemoryPeak','-p','TasksCurrent').stdout
  d[unit]=dict(x.split('=',1) for x in out.splitlines() if '=' in x)
 return d

def add(name,backend='apache'):
 mpn('site','add','-name',name,'-kind','php','-php','8.4','-host',name+'.example.com','-php-backend',backend)
 mpn('site','apply','-name',name,'-apply')
 root=P('/home')/name/'htdocs'
 (root/'index.php').write_text('<?php echo json_encode(["site"=>"'+name+'","uri"=>$_SERVER["REQUEST_URI"],"remote"=>$_SERVER["REMOTE_ADDR"],"https"=>$_SERVER["HTTPS"]??"","front"=>$_SERVER["HTTP_X_MPN_FRONT"]??""]);')
 (root/'.htaccess').write_text('<IfModule mod_rewrite.c>\nRewriteEngine On\nRewriteCond %{REQUEST_FILENAME} !-f\nRewriteCond %{REQUEST_FILENAME} !-d\nRewriteRule . /index.php [L]\n</IfModule>\n')
 run('chown','-R',name+':www-data',str(root));run('find',str(root),'-type','d','-exec','chmod','2750','{}','+')
 run('find',str(root),'-type','f','-exec','chmod','0640','{}','+')
 return root

def main():
 if '--after-reboot' in sys.argv:
  report.update(json.loads(P('/var/lib/mpn/apache-pre-reboot.json').read_text()))
  for name in ['alpha','bravo']:
   for i in range(15):
    try:
     status,body=request('/',name+'.example.com')
     if status==200 and json.loads(body)['site']==name:break
    except Exception:pass
    time.sleep(1)
   else:raise AssertionError('backend after reboot '+name)
   check('website and isolated backend survive reboot: '+name,True)
  report['status']='passed';report['after_reboot']=True;save();return
 if not P('/etc/mpn-apache-disposable').exists():raise RuntimeError('missing disposable VM marker')
 os.chmod('/var/www/html',0o755)
 # Only our fixed fixture names on the marked disposable VM may be reset.
 for name in ['alpha','bravo','charlie','delta','echo']:
  mpn('site','remove','-name',name,'-purge','-apply',check=False)
 report['memory']['host_before_sites']=P('/proc/meminfo').read_text()
 a=add('alpha');report['memory']['one_site_idle']=memory('alpha');b=add('bravo')
 status,body=request('/pretty/path?x=1');check('IfModule + WordPress-style rewrite',status==200 and json.loads(body)['uri']=='/pretty/path?x=1')
 status,body=request('/index.php/feed');check('PHP PATH_INFO',status==200 and json.loads(body)['site']=='alpha')
 (a/'private').mkdir();(a/'private'/'.htaccess').write_text('Require all denied\n');(a/'private'/'secret.txt').write_text('PRIVATE-SECRET')
 (a/'blocked.txt').write_text('BLOCKED-SECRET')
 with (a/'.htaccess').open('a') as f:f.write('<Files "blocked.txt">\nRequire all denied\n</Files>\n')
 run('chown','-R','alpha:www-data',str(a))
 for path in ['/private/secret.txt','/blocked.txt','/.htaccess']:
  status,body=request(path);check('access denied '+path,status==403 and 'SECRET' not in body)
 # Header spoofing from a public request must not reach the backend as trusted IP/scheme.
 status,body=request('/',headers=('-H','X-Real-IP: 198.51.100.7','-H','X-Forwarded-Proto: https'))
 d=json.loads(body);check('front overwrites spoofed IP and scheme',status==200 and d['remote']=='127.0.0.1' and d['https']!='on' and not d['front'])
 for target in ['/run/php/bravo.apache.sock','/run/mpn-apache-front/bravo.sock','/run/mpn-apache-front/alpha.sock']:
  r=run('runuser','-u','alpha','--','python3','-c','import socket; s=socket.socket(socket.AF_UNIX);s.connect('+repr(target)+')',check=False)
  check('site user cannot open protected socket '+target,r.returncode!=0)
 pids=[]
 for name in ['alpha','bravo']:
  pid=run('systemctl','show','--value','-p','MainPID','mpn-apache-'+name+'.service').stdout.strip();pids.append(pid)
  uid=run('ps','-o','user=','-p',pid).stdout.strip();check('Apache non-root UID '+name,uid==name)
  check('FPM socket private '+name,oct(P('/run/php/'+name+'.apache.sock').stat().st_mode&0o777)=='0o600')
 ns=[os.readlink('/proc/'+pid+'/ns/net') for pid in pids]
 check('distinct private networks',len(set(ns+[os.readlink('/proc/1/ns/net')]))==3)
 check('no host backend listener',':8081' not in run('ss','-ltn').stdout)
 (b/'victim.php').write_text('<?php echo "BRAVO-PRIVATE-EXECUTION";')
 (a/'cross.php').write_text('<?php echo "ALPHA";')
 with (a/'.htaccess').open('a') as f:f.write('RewriteRule ^cross.php$ - [H=proxy:unix:/run/php/bravo.apache.sock|fcgi://localhost/]\n')
 status,body=request('/cross.php');check('rewrite handler cannot invoke other FPM pool','BRAVO-PRIVATE-EXECUTION' not in body and status>=400)
 os.symlink('/home/bravo/htdocs/victim.php',a/'outside.php')
 status,body=request('/outside.php');check('cross-home symlink denied','BRAVO-PRIVATE-EXECUTION' not in body and status>=400)
 run('systemctl','restart','php8.4-fpm')
 check('PHP-FPM restart keeps Apache sites available',request('/')[0]==200 and request('/', 'bravo.example.com')[0]==200)
 report['memory']['two_sites_idle']={name:memory(name) for name in ['alpha','bravo']}
 def load(_):
  status,body=request('/');return status==200
 with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:check('40 requests, concurrency 4',all(pool.map(load,range(40))))
 report['memory']['after_load']=memory('alpha')
 mpn('backup','create','-site','alpha','-apply')
 manifests=sorted(P('/var/backups/mpn/alpha').glob('*/MANIFEST'))
 if not manifests:manifests=sorted(P('/var/lib/mpn/backups/alpha').glob('*/MANIFEST'))
 check('backup manifest records Apache requirement',bool(manifests) and 'php_backend=apache' in manifests[-1].read_text())
 mpn('site','set','-name','alpha','-php-backend','nginx','-apply')
 status,body=request('/');check('switch to nginx serves PHP',status==200 and json.loads(body)['site']=='alpha')
 blocked=mpn('backup','restore','-site','alpha','-files','-apply',check=False)
 check('Apache backup refuses nginx target',blocked.returncode!=0 and 'requires Apache' in blocked.stdout)
 check('Apache disabled after switch',run('systemctl','is-active','--quiet','mpn-apache-alpha.service',check=False).returncode!=0)
 # Inject an invalid nginx configuration after backend startup: persisted state must remain nginx and runtime recovery must stop Apache.
 (P('/etc/nginx/conf.d')/'mpn-intentionally-invalid.conf').write_text('this_is_not_an_nginx_directive;\n')
 failed=mpn('site','set','-name','alpha','-php-backend','apache','-apply',check=False)
 (P('/etc/nginx/conf.d')/'mpn-intentionally-invalid.conf').unlink()
 check('invalid front config rejects switch',failed.returncode!=0)
 check('failed switch does not persist Apache', sqlite3.connect('/var/lib/mpn/mpn.db').execute("select php_backend from sites where name='alpha'").fetchone()[0]=='nginx')
 mpn('site','set','-name','alpha','-php-backend','apache','-apply')
 status,body=request('/');check('switch back to Apache',status==200 and json.loads(body)['site']=='alpha')
 check('other site unaffected',request('/', 'bravo.example.com')[0]==200)
 for name in ['charlie','delta','echo']:add(name)
 report['memory']['five_sites_idle']={name:memory(name) for name in ['alpha','bravo','charlie','delta','echo']}
 report['memory']['host_five_sites']=P('/proc/meminfo').read_text()
 for name in ['charlie','delta','echo']:
  mpn('site','remove','-name',name,'-purge','-apply')
 check('remove isolated sites keeps other sites running',request('/')[0]==200 and request('/', 'bravo.example.com')[0]==200)
 report['status']='awaiting_reboot';save()
 P('/var/lib/mpn/apache-pre-reboot.json').write_text(json.dumps(report))
 P('/etc/systemd/system/mpn-apache-vm-verify.service').write_text('[Unit]\nAfter=nginx.service network.target\nWants=nginx.service\n[Service]\nType=oneshot\nExecStart=/usr/bin/python3 /opt/mpn-apache-test/scripts/apache-vm-test.py --after-reboot\n[Install]\nWantedBy=multi-user.target\n')
 run('systemctl','daemon-reload');run('systemctl','enable','mpn-apache-vm-verify.service')
 run('systemctl','reboot')

if __name__=='__main__':
 try:main()
 except Exception as exc:
  report['status']='failed';report['error']=str(exc);report['traceback']=traceback.format_exc();save();raise
