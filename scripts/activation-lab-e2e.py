#!/usr/bin/env python3
"""Dedicated 1.5.1 activation lab. Run on Preview with the approved test account's cookie jar."""
import hashlib, http.cookiejar, json, os, pathlib, re, secrets, ssl, subprocess, sys, urllib.error, urllib.parse, urllib.request
REMOTE = r'''
import base64,http.cookiejar,json,os,pathlib,re,secrets,ssl,subprocess,sys,urllib.error,urllib.parse,urllib.request
from http import HTTPStatus
os.umask(0o077)
d=pathlib.Path("/root/mpn-activation-e2e");d.mkdir(mode=0o700,exist_ok=True)
state=pathlib.Path("/var/lib/mpn-web/activation.json")
base="https://127.0.0.1:2610"
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*a,**kw): return None
jar=http.cookiejar.MozillaCookieJar(str(d/"cookies"))
if (d/"cookies").exists(): jar.load(ignore_discard=True,ignore_expires=True)
op=urllib.request.build_opener(NoRedirect(),urllib.request.HTTPCookieProcessor(jar),urllib.request.HTTPSHandler(context=ssl._create_unverified_context()))
def req(path,form=None):
    r=urllib.request.Request(base+path,data=urllib.parse.urlencode(form).encode() if form is not None else None,headers={"Origin":base,"Referer":base+path})
    try: res=op.open(r,timeout=20)
    except urllib.error.HTTPError as e: res=e
    body=res.read().decode(errors="replace");jar.save(ignore_discard=True,ignore_expires=True)
    return res.code,res.headers.get("Location",""),body
def check(x,msg):
    if not x: raise RuntimeError(msg)
def csrf(body):
    m=re.search(r'name="csrf" value="([^"]+)"',body)
    check(m,"missing CSRF");return m.group(1)
def status(): return json.loads(state.read_text())
mode=sys.argv[1]
if mode=="begin":
    check(subprocess.check_output(["mpn","version"],text=True).strip()=="1.5.1","wrong version")
    check(not pathlib.Path("/var/lib/mpn-web/account.json").exists(),"not fresh admin setup")
    link=subprocess.check_output(["mpn","web","setup-link"],text=True)
    key=re.search(r'[?&]t=([A-Za-z0-9_-]{43})',link)
    check(key,"missing setup link")
    check(req("/setup")[0]==403,"setup key not enforced")
    check(req("/setup?t="+key.group(1))[0]==303,"setup link rejected")
    check(req("/setup")[0]==200,"setup form not available")
    pw=secrets.token_urlsafe(32)
    (d/"pw").write_text(pw)
    check(req("/setup",{"user":"mpnlab","password":pw,"password2":pw})[:2]==(303,"/login"),"admin creation failed")
    check(req("/login",{"user":"mpnlab","password":pw})[0] in (302,303),"login failed")
    check(req("/dashboard")[:2]==(303,"/activation"),"dashboard not gated")
    code,_,html=req("/activation")
    check(code==200,"activation page unavailable")
    check(req("/activation/begin",{})[0]==403,"CSRF not enforced")
    code,_,_=req("/activation/begin",{"csrf":csrf(html)})
    check(code==303,"begin failed")
    s=status();check(s["required"] and not s.get("receipt"),"invalid pending state")
    check(req("/activation/poll",{"csrf":csrf(req("/activation")[2])})[0]==303,"pending poll failed")
    check(not status().get("receipt"),"premature activation")
    print(json.dumps({"code":s["pending"]["code"],"masked":s["pending"]["masked"],"gate":True,"pending":True,"csrf":True}))
elif mode=="poll":
    code,loc,_=req("/activation/poll",{"csrf":csrf(req("/activation")[2])})
    check((code,loc)==(303,"/dashboard"),"receipt not accepted")
    s=status();check(s.get("receipt"),"receipt not persisted")
    check(state.stat().st_mode&0o777==0o600,"receipt filesystem permissions")
    check(req("/dashboard")[0]==200,"dashboard blocked after activation")
    payload=json.loads(base64.urlsafe_b64decode(s["receipt"]["payload"]+"==="))
    print(json.dumps({"cdKey":payload["cdKey"],"id":payload["id"],"uid":payload["uid"],"tokenHash":__import__("hashlib").sha256(s["receipt"]["token"].encode()).hexdigest(),"dashboard":True,"signatureAccepted":True,"privateFile":True}))
elif mode=="reconnect":
    # Simulate lost activation state after reinstall without repartitioning the successful lab.
    # Keep the original state as a private backup; then trigger the standard new request.
    check(status().get("receipt"),"missing original receipt")
    backup=d/"first-activation.json";check(not backup.exists(),"already tested")
    backup.write_bytes(state.read_bytes())
    # Active installation reconnect is the real UI flow, creates a new device proof on the same IP.
    check(req("/activation/begin",{"csrf":csrf(req("/activation")[2])})[0]==303,"reconnect begin failed")
    s=status();check(s.get("receipt") and s.get("receiptPending"),"prior receipt not preserved")
    print(json.dumps({"code":s["pending"]["code"],"masked":s["pending"]["masked"]}))
elif mode=="fresh":
    check(status().get("receipt"),"missing receipt for fresh-state test")
    backup=d/"before-fresh.json";check(not backup.exists(),"fresh-state test already started")
    backup.write_bytes(state.read_bytes())
    previous=json.loads(backup.read_text()); oldhash=__import__("hashlib").sha256(previous["receipt"]["token"].encode()).hexdigest()
    st=state.stat()
    tmp=state.with_name(".activation-lab-fresh.json")
    tmp.write_text(json.dumps({"required":True}));os.chmod(tmp,0o600);os.chown(tmp,st.st_uid,st.st_gid);os.replace(tmp,state)
    check(req("/dashboard")[:2]==(303,"/activation"),"dashboard not gated without receipt")
    check(req("/activation/begin",{"csrf":csrf(req("/activation")[2])})[0]==303,"fresh state begin failed")
    s=status();check(s["required"] and not s.get("receipt"),"fresh state has receipt")
    print(json.dumps({"code":s["pending"]["code"],"masked":s["pending"]["masked"],"oldTokenHash":oldhash}))
elif mode=="cleanup":
    f=pathlib.Path("/root/.ssh/authorized_keys")
    lines=f.read_text().splitlines()
    f.write_text("\n".join(l for l in lines if not l.endswith(" mpn-activation-e2e-115542702"))+"\n")
    print(json.dumps({"removed":True}))
'''
def check(x,msg):
    if not x: raise RuntimeError(msg)
def main():
    os.umask(0o077)
    d=pathlib.Path.home()/".mpn-activation-lab-115542702"
    conn=json.loads((d/"connection.json").read_text())
    ip=conn["ip"];host=conn["host"]
    check(re.fullmatch(r"\d+\.\d+\.\d+\.\d+",ip),"unexpected VM IP")
    check(host.startswith("ssh-ed25519 "),"unexpected host key")
    known=d/"known_hosts";known.write_text(ip+" "+host+"\n")
    def remote(mode):
        opts=["ssh","-i",str(d/"key"),"-o","IdentitiesOnly=yes","-o","BatchMode=yes","-o","ConnectTimeout=10","-o","StrictHostKeyChecking=yes","-o","UserKnownHostsFile="+str(known),"root@"+ip,"python3 - "+mode]
        r=subprocess.run(opts,input=REMOTE,text=True,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=120)
        if r.returncode:
            msg=re.search(r"RuntimeError: ([a-zA-Z0-9 _-]+)",r.stderr)
            raise RuntimeError("lab "+mode+" failed: "+(msg.group(1) if msg else "SSH or internal error"))
        return json.loads(r.stdout)
    # curl reads/writes the actual native NodeBB session; never emits credentials.
    def forum(path,form=None):
        temp=d/"test-response";args=["curl","-sS","--max-time","20","-b",str(d/"cookies"),"-c",str(d/"cookies"),"-o",str(temp),"-w","%{http_code}"]
        if form is not None:
            args.extend(["--data-binary",urllib.parse.urlencode(form),"-H","Content-Type: application/x-www-form-urlencoded"])
        r=subprocess.run(args+["https://preview.mpanel.biz"+path],capture_output=True,text=True,check=True)
        return int(r.stdout),temp.read_text()
    def form_csrf(html):
        m=re.search(r'name="_csrf" value="([^"]+)"',html)
        check(m,"NodeBB signed-in activation form not available");return m.group(1)
    def approve(p):
        parts=ip.split(".");check(p["masked"]==parts[0]+".***.***."+parts[3],"IP masking differs from lab address")
        print("VPS_IP_MASKED_CORRECTLY",flush=True)
        code,html=forum("/activate");check(code==200,"NodeBB activation unavailable")
        csrf=form_csrf(html)
        code,html=forum("/activate",{"_csrf":csrf,"code":p["code"]})
        check(code==200 and "Confirm activation" in html,"NodeBB confirmation preview failed")
        code,_=forum("/activate",{"_csrf":csrf,"code":p["code"],"confirm":"yes"})
        check(code==303,"NodeBB approval failed")
        print("NODEBB_ACCOUNT_APPROVAL_OK",flush=True)
    mode=sys.argv[1] if len(sys.argv)>1 else "begin"
    if mode=="cleanup": print(remote("cleanup"));return
    check(mode in ("begin","reconnect","fresh"),"unknown test mode")
    p=remote(mode)
    if mode=="begin":print("LOCAL_ADMIN_SETUP_GATE_CSRF_AND_PENDING_OK",flush=True)
    elif mode=="fresh":print("NO_LOCAL_RECEIPT_GATE_ENFORCED_OK",flush=True)
    approve(p)
    receipt=remote("poll")
    print("ED25519_RECEIPT_DASHBOARD_ACCESS_AND_PRIVATE_FILE_OK",flush=True)
    code,html=forum("/my-servers")
    check(code==200 and receipt["cdKey"] in html,"server missing from account")
    print("MY_SERVERS_CD_KEY_OK",flush=True)
    if mode=="begin":(d/"receipt-check.json").write_text(json.dumps(receipt))
    else:
        old=json.loads((d/"receipt-check.json").read_text())
        check(old["cdKey"]==receipt["cdKey"] and old["id"]==receipt["id"] and old["uid"]==receipt["uid"],"CD key changed for same IP and account")
        check(old["tokenHash"]!=receipt["tokenHash"],"device token did not rotate")
        print("SAME_ACCOUNT_AND_IP_REUSE_CD_KEY_ROTATE_DEVICE_TOKEN_OK",flush=True)
        if mode=="fresh":
            check(p["oldTokenHash"]!=receipt["tokenHash"],"latest device token was reused")
            print("FRESH_LOCAL_ACTIVATION_STATE_REUSES_CD_KEY_OK",flush=True)
if __name__=="__main__":
    try:main()
    except Exception as e:
        print("E2E_FAILED:",str(e) if isinstance(e,RuntimeError) else type(e).__name__,flush=True);sys.exit(1)
