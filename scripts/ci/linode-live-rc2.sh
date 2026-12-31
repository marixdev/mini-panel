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
  instance "$PRIMARY_ID" | jq -er .label > "$D/primary-label"
  api "$base/profile" > "$D/profile"
  jq -e '.lish_auth_method=="keys_only" or .lish_auth_method=="password_keys"' "$D/profile" >/dev/null || { echo 'Lish is disabled. No reboot performed.'; exit 1; }
  jq -er .username "$D/profile" > "$D/lish-user"
  ssh-keyscan -t ed25519 -T 10 "$GATE" 2>/dev/null > "$D/lish-hosts"
  test "$(ssh-keygen -lf "$D/lish-hosts" | awk '{print $2}' | sort -u)" = "$GATE_FP"
  jq --rawfile key "$D/key.pub" '{authorized_keys:((.authorized_keys // []) + [($key | rtrimstr("\n"))] | unique)}' "$D/profile" > "$D/profile-update"
  # Append only this runner's key; the cleanup step removes only this key.
  touch "$D/profile-key-added"
  api -X PUT --data-binary @"$D/profile-update" "$base/profile" >/dev/null
  # Official alternate Lish SSH ports. Pin the provider's published ED25519 fingerprint on every port.
  export D GATE LISH_USER="$(cat "$D/lish-user")" LISH_LABEL="$(cat "$D/primary-label")"
  # Pin the existing public SSH key before any reset. No password is sent before that key is verified again.
  ssh-keyscan -t ed25519 -T 10 "$PRIMARY_IP" 2>/dev/null > "$D/direct-hosts" || true
  if [ -s "$D/direct-hosts" ]; then echo "Existing VPS public SSH host key captured before reboot."; fi
  for port in 443 2200 22; do
    if ! ssh-keyscan -p "$port" -t ed25519 -T 8 "$GATE" 2>/dev/null > "$D/lish-port-hosts"; then echo "Lish TCP $port: no SSH host key"; continue; fi
    if [ "$(ssh-keygen -lf "$D/lish-port-hosts" | awk '{print $2}' | sort -u)" != "$GATE_FP" ]; then echo "Lish TCP $port: host key not the published fingerprint"; continue; fi
    cp "$D/lish-port-hosts" "$D/lish-hosts"
    export LISH_PORT="$port"
    if expect <<'PROBE'
set timeout 28
log_user 0
set d $env(D)
spawn ssh -v -tt -p $env(LISH_PORT) -i "$d/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o UserKnownHostsFile=$d/lish-hosts -o ConnectTimeout=10 "$env(LISH_USER)@$env(GATE)" $env(LISH_LABEL)
expect {
 -re {Connection established} { puts "Lish $env(LISH_PORT): TCP connected"; exp_continue -continue_timer }
 -re {Offering public key} { puts "Lish $env(LISH_PORT): public key offered"; exp_continue -continue_timer }
 -re {Server accepts key} { puts "Lish $env(LISH_PORT): server accepted public key"; exp_continue -continue_timer }
 -re {Authenticated to} { puts "Lish $env(LISH_PORT): authenticated"; set f [open "$d/gateway-authenticated" w]; puts $f $env(LISH_PORT); close $f; send -- "\r"; exp_continue -continue_timer }
 -re {Sending command:} { send -- "\r"; exp_continue -continue_timer }
 -re {(?i)login:} { puts "Serial login prompt verified."; set f [open "$d/lish-verified" w]; close $f }
 -re {(?i)permission denied} { puts stderr "Lish SSH authentication rejected"; exit 1 }
 timeout { puts stderr "Lish serial prompt did not appear"; exit 1 }
 eof { puts stderr "Lish closed the connection"; exit 1 }
}
close
wait
PROBE
    then printf '%s' "$port" > "$D/lish-port"; break; fi
    if [ -s "$D/gateway-authenticated" ] && [ -s "$D/direct-hosts" ]; then printf '%s' "$port" > "$D/lish-port"; break; fi
  done
  if [ ! -f "$D/lish-verified" ]; then
    test -s "$D/gateway-authenticated" && test -s "$D/direct-hosts" || { echo "Neither serial login nor pinned direct SSH available. No reboot performed."; exit 1; }
    echo "Verified Linode Lish gateway credentials and pinned pre-reboot public SSH key; proceeding with authorized test-host reset."
  else echo "Verified official Lish gateway and target serial access."; fi
  ROOT_PASS="Aa1!$(openssl rand -hex 24)"
  echo "::add-mask::$ROOT_PASS"
  printf '%s' "$ROOT_PASS" > "$D/root-pass"
  touch "$D/reboot-requested"
  api -X POST --data '{}' "$base/linode/instances/$PRIMARY_ID/shutdown" >/dev/null
  wait_status "$PRIMARY_ID" offline
  jq -n --rawfile p "$D/root-pass" '{root_pass:$p}' > "$D/root-reset"
  api -X POST --data-binary @"$D/root-reset" "$base/linode/instances/$PRIMARY_ID/password" >/dev/null
  touch "$D/password-reset"
  rm -f "$D/root-reset"
  api -X POST --data '{}' "$base/linode/instances/$PRIMARY_ID/boot" >/dev/null
  wait_status "$PRIMARY_ID" running
  # Use a pinned direct SSH host key if password login is enabled by the image.
  if [ -s "$D/direct-hosts" ]; then
    cat "$D/direct-hosts" >> "$D/known_hosts"
    export SSHPASS="$ROOT_PASS"
    pub=$(cat "$D/key.pub")
    for i in $(seq 1 8); do
      if sshpass -e ssh -o StrictHostKeyChecking=yes -o UserKnownHostsFile="$D/known_hosts" -o NumberOfPasswordPrompts=1 -o PubkeyAuthentication=no -o PreferredAuthentications=password -o ConnectTimeout=8 "root@$PRIMARY_IP" "test \"\$(cat /etc/mpn-alpine-preview)\" = installed && mkdir -p /root/.ssh && chmod 700 /root/.ssh && printf '%s\\n' '$pub' >> /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys" </dev/null; then
        if primary 'test "$(cat /etc/mpn-alpine-preview)" = installed' </dev/null; then touch "$D/primary-ready"; break; fi
      fi
      sleep 5
    done
    unset SSHPASS
  fi
  if [ ! -f "$D/primary-ready" ]; then
  # Authenticate to the serial console through the verified provider gateway;
  # never send the password to an unverified public SSH host.
  export ROOT_PASS D GATE LISH_PORT="$(cat "$D/lish-port")"
  export LISH_USER="$(cat "$D/lish-user")" LISH_LABEL="$(cat "$D/primary-label")"
  expect <<'EXPECT'
set timeout 120
log_user 0
set d $env(D)
set kf [open "$d/key.pub" r]; set pub [string trim [read $kf]]; close $kf
spawn ssh -v -tt -p $env(LISH_PORT) -i "$d/key" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o UserKnownHostsFile=$d/lish-hosts -o ConnectTimeout=10 "$env(LISH_USER)@$env(GATE)" $env(LISH_LABEL)
# Wait for serial getty. A newline is enough to refresh the prompt.
send -- "\r"
expect {
  -re {Sending command:} { send -- "\r"; exp_continue -continue_timer }
  -re {(?i)login:} { send -- "root\r" }
  timeout { puts stderr "No serial login prompt"; exit 1 }
  eof { puts stderr "Serial session closed"; exit 1 }
}
expect {
  -re {(?i)password:[[:space:]]*$} { send -- "$env(ROOT_PASS)\r" }
  timeout { puts stderr "No password prompt"; exit 1 }
  eof { exit 1 }
}
expect {
  -re {(?i)login incorrect} { puts stderr "Serial root login rejected"; exit 1 }
  -re {#[[:space:]]*$} {}
  timeout { puts stderr "No root shell prompt"; exit 1 }
  eof { exit 1 }
}
set cmd "test \[ \"\$(id -u)\" = 0 \] && test \"\$(cat /etc/mpn-alpine-preview)\" = installed && mkdir -p /root/.ssh && chmod 700 /root/.ssh && printf '%s\\n' '$pub' >> /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys && printf '\\nMPN_KEY_BEGIN\\n' && cat /etc/ssh/ssh_host_ed25519_key.pub && printf 'MPN_KEY_END\\n'"
send -- "$cmd\r"
expect {
  -re {MPN_KEY_BEGIN\r?\n(ssh-ed25519 [A-Za-z0-9+/=]+)[^\r\n]*\r?\nMPN_KEY_END} { set out [open "$d/primary-host-key" w]; puts $out $expect_out(1,string); close $out }
  timeout { puts stderr "Could not enroll key from trusted serial console"; exit 1 }
  eof { exit 1 }
}
send -- "exit\r"
close
wait
EXPECT
  printf '%s %s\n' "$PRIMARY_IP" "$(cat "$D/primary-host-key")" >> "$D/known_hosts"
  for i in $(seq 1 24); do
    if primary 'test "$(cat /etc/mpn-alpine-preview)" = installed && grep -q "^ID=alpine$" /etc/os-release' </dev/null; then touch "$D/primary-ready"; break; fi
    sleep 5
  done
  fi
  test -f "$D/primary-ready"
  # Lock the temporary root password as soon as verified key access works.
  primary 'passwd -l root >/dev/null; rc-service mpn-web status; rc-service mpn-root status; nginx -t'
  rm -f "$D/root-pass"
  echo 'Existing lab accessible via verified ephemeral SSH key; root password locked.'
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
  primary "set -eu; printf '%s  %s\\n' '$sha' /root/$LABEL/mpn | sha256sum -c -; chmod 700 /root/$LABEL/mpn; /root/$LABEL/mpn version"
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
  rm -f "$D/key" "$D/key.pub" "$D/enrollment.json" "$D/root-pass" "$D/root-reset" "$D/profile" "$D/current-profile" "$D/profile-update" "$D/profile-cleanup"
  exit "$rc"
  ;;
*) exit 2;;
esac
