#!/usr/bin/env bash
set -euo pipefail
umask 077
D="$RUNNER_TEMP/rc2-replacement"; mkdir -p "$D"
LABEL=mpn-rc2-primary-replacement-20261231
OLD=115155158
base=https://api.linode.com/v4
api() { curl -fsS --connect-timeout 10 --max-time 45 -H "Authorization: Bearer ${LINODE_TOKEN:?}" -H 'Content-Type: application/json' "$@"; }
keygen() {
  export D
  /usr/bin/python3 - <<'PY'
import hashlib,hmac,os
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives import serialization
seed=hmac.new(os.environ["LINODE_TOKEN"].encode(),b"mini-panel/rc2-primary-replacement-20261231/recovery/v1",hashlib.sha256).digest()
k=Ed25519PrivateKey.from_private_bytes(seed)
p=Path(os.environ["D"])/"key"
p.write_bytes(k.private_bytes(serialization.Encoding.PEM,serialization.PrivateFormat.OpenSSH,serialization.NoEncryption()))
p.chmod(0o600)
(p.parent/"key.pub").write_bytes(k.public_key().public_bytes(serialization.Encoding.OpenSSH,serialization.PublicFormat.OpenSSH)+b" mpn-rc2-replacement-lab\n")
PY
}
opts=(-i "$D/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=8 -o UserKnownHostsFile="$D/known_hosts")
remote() { ssh "${opts[@]}" "root@$(cat "$D/ip")" "$@"; }
verify_package() {
  cd "$RUNNER_TEMP/rc-package"
  grep -Fx 'Commit: 242feefaaf67cf50d612ee70b32c7f3b899d9b58' PROVENANCE
  grep -Fx 'Version: 1.5.0-rc2' PROVENANCE
  sha256sum -c --strict SHA256SUMS
  chmod 700 mpn_linux_amd64 mpn-cloud_linux_amd64
  test "$(./mpn_linux_amd64 version)" = 1.5.0-rc2
}
find_primary() {
  f=$(jq -nc --arg l "$LABEL" '{label:$l}')
  api -H "X-Filter: $f" "$base/linode/instances" > "$D/instances"
  jq -e --arg l "$LABEL" '[.data[]|select(.id!=115155158 and .label==$l and (.tags|index($l)!=null) and .image=="linode/alpine3.25" and .region=="ap-south")] | if length==1 then .[0] else empty end' "$D/instances" > "$D/new.json"
  jq -er .id "$D/new.json" > "$D/id"
  jq -er '.ipv4[0]' "$D/new.json" > "$D/ip"
}
case "${1:?}" in
prepare)
  verify_package
  keygen
  touch "$D/known_hosts"
  ;;
provision)
  if ! find_primary; then
    # Never blindly create another if a matching label already exists.
    jq -e '.data|length==0' "$D/instances" >/dev/null
    jq -n --arg l "$LABEL" --rawfile k "$D/key.pub" '{label:$l,region:"ap-south",type:"g6-nanode-1",image:"linode/alpine3.25",authorized_keys:[($k|rtrimstr("\n"))],tags:["mpn-rc2-test-primary",$l],booted:true}' > "$D/create.json"
    api -X POST --data-binary @"$D/create.json" "$base/linode/instances" > "$D/new.json"
    jq -er '.id|select(.!=115155158)' "$D/new.json" > "$D/id"
    jq -er '.ipv4[0]|select(.!="139.162.33.181")' "$D/new.json" > "$D/ip"
  fi
  id=$(cat "$D/id"); ip=$(cat "$D/ip")
  echo "REPLACEMENT_ID=$id REPLACEMENT_IP=$ip"
  for i in $(seq 1 36); do
    if [ "$(api "$base/linode/instances/$id" | jq -r .status)" = running ]; then break; fi
    sleep 5
  done
  for i in $(seq 1 30); do
    if ssh -i "$D/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o ConnectTimeout=5 -o UserKnownHostsFile="$D/known_hosts" "root@$ip" 'grep -q "^ID=alpine$" /etc/os-release && grep -q "^VERSION_ID=3.25" /etc/os-release' </dev/null; then touch "$D/ready"; break; fi
    sleep 5
  done
  test -f "$D/ready"
  echo 'Replacement SSH verified.'
  # Public host key is nonsecret; pin it in subsequent workflow.
  printf 'REPLACEMENT_HOST_KEY='
  awk 'NR==1 {print $2 " " $3}' "$D/known_hosts"
  ;;
install)
  test -f "$D/ready"
  ip=$(cat "$D/ip")
  remote 'umask 077; mkdir -p /root/mpn-rc2'
  scp "${opts[@]}" "$RUNNER_TEMP/rc-package/mpn_linux_amd64" "root@$ip:/root/mpn-rc2/mpn"
  scp "${opts[@]}" "$RUNNER_TEMP/rc-package/mpn-cloud_linux_amd64" "root@$ip:/root/mpn-rc2/mpn-cloud"
  sha=$(sha256sum "$RUNNER_TEMP/rc-package/mpn_linux_amd64" | cut -d' ' -f1)
  csha=$(sha256sum "$RUNNER_TEMP/rc-package/mpn-cloud_linux_amd64" | cut -d' ' -f1)
  remote "set -eu; printf '%s  %s\\n' '$sha' /root/mpn-rc2/mpn '$csha' /root/mpn-rc2/mpn-cloud | sha256sum -c -; chmod 700 /root/mpn-rc2/mpn /root/mpn-rc2/mpn-cloud; if test ! -e /etc/mpn-alpine-preview; then /root/mpn-rc2/mpn alpine-preview -apply -php 8.4 -engine mariadb -cloud-binary /root/mpn-rc2/mpn-cloud; fi; test \"\$(cat /etc/mpn-alpine-preview)\" = installed; test \"\$(/usr/local/bin/mpn version)\" = 1.5.0-rc2; rc-service mpn-web status; rc-service mpn-root status; nginx -t; nginx -v"
  remote 'set -eu; if ! mpn site show -name rc2lab >/dev/null 2>&1; then mpn site add -name rc2lab -user rc2lab -kind static -host rc2-lab.mpanel.org; fi; mpn site apply -name rc2lab -apply; printf "rc2-live-fixture\n" >/home/rc2lab/htdocs/index.html; mpn site publish -apply; nginx -t'
  curl --noproxy '*' -fsS --retry 5 --retry-delay 2 --max-time 15 --resolve "rc2-lab.mpanel.org:80:$ip" http://rc2-lab.mpanel.org/ | grep -Fx rc2-live-fixture
  echo 'PASS RC2 installed; public HTTP fixture works before DNS cutover.'
  ;;
cleanup)
  # Keep this replacement lab, even if install failed, to diagnose without further VPS churn.
  rm -f "$D/key" "$D/key.pub"
  ;;
*) exit 2;;
esac
