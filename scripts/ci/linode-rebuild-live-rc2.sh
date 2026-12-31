#!/usr/bin/env bash
set -euo pipefail
umask 077
D="$RUNNER_TEMP/mpn-live"; mkdir -p "$D"
PRIMARY_ID=115155158; PRIMARY_IP=139.162.33.181; REGION=ap-south
LABEL="mpn-dns-rc2-${GITHUB_RUN_ID}-${GITHUB_RUN_ATTEMPT}"
GATE=lish-ap-south.linode.com
GATE_FP='SHA256:+gcOBQjBvMDrGuxKQdmV+fs7+sWqQ9e4khIFYlPvooM'
api() { curl -fsS --connect-timeout 10 --max-time 45 -H "Authorization: Bearer ${LINODE_TOKEN:?}" -H 'Content-Type: application/json' "$@"; }
base=https://api.linode.com/v4
instance() { api "$base/linode/instances/$1"; }
verify_primary() { instance "$PRIMARY_ID" | jq -e --arg ip "$PRIMARY_IP" --arg region "$REGION" '.id==115155158 and .region==$region and .image=="linode/alpine3.25" and (.ipv4|index($ip)!=null)' >/dev/null; }
wait_status() { local id="$1" state="$2"; for i in $(seq 1 72); do if [ "$(instance "$id" | jq -r .status)" = "$state" ]; then return 0; fi; sleep 5; done; return 1; }
keyopts=(-i "$D/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=8 -o UserKnownHostsFile="$D/known_hosts")
primary() { ssh "${keyopts[@]}" "root@$PRIMARY_IP" "$@"; }
secondary() { ssh "${keyopts[@]}" "root@$(cat "$D/secondary-ip")" "$@"; }
case "${1:?}" in
prepare)
  cd "$RUNNER_TEMP/rc-package"
  grep -Fx 'Commit: 242feefaaf67cf50d612ee70b32c7f3b899d9b58' PROVENANCE
  grep -Fx 'Version: 1.5.0-rc2' PROVENANCE
  sha256sum -c --strict SHA256SUMS
  chmod 700 mpn_linux_amd64 mpn-dns-agent_linux_amd64
  test "$(./mpn_linux_amd64 version)" = 1.5.0-rc2
  test "$(./mpn-dns-agent_linux_amd64 version)" = 1.5.0-rc2
  ssh-keygen -q -t ed25519 -N '' -f "$D/key" -C "$LABEL"
  touch "$D/known_hosts"
  ;;
recover)
  verify_primary
  # One destructive rebuild was expressly authorized, never repeat on action re-run.
  test "$GITHUB_RUN_ATTEMPT" = 1
  instance "$PRIMARY_ID" > "$D/before-rebuild.json"
  jq -e '.tags | index("mpn-rc2-authorized-rebuild-20261231")==null' "$D/before-rebuild.json" >/dev/null || { echo 'Rebuild authorization already consumed; refusing another disk wipe.'; exit 1; }
  # A separate lab-only recovery key can be recreated solely by a runner that
  # already has the Linode API secret. Do not lose SSH access between sessions.
  export D
  /usr/bin/python3 - <<'PY'
import hashlib, hmac, os
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives import serialization
seed=hmac.new(os.environ["LINODE_TOKEN"].encode(), b"mini-panel/linode-115155158/rc2-lab-recovery/v1", hashlib.sha256).digest()
key=Ed25519PrivateKey.from_private_bytes(seed)
p=Path(os.environ["D"])/"lab-recovery"
p.write_bytes(key.private_bytes(serialization.Encoding.PEM,serialization.PrivateFormat.OpenSSH,serialization.NoEncryption()))
p.chmod(0o600)
(p.parent/"lab-recovery.pub").write_bytes(key.public_key().public_bytes(serialization.Encoding.OpenSSH,serialization.PublicFormat.OpenSSH)+b" mpn-rc2-lab-recovery\n")
PY
  jq '{tags:((.tags // [])+["mpn-rc2-authorized-rebuild-20261231"] | unique)}' "$D/before-rebuild.json" > "$D/rebuild-tag.json"
  api -X PUT --data-binary @"$D/rebuild-tag.json" "$base/linode/instances/$PRIMARY_ID" >/dev/null
  verify_primary
  jq -n --rawfile k "$D/key.pub" --rawfile r "$D/lab-recovery.pub" '{image:"linode/alpine3.25",authorized_keys:[($k|rtrimstr("\n")),($r|rtrimstr("\n"))],booted:true}' > "$D/rebuild.json"
  echo "Rebuilding only approved disposable VPS $PRIMARY_ID at $PRIMARY_IP."
  # Provider operation: destroys the old test disk, preserves the Linode instance/IP.
  api -X POST --data-binary @"$D/rebuild.json" "$base/linode/instances/$PRIMARY_ID/rebuild" > "$D/rebuild-result.json"
  touch "$D/rebuild-requested"
  # Do not accept an SSH answer from the previous OS while the rebuild is pending.
  sleep 15
  wait_status "$PRIMARY_ID" running
  verify_primary
  for i in $(seq 1 60); do
    if ssh -i "$D/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o ConnectTimeout=5 -o UserKnownHostsFile="$D/known_hosts" "root@$PRIMARY_IP" 'set -eu; grep -q "^ID=alpine$" /etc/os-release; grep -q "^VERSION_ID=3.25" /etc/os-release; test ! -e /usr/local/bin/mpn; test ! -e /etc/mpn-alpine-preview' </dev/null; then touch "$D/primary-ready"; break; fi
    sleep 5
  done
  test -f "$D/primary-ready"
  # Verify both keys now, before installing the panel.
  ssh -i "$D/lab-recovery" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=5 -o UserKnownHostsFile="$D/known_hosts" "root@$PRIMARY_IP" 'true'
  rm -f "$D/lab-recovery"
  echo 'Fresh Alpine primary verified; scoped recovery authentication works.'
  ;;
provision)
  test -f "$D/primary-ready"; verify_primary
  jq -n --arg label "$LABEL" --arg region "$REGION" --rawfile key "$D/key.pub" '{label:$label,region:$region,type:"g6-nanode-1",image:"linode/alpine3.25",authorized_keys:[($key|rtrimstr("\n"))],tags:["mpn-dns-rc2-test",$label],booted:true}' > "$D/create.json"
  touch "$D/creation-attempted"
  # No automatic retries on POST; cleanup also matches this unique label if response is lost.
  api -X POST --data-binary @"$D/create.json" "$base/linode/instances" > "$D/new.json"
  jq -er '.id | select(.!=115155158)' "$D/new.json" > "$D/secondary-id"
  jq -er '.ipv4[0] | select(.!="139.162.33.181")' "$D/new.json" > "$D/secondary-ip"
  id="$(cat "$D/secondary-id")"; ip="$(cat "$D/secondary-ip")"
  echo "Disposable VPS: $id ($ip)"
  wait_status "$id" running
  # First contact to a unique freshly API-provisioned VM using its own assigned identity.
  for i in $(seq 1 36); do
    if ssh -i "$D/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o ConnectTimeout=5 -o UserKnownHostsFile="$D/known_hosts" "root@$ip" 'grep -q "^ID=alpine$" /etc/os-release && test ! -e /usr/local/bin/mpn' </dev/null; then touch "$D/secondary-ready"; break; fi
    sleep 5
  done
  test -f "$D/secondary-ready"
  ;;
primary-binary)
  test -f "$D/primary-ready"
  primary "umask 077; mkdir -p /root/$LABEL"
  scp "${keyopts[@]}" "$RUNNER_TEMP/rc-package/mpn_linux_amd64" "root@$PRIMARY_IP:/root/$LABEL/mpn"
  sha=$(sha256sum "$RUNNER_TEMP/rc-package/mpn_linux_amd64" | cut -d' ' -f1)
  primary "set -eu; printf '%s  %s\\n' '$sha' /root/$LABEL/mpn | sha256sum -c -; chmod 700 /root/$LABEL/mpn; /root/$LABEL/mpn version; /root/$LABEL/mpn alpine-preview -apply -php 8.4 -engine mariadb; /usr/local/bin/mpn version; rc-service mpn-root status; rc-service mpn-web status; nginx -t"
  ;;
agent)
  test -f "$D/primary-ready"; test -f "$D/secondary-ready"
  ip="$(cat "$D/secondary-ip")"; name="agent-${GITHUB_RUN_ID}.example.test"; mpn="/root/$LABEL/mpn"
  # Do not replace an existing primary service or zone.
  primary 'test ! -e /etc/bind/mpn/current/state.json && ! rc-service mpn-local-dns status >/dev/null 2>&1'
  touch "$D/dns-test-started"
  primary "$mpn localdns enable"
  primary "$mpn localdns agent-enroll $ip $PRIMARY_IP" > "$D/enrollment.json"
  jq -n --arg n "$name" --arg p "$PRIMARY_IP" --arg s "$ip" '{Action:"create",Zone:{Name:$n,NS:("ns."+$n),SecondaryNS:("ns2."+$n),Secondary:$s,Records:[{Name:"ns",Type:"A",Value:$p,TTL:60},{Name:"ns2",Type:"A",Value:$s,TTL:60},{Name:"@",Type:"A",Value:"192.0.2.50",TTL:60}]}}' | primary "$mpn localdns change"
  scp "${keyopts[@]}" "$RUNNER_TEMP/rc-package/mpn-dns-agent_linux_amd64" "root@$ip:/tmp/mpn-dns-agent"
  sha=$(sha256sum "$RUNNER_TEMP/rc-package/mpn-dns-agent_linux_amd64" | cut -d' ' -f1)
  secondary "set -eu; printf '%s  %s\\n' '$sha' /tmp/mpn-dns-agent | sha256sum -c -; install -m 0755 /tmp/mpn-dns-agent /usr/local/bin/mpn-dns-agent; mpn-dns-agent version"
  secondary 'mpn-dns-agent join' < "$D/enrollment.json"
  secondary 'mpn-dns-agent status; test -L /etc/runlevels/default/mpn-dns-agent; test "$(stat -c %a /etc/bind/mpn-dns-agent/named.conf)" = 640; free -m'
  wait_answer() { for i in $(seq 1 90); do if dig @"$ip" "$name" A +short +time=1 +tries=1 | grep -Fxq "$1"; then return 0; fi; sleep 1; done; return 1; }
  wait_answer 192.0.2.50
  dig @"$ip" "$name" A +tcp +short +time=3 +tries=1 | grep -Fx 192.0.2.50
  dig @"$ip" example.org A +recurse +comments +time=3 +tries=1 | grep -F 'status: REFUSED'
  if dig @"$ip" "$name" AXFR +time=3 +tries=1 | grep -Fq 192.0.2.50; then echo 'Unexpected open AXFR'; exit 1; fi
  serial=$(primary "$mpn localdns status $name" | jq -er '.Zones[0].Serial')
  jq -n --arg name "$name" --argjson serial "$serial" '{Action:"add",Zone:{Name:$name},Serial:$serial,Record:{Name:"@",Type:"A",Value:"192.0.2.51",TTL:60}}' | primary "$mpn localdns change"
  wait_answer 192.0.2.51
  primary "$mpn localdns disable"
  secondary 'mpn-dns-agent stop; if mpn-dns-agent status; then exit 1; fi'
  secondary 'mpn-dns-agent join' < "$D/enrollment.json"
  wait_answer 192.0.2.51
  secondary 'mpn-dns-agent stop'
  echo 'PASS: two real Alpine Linode VMs, authenticated catalog and zone sync, TCP/UDP, update, refusal of recursion and AXFR, restart with primary offline.'
  ;;
tls)
  test -f "$D/primary-ready"
  mpn="/root/$LABEL/mpn"; site="rc2lab"
  test "$(dig +short @1.1.1.1 rc2-lab.mpanel.org A)" = "$PRIMARY_IP"
  primary "set -eu; $mpn site list; if $mpn site show -name $site >/dev/null 2>&1; then echo 'Test site already exists, refusing to overwrite'; exit 1; fi; $mpn site add -name $site -user $site -kind static -host rc2-lab.mpanel.org; $mpn site apply -name $site -apply; printf 'rc2-live-fixture\\n' >/home/$site/htdocs/index.html; $mpn site publish -apply; nginx -t"
  curl --noproxy '*' -fsS --retry 5 --retry-delay 2 --max-time 15 http://rc2-lab.mpanel.org/ | grep -Fx 'rc2-live-fixture'
  primary "$mpn site ssl -name $site -staging -apply"
  primary "$mpn site ssl -name $site -apply"
  curl --noproxy '*' -fsS --retry 5 --retry-delay 2 --max-time 15 https://rc2-lab.mpanel.org/ | grep -Fx 'rc2-live-fixture'
  echo 'PASS: live HTTP, Let’s Encrypt staging and trusted production certificate with HTTPS verification.'
  ;;
cleanup)
  rc=0
  if [ -f "$D/primary-ready" ]; then
    # Do not erase website or certificate: user can manually inspect the test site.
    if [ -f "$D/dns-test-started" ]; then primary "if rc-service mpn-local-dns status >/dev/null 2>&1; then /root/$LABEL/mpn localdns disable; fi" || rc=1; fi
    primary "set -eu; sed -i '/ $LABEL\$/d' /root/.ssh/authorized_keys; rm -rf /root/$LABEL; passwd -l root >/dev/null 2>&1 || true" || rc=1
  elif [ -f "$D/reboot-requested" ]; then
    verify_primary && { state=$(instance "$PRIMARY_ID" | jq -r .status); if [ "$state" = offline ]; then api -X POST --data '{}' "$base/linode/instances/$PRIMARY_ID/boot" >/dev/null || rc=1; fi; } || rc=1
    echo 'WARNING: existing primary SSH enrollment did not finish; review root password and key state via Lish.'
  fi
  if [ -f "$D/profile-key-added" ]; then
    api "$base/profile" > "$D/current-profile" && jq --rawfile key "$D/key.pub" '{authorized_keys:((.authorized_keys // []) | map(select(. != ($key|rtrimstr("\n")))))}' "$D/current-profile" > "$D/profile-cleanup" && api -X PUT --data-binary @"$D/profile-cleanup" "$base/profile" >/dev/null || rc=1
  fi
  if [ -f "$D/creation-attempted" ]; then
    # Filter by unique label AND tag, and explicitly refuse the original VPS.
    filter=$(jq -nc --arg label "$LABEL" '{label:$label}')
    if api -H "X-Filter: $filter" "$base/linode/instances" > "$D/matching"; then
      for id in $(jq -r --arg l "$LABEL" '.data[] | select(.id!=115155158 and .label==$l and (.tags|index($l)!=null)) | .id' "$D/matching"); do
        if instance "$id" | jq -e --arg l "$LABEL" '.id!=115155158 and .label==$l and (.tags|index($l)!=null)' >/dev/null; then
          if api -X DELETE "$base/linode/instances/$id" >/dev/null; then
            code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 15 -H "Authorization: Bearer $LINODE_TOKEN" "$base/linode/instances/$id")
            if [ "$code" = 404 ]; then echo "Deleted disposable VPS $id; API now returns 404."; else echo "Deletion verification HTTP $code for $id"; rc=1; fi
          else rc=1; fi
        else rc=1; fi
      done
    else rc=1; fi
  fi
  rm -f "$D/lab-recovery" "$D/lab-recovery.pub" "$D/key" "$D/key.pub" "$D/enrollment.json" "$D/root-pass" "$D/root-reset" "$D/profile" "$D/current-profile" "$D/profile-update" "$D/profile-cleanup"
  exit "$rc"
  ;;
*) exit 2;;
esac
