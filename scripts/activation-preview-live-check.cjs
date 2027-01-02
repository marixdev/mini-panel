// Live Preview server-side test, using a freshly registered disposable account.
// No real production traffic; secrets and full IPs are never logged.
const fs=require('node:fs'), path=require('node:path'), os=require('node:os'), crypto=require('node:crypto'), {spawnSync}=require('node:child_process');
const d=path.join(os.homedir(),'.mpn-activation-lab-115542702');
const origin='https://preview.mpanel.biz';
const pub=crypto.createPublicKey({key:Buffer.concat([Buffer.from('302a300506032b6570032100','hex'),Buffer.from('MGiz6MEb9XxQ2euVkiB1nFVZkQk8op3eOHWT94Hc5jE','base64url')]),format:'der',type:'spki'});
function check(ok,label){if(!ok)throw new Error(label)}
function request(route,{form,body,guest=false}={}){
 const file=path.join(d,'synthetic-response');
 const args=['-sS','--max-time','20','-o',file,'-w','%{http_code}'];
 if(!guest)args.push('-b',path.join(d,'cookies'),'-c',path.join(d,'cookies'));
 if(body)args.push('-H','Content-Type: application/json','--data-binary',JSON.stringify(body));
 if(form)args.push('-H','Content-Type: application/x-www-form-urlencoded','--data-binary',new URLSearchParams(form).toString());
 const p=spawnSync('curl',[...args,origin+route],{encoding:'utf8'});
 check(p.status===0,'transport failure');
 return {status:Number(p.stdout),text:fs.readFileSync(file,'utf8')};
}
function csrf(t){const m=t.match(/name="_csrf" value="([^"]+)"/);check(m,'missing authenticated CSRF');return m[1]}
const hash=v=>crypto.createHash('sha256').update(v).digest('hex');
function start(){
 const secret=crypto.randomBytes(32).toString('hex'),proof=hash(secret);
 const osName='Debian GNU/Linux 13';
 const r=request('/api/mpn/v1/activation/begin',{body:{os:osName,proof},guest:true});
 check(r.status===200,'begin API rejected');const p=JSON.parse(r.text);
 check(/^[a-f0-9]{32}$/.test(p.code)&&p.expires>Date.now(),'invalid pending response');
 check(/^(?:\d{1,3}\.\*{3}\.\*{3}\.\d{1,3}|[a-f0-9]+(?::\*{4}){6}:[a-f0-9]+)$/i.test(p.masked),'unmasked or malformed IP');
 const poll={code:p.code,secret};const pending=request('/api/mpn/v1/activation/poll',{body:poll,guest:true});
 check(pending.status===200&&JSON.parse(pending.text).status==='pending','pending not enforced');
 check(request('/api/mpn/v1/activation/poll',{body:{code:p.code,secret:crypto.randomBytes(32).toString('hex')},guest:true}).status===401,'wrong device proof accepted');
 const page=request('/activate');check(page.status===200,'activation page unavailable');const token=csrf(page.text);
 const preview=request('/activate',{form:{_csrf:token,code:p.code}});
 check(preview.status===200&&preview.text.includes('Confirm activation')&&preview.text.includes(p.masked)&&preview.text.includes(osName),'confirmation preview failed');
 check(request('/activate',{form:{_csrf:token,code:p.code,confirm:'yes'}}).status===303,'approval failed');
 const approved=request('/api/mpn/v1/activation/poll',{body:poll,guest:true});check(approved.status===200,'receipt missing');const receipt=JSON.parse(approved.text);
 check(receipt.status==='active','not active');const payload=Buffer.from(receipt.payload,'base64url');
 check(crypto.verify(null,payload,pub,Buffer.from(receipt.signature,'base64url')),'invalid Ed25519 signature');
 const license=JSON.parse(payload);
 check(license.proof===proof&&license.uid>0&&/^MPN-(?:[A-F0-9]{5}-){3}[A-F0-9]{5}$/.test(license.cdKey),'invalid license');
 const servers=request('/my-servers');check(servers.status===200&&servers.text.includes(license.cdKey)&&servers.text.includes(p.masked),'server not visible to account');
 return {p,poll,license,token:receipt.token,servers};
}
try{
 const guest=request('/activate',{guest:true});check(guest.status===200&&guest.text.includes('Create account'),'guest registration link missing');console.log('GUEST_REGISTRATION_PROMPT_OK');
 const a=start();console.log('MASKED_IP_OS_PENDING_WRONG_PROOF_ACCOUNT_APPROVAL_SIGNATURE_AND_MY_SERVERS_OK');
 const b=start();check(a.p.masked===b.p.masked&&a.license.id===b.license.id&&a.license.uid===b.license.uid&&a.license.cdKey===b.license.cdKey,'same IP/account generated new license');
 check(a.token!==b.token,'support credential not rotated');
 check(request('/api/mpn/v1/activation/poll',{body:a.poll,guest:true}).status===409,'old credential still valid');console.log('SAME_IP_ACCOUNT_CD_KEY_REUSE_AND_DEVICE_ROTATION_OK');
 check(request('/my-servers/revoke',{form:{_csrf:csrf(b.servers.text),id:b.license.id}}).status===303,'revoke failed');
 check(request('/api/mpn/v1/activation/poll',{body:b.poll,guest:true}).status===409,'revoked token still accepted');console.log('REVOCATION_OK');
 console.log('LIVE_PREVIEW_SERVER_SIDE_E2E_PASS');
}catch(e){console.log('LIVE_PREVIEW_TEST_FAILED:',e.message);process.exit(1)}
