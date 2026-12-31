#!/usr/bin/env bash
set -euo pipefail
umask 077
D="$RUNNER_TEMP/rc2-cutover"; mkdir -p "$D"
LABEL=mpn-rc2-primary-replacement-20261231
OLD=115155158
DOMAIN=rc2-lab.mpanel.org
base=https://api.linode.com/v4
api() { curl -fsS --connect-timeout 10 --max-time 45 -H "Authorization: Bearer ${LINODE_TOKEN:?}" -H 'Content-Type: application/json' "$@"; }
opts=(-i "$D/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=8 -o UserKnownHostsFile="$D/known_hosts")
remote() { ssh "${opts[@]}" "root@${NEW_IP:?}" "$@"; }
verify_new() { api "$base/linode/instances/${NEW_ID:?}" | jq -e --arg ip "$NEW_IP" --arg l "$LABEL" '.id!=115155158 and .label==$l and .image=="linode/alpine3.25" and (.tags|index($l)!=null) and (.ipv4|index($ip)!=null) and .status=="running"' >/dev/null; }
case "${1:?}" in
prepare)
  verify_new
  export D
  /usr/bin/python3 - <<'PY'
import hashlib,hmac,os
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives import serialization
seed=hmac.new(os.environ["LINODE_TOKEN"].encode(),b"mini-panel/rc2-primary-replacement-20261231/recovery/v1",hashlib.sha256).digest()
p=Path(os.environ["D"])/"key"
p.write_bytes(Ed25519PrivateKey.from_private_bytes(seed).private_bytes(serialization.Encoding.PEM,serialization.PrivateFormat.OpenSSH,serialization.NoEncryption()))
p.chmod(0o600)
PY
  printf '%s %s\n' "$NEW_IP" "$HOST_KEY" > "$D/known_hosts"
  remote 'test "$(cat /etc/mpn-alpine-preview)" = installed; test "$(mpn version)" = 1.5.0-rc2; nginx -t'
  ;;
tls)
  for i in $(seq 1 75); do
    a="$(dig +short +time=3 +tries=1 @1.1.1.1 "$DOMAIN" A | sort -u)"
    b="$(dig +short +time=3 +tries=1 @8.8.8.8 "$DOMAIN" A | sort -u)"
    if [ "$a" = "$NEW_IP" ] && [ "$b" = "$NEW_IP" ]; then touch "$D/dns-ready"; break; fi
    sleep 5
  done
  test -f "$D/dns-ready"
  echo "Two independent public resolvers confirmed $DOMAIN -> $NEW_IP."
  if curl --noproxy '*' -fsS --max-time 15 "https://$DOMAIN/" | grep -Fxq rc2-live-fixture; then
    echo 'Trusted HTTPS already works; no duplicate certificate request.'
  else
    curl --noproxy '*' -fsS --max-time 15 "http://$DOMAIN/" | grep -Fx rc2-live-fixture
    remote 'mpn site ssl -name rc2lab -staging -apply'
    remote 'mpn site ssl -name rc2lab -apply'
  fi
  curl --noproxy '*' -fsS --retry 5 --retry-delay 2 --max-time 15 "https://$DOMAIN/" | grep -Fx rc2-live-fixture
  openssl s_client -connect "$NEW_IP:443" -servername "$DOMAIN" -verify_hostname "$DOMAIN" -verify_return_error </dev/null 2>/dev/null | openssl x509 -noout -issuer -subject -dates -ext subjectAltName
  echo 'PASS: real Cloudflare DNS-only A record, HTTP-01 staging and trusted Let’s Encrypt HTTPS.'
  ;;
panel)
  # Explicitly expose only this disposable review panel, using its valid domain certificate.
  remote 'set -eu
f=/etc/nginx/http.d/01-mpn-panel-lab.conf
test "$(cat /etc/mpn-alpine-preview)" = installed
test -r /etc/mpn/certs/rc2lab/fullchain.pem
test -r /etc/mpn/certs/rc2lab/privkey.pem
cp -p "$f" /root/mpn-rc2/panel-before-public.conf
sed -i -e "s/listen 127.0.0.1:2610 ssl;/listen 0.0.0.0:2610 ssl;/" -e "s/server_name localhost;/server_name rc2-lab.mpanel.org;/" -e "s@/etc/mpn/certs/_panel/@/etc/mpn/certs/rc2lab/@g" "$f"
if ! nginx -t || ! rc-service nginx reload; then cp -p /root/mpn-rc2/panel-before-public.conf "$f"; rc-service nginx reload || true; exit 1; fi'
  curl --noproxy '*' -fsS --retry 5 --retry-delay 2 --max-time 15 -o /dev/null "https://$DOMAIN:2610/"
  remote 'mpn web setup-link -quiet' | sed -E "s#^https://[^/]+/setup#https://$DOMAIN:2610/setup#" > "$D/setup-link"
  if [ -s "$D/setup-link" ]; then
    grep -Eq '^https://rc2-lab\.mpanel\.org:2610/setup\?t=[A-Za-z0-9_-]{43}$' "$D/setup-link"
    openssl pkeyutl -encrypt -pubin -inkey .github/rc2-replacement-review.pub -pkeyopt rsa_padding_mode:oaep -pkeyopt rsa_oaep_md:sha256 -in "$D/setup-link" | base64 -w0 > "$D/encrypted"
    printf 'ENCRYPTED_REVIEW_LINK=%s\n' "$(cat "$D/encrypted")"
  fi
  rm -f "$D/setup-link"
  echo 'PASS: review panel responds on trusted HTTPS port 2610.'
  ;;
retire)
  verify_new
  test "$(dig +short @1.1.1.1 "$DOMAIN" A)" = "$NEW_IP"
  curl --noproxy '*' -fsS --max-time 15 "https://$DOMAIN/" | grep -Fxq rc2-live-fixture
  # Identify the specific already-rebuilt old test lab; never delete a replacement or other machine.
  api "$base/linode/instances/$OLD" > "$D/old.json"
  jq -e '.id==115155158 and .image=="linode/alpine3.25" and (.ipv4|index("139.162.33.181")!=null) and (.tags|index("mpn-rc2-authorized-rebuild-20261231")!=null)' "$D/old.json" >/dev/null
  api -X DELETE "$base/linode/instances/$OLD" >/dev/null
  code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 20 -H "Authorization: Bearer $LINODE_TOKEN" "$base/linode/instances/$OLD")
  test "$code" = 404
  echo 'Old authorized disposable lab 115155158 deleted; API confirms HTTP 404.'
  ;;
cleanup)
  rm -f "$D/key" "$D/setup-link"
  ;;
*) exit 2;;
esac
