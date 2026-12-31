#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory=768m --memory-swap=768m --cpus=1 -v "$RUNNER_TEMP/mail-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc python3 iproute2
printf '\nrc_sys="docker"\n' >> /etc/rc.conf
mkdir -p /run/openrc
printf 'default\n' >/run/openrc/softlevel
cat >/etc/init.d/container-net <<'SERVICE'
#!/sbin/openrc-run
depend() { provide net; }
start() { ip route >/dev/null; }
SERVICE
chmod +x /etc/init.d/container-net
rc-update add container-net default
rc-service container-net start
MPN_ALPINE_MAIL_LAB=1 /opt/test/mail.test -test.run '^TestAlpineMailLabConfigure$' -test.v -test.timeout=8m
for service in postfix dovecot mpn-opendkim; do rc-service "$service" status; done
test -S /var/spool/postfix/opendkim/opendkim.sock
MPN_ALPINE_MAIL_LAB=1 /opt/test/mail.test -test.run '^TestAlpineMailLabRenewCertificate$' -test.v
test -s /usr/share/mpn/mail-autoconfig/example.test.xml
for i in $(seq 1 20); do
 if doveadm auth test ten@example.test 'correct horse battery'; then break; fi
 sleep 1
done
doveadm auth test ten@example.test 'correct horse battery'
python3 - <<'PY'
import email, imaplib, smtplib, socket, ssl, time
ctx=ssl._create_unverified_context() # isolated self-signed test certificate only
expected_cert=ssl.PEM_cert_to_DER_cert(open('/etc/mpn/certs/_mail/fullchain.pem').read())
for attempt in range(20):
    try:
        with ctx.wrap_socket(socket.create_connection(('127.0.0.1',993),timeout=10),server_hostname='mail.example.test') as conn:
            if conn.getpeercert(binary_form=True)==expected_cert:
                break
    except OSError:
        pass
    time.sleep(0.5)
else:
    raise AssertionError('IMAP certificate was not reloaded')
addr='ten@example.test'
password='correct horse battery'
host=socket.gethostbyname(socket.gethostname())
with smtplib.SMTP(host,25,timeout=10,source_address=(host,0)) as smtp:
    smtp.ehlo()
    smtp.mail('outside@example.test')
    code,_=smtp.rcpt('outside@invalid.test')
    assert code >= 400, code
with smtplib.SMTP(host,587,timeout=10) as smtp:
    smtp.ehlo()
    smtp.starttls(context=ctx)
    smtp.ehlo()
    smtp.mail(addr)
    code,_=smtp.rcpt(addr)
    assert code >= 400, code
with smtplib.SMTP('127.0.0.1',587,timeout=10) as smtp:
    smtp.ehlo()
    smtp.starttls(context=ctx)
    smtp.ehlo()
    assert smtp.sock.getpeercert(binary_form=True)==expected_cert
    smtp.login(addr,password)
    smtp.sendmail(addr,['info@example.test'],'From: '+addr+'\r\nTo: info@example.test\r\nSubject: Native Alpine lab\r\n\r\nLocal delivery test\r\n')
with smtplib.SMTP_SSL(host,465,context=ctx,timeout=10) as smtp:
    smtp.login(addr,password)
    assert smtp.sock.getpeercert(binary_form=True)==expected_cert
try:
    conn=socket.create_connection((host,143),timeout=2)
except OSError:
    pass
else:
    conn.close()
    raise AssertionError('private IMAP port 143 is exposed')
for _ in range(30):
    with imaplib.IMAP4_SSL(host,993,ssl_context=ctx,timeout=10) as imap:
        imap.login(addr,password)
        imap.select('INBOX')
        _,data=imap.search(None,'SUBJECT','"Native Alpine lab"')
        if data[0]:
            _,raw=imap.fetch(data[0].split()[-1], '(RFC822)')
            msg=email.message_from_bytes(raw[0][1])
            assert msg['DKIM-Signature'], 'DKIM missing'
            assert 'Local delivery test' in msg.get_payload()
            break
    time.sleep(1)
else:
    raise AssertionError('local delivery did not arrive')
print('PASS: restricted relay, external-interface SMTP 25/465/587, IMAPS 993, private 143, alias delivery and DKIM')
PY
MPN_ALPINE_MAIL_LAB=1 /opt/test/mail.test -test.run '^TestAlpineMailLabStop$' -test.v
for service in postfix dovecot mpn-opendkim; do if rc-service "$service" status; then exit 1; fi; done
test -d /var/vmail/example.test/ten
ALPINE
