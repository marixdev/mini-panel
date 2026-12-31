#!/usr/bin/env bash
set -euo pipefail
umask 077
D="$RUNNER_TEMP/agent-live"; mkdir -p "$D"
LABEL="mpn-agent-live-$GITHUB_RUN_ID-$GITHUB_RUN_ATTEMPT"
base=https://api.linode.com/v4
api() { curl -fsS --connect-timeout 10 --max-time 45 -H "Authorization: Bearer ${LINODE_TOKEN:?}" -H 'Content-Type: application/json' "$@"; }
sshopt=(-i "$D/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=8 -o UserKnownHostsFile="$D/known_hosts")
remote() { ssh "${sshopt[@]}" "root@$(cat "$D/ip")" "$@"; }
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
provision)
  jq -n --arg l "$LABEL" --rawfile k "$D/key.pub" '{label:$l,region:"ap-south",type:"g6-nanode-1",image:"linode/alpine3.25",authorized_keys:[($k|rtrimstr("\n"))],tags:["mpn-agent-live-test",$l],booted:true}' > "$D/create.json"
  touch "$D/creation-attempted"
  api -X POST --data-binary @"$D/create.json" "$base/linode/instances" > "$D/new.json"
  jq -er '.id | select(. != 115155158)' "$D/new.json" > "$D/id"
  jq -er '.ipv4[0] | select(. != "139.162.33.181")' "$D/new.json" > "$D/ip"
  id=$(cat "$D/id"); ip=$(cat "$D/ip")
  echo "New disposable agent VPS: $id $ip"
  for i in $(seq 1 36); do
    [ "$(api "$base/linode/instances/$id" | jq -r .status)" = running ] && break
    sleep 5
  done
  for i in $(seq 1 18); do
    if ssh -i "$D/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o ConnectTimeout=5 -o UserKnownHostsFile="$D/known_hosts" "root@$ip" 'grep -q "^ID=alpine$" /etc/os-release && test ! -e /usr/local/bin/mpn' </dev/null; then touch "$D/ready"; break; fi
    sleep 5
  done
  test -f "$D/ready"
  echo "Fresh disposable Alpine SSH verified."
  ;;
agent)
  test -f "$D/ready"
  ip=$(cat "$D/ip")
  primary=10.202.0.1; secondary=10.202.0.2
  # Runner cannot accept inbound traffic directly. A temporary private tunnel
  # makes a real remote primary / secondary pair; public DNS remains direct.
  wg genkey > "$D/wg.key"; wg pubkey < "$D/wg.key" > "$D/wg.pub"
  remote 'apk add --no-cache wireguard-tools iproute2; umask 077; wg genkey > /root/mpn-test-wg.key; wg pubkey < /root/mpn-test-wg.key' > "$D/wg-remote-output"
  tail -n 1 "$D/wg-remote-output" > "$D/wg-remote.pub"
  grep -Eq '^[A-Za-z0-9+/]{43}=$' "$D/wg-remote.pub"
  remote "set -eu; ip link add wgmpn type wireguard; ip address add $secondary/30 dev wgmpn; wg set wgmpn listen-port 51820 private-key /root/mpn-test-wg.key peer $(cat "$D/wg.pub") allowed-ips $primary/32; ip link set wgmpn up"
  sudo ip link add wgmpn type wireguard
  sudo ip address add "$primary/30" dev wgmpn
  sudo wg set wgmpn private-key "$D/wg.key" peer "$(cat "$D/wg-remote.pub")" allowed-ips "$secondary/32" endpoint "$ip:51820" persistent-keepalive 5
  sudo ip link set wgmpn up
  for i in $(seq 1 15); do if ping -c 1 -W 2 "$secondary" >/dev/null; then break; fi; sleep 2; done
  ping -c 1 -W 3 "$secondary" >/dev/null
  echo "Private lab link established between actual runner and Linode VPS."
  docker run -d --init --name mpn-primary-live --network host --memory=512m --memory-swap=512m -v "$RUNNER_TEMP/rc-package:/opt/test:ro" alpine:3.25 sleep 10000 >/dev/null
  docker exec -i mpn-primary-live sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc jq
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
install -m 0755 /opt/test/mpn_linux_amd64 /usr/local/bin/mpn
mpn localdns enable
ALPINE
  p() { docker exec -i mpn-primary-live mpn localdns "$@"; }
  zone="agent-$GITHUB_RUN_ID.example.test"
  p agent-enroll "$secondary" "$primary" > "$D/enroll.json"
  jq -n --arg n "$zone" --arg p "$primary" --arg s "$secondary" '{Action:"create",Zone:{Name:$n,NS:("ns."+$n),SecondaryNS:("ns2."+$n),Secondary:$s,Records:[{Name:"ns",Type:"A",Value:$p,TTL:60},{Name:"ns2",Type:"A",Value:$s,TTL:60},{Name:"@",Type:"A",Value:"192.0.2.50",TTL:60}]}}' | p change
  scp "${sshopt[@]}" "$RUNNER_TEMP/rc-package/mpn-dns-agent_linux_amd64" "root@$ip:/tmp/mpn-dns-agent"
  sha=$(sha256sum "$RUNNER_TEMP/rc-package/mpn-dns-agent_linux_amd64" | cut -d' ' -f1)
  remote "set -eu; printf '%s  %s\\n' '$sha' /tmp/mpn-dns-agent | sha256sum -c -; install -m 0755 /tmp/mpn-dns-agent /usr/local/bin/mpn-dns-agent; mpn-dns-agent version"
  remote 'mpn-dns-agent join' < "$D/enroll.json"
  remote 'mpn-dns-agent status; test -L /etc/runlevels/default/mpn-dns-agent; test "$(stat -c %a /etc/bind/mpn-dns-agent/named.conf)" = 640; free -m'
  wait_answer() { for i in $(seq 1 90); do if dig @"$ip" "$zone" A +short +time=1 +tries=1 | grep -Fxq "$1"; then return 0; fi; sleep 1; done; return 1; }
  wait_answer 192.0.2.50
  dig @"$ip" "$zone" A +tcp +short +time=3 +tries=1 | grep -Fx 192.0.2.50
  dig @"$ip" example.org A +recurse +comments +time=3 +tries=1 | grep -F 'status: REFUSED'
  if dig @"$ip" "$zone" AXFR +time=3 +tries=1 | grep -Fq 192.0.2.50; then echo 'Unexpected public zone transfer'; exit 1; fi
  serial=$(p status "$zone" | jq -er '.Zones[0].Serial')
  jq -n --arg name "$zone" --argjson serial "$serial" '{Action:"add",Zone:{Name:$name},Serial:$serial,Record:{Name:"@",Type:"A",Value:"192.0.2.51",TTL:60}}' | p change
  wait_answer 192.0.2.51
  p disable
  remote 'mpn-dns-agent stop; if mpn-dns-agent status; then exit 1; fi'
  remote 'mpn-dns-agent join' < "$D/enroll.json"
  wait_answer 192.0.2.51
  remote 'mpn-dns-agent stop'
  echo 'PASS: real Alpine Linode secondary, remote CI Alpine primary via private test transport; public UDP/TCP 53, authenticated catalog, change, no recursion or open AXFR, restart while primary offline.'
  ;;
cleanup)
  rc=0
  docker rm -f mpn-primary-live >/dev/null 2>&1 || true
  sudo ip link del wgmpn >/dev/null 2>&1 || true
  if [ -f "$D/creation-attempted" ]; then
    filter=$(jq -nc --arg label "$LABEL" '{label:$label}')
    if api -H "X-Filter: $filter" "$base/linode/instances" > "$D/matching"; then
      for id in $(jq -r --arg l "$LABEL" '.data[]|select(.id!=115155158 and .label==$l and (.tags|index($l)!=null))|.id' "$D/matching"); do
        if api "$base/linode/instances/$id" | jq -e --arg l "$LABEL" '.id!=115155158 and .label==$l and (.tags|index($l)!=null)' >/dev/null; then
          if api -X DELETE "$base/linode/instances/$id" >/dev/null; then
            code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 15 -H "Authorization: Bearer $LINODE_TOKEN" "$base/linode/instances/$id")
            if [ "$code" = 404 ]; then echo "Deleted disposable agent VPS $id (confirmed HTTP 404)."; else echo "Deletion verification HTTP $code"; rc=1; fi
          else rc=1; fi
        else rc=1; fi
      done
    else rc=1; fi
  fi
  rm -f "$D/key" "$D/key.pub" "$D/enroll.json" "$D/wg.key"
  exit "$rc"
  ;;
*) exit 2;;
esac
