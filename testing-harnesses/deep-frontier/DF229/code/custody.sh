#!/bin/bash
# DF229: the lab's pool, then every member runs `tree retain -keep 1` on the pooled tree; status says what is left. usage: custody.sh WORK BIN
set -uo pipefail
W=$1 BIN=$2
IP=$(hostname -I | awk '{print $1}')
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy NO_PROXY no_proxy
cd "$W"; T=$(cat tree); rm -rf src a b c pids; cp -a srcbase src
for x in "src 9100" "a 9101" "b 9102" "c 9103"; do set -- $x; "$BIN" serve -store $1 -addr $IP:$2 >$1.log 2>&1 & echo $! >> pids; done
sleep 1.5
P="$BIN pool"; A="-at http://$IP:9101"
$P create $A -name lab -copies 2 -allow-shared-device a=http://$IP:9101 b=http://$IP:9102 c=http://$IP:9103 >/dev/null
for g in 2 3 4; do $P put $A -from http://$IP:9100 tree:$T@$g >/dev/null; done
for p in 9100 9101 9102 9103; do echo "retain at $p: $("$BIN" tree retain -endpoint http://$IP:$p -keep 1 $T 2>&1 | tr -d '\n')"; done
$P status $A 2>&1 | python3 -c 'import json,sys; s=json.JSONDecoder().raw_decode(sys.stdin.read())[0]; print("whole", s["whole"], "of", s["roots"], "short", [x["root"] for x in s.get("short") or []])' || true
kill $(cat pids); sleep 0.5; rm -f pids
