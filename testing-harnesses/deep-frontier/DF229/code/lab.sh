#!/bin/bash
# DF229 lab: four served stores on one host, a pool of three members with two copies, and a client behind a link of MBIT
# (code/linkproxy.go). Arms: pin (DF227 engine, copies through the client), via (this engine, -via-client), direct (this engine).
# usage: lab.sh WORK PIN_BIN NEW_BIN MBIT ROUNDS   (prints one JSON line per run)
set -euo pipefail
W=$1 PIN=$2 NEW=$3 MBIT=$4 ROUNDS=$5
IP=$(hostname -I | awk '{print $1}')
G=$(go env GOROOT)
export -n HTTPS_PROXY https_proxy HTTP_PROXY http_proxy || true
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy NO_PROXY no_proxy
mkdir -p "$W"
proxy() { "$W/linkproxy" 127.0.0.1:9190 127.0.0.1:9191 "$MBIT" & echo $! > "$W/proxy.pid"; sleep 0.3; }
serve() { # BIN DIR PORT
  "$1" serve -store "$2" -addr "$IP:$3" >"$2.log" 2>&1 & echo $! >> "$W/pids"; 
  for _ in $(seq 100); do curl -s -o /dev/null "http://$IP:$3/" && return; sleep 0.1; done; echo "no server on $3" >&2; exit 1; }
stopall() { [ -f "$W/pids" ] && kill $(cat "$W/pids") 2>/dev/null; sleep 0.5; rm -f "$W/pids"; }
cpu() { local t=0; for p in $(cat "$W/pids"); do read -r -a f < /proc/$p/stat; t=$((t + f[13] + f[14])); done; echo $t; }
# data: three generations of real files
if [ ! -d "$W/d3" ]; then
  cp -a "$G/src" "$W/d1"; cp -a "$W/d1" "$W/d2"; cp -a "$G/test" "$W/d2/test"
  cp -a "$W/d2" "$W/d3"; rm -rf "$W/d3/cmd/vendor" "$W/d3/net/http"; cp -a "$G/misc" "$W/d3/misc"
fi
if [ ! -d "$W/srcbase" ]; then
  serve "$PIN" "$W/srcbase" 9100
  E="http://$IP:9100"
  T=$("$PIN" tree create -endpoint "$E" | python3 -c 'import json,sys; print(json.load(sys.stdin)["tree"])')
  for d in d1 d2 d3; do "$PIN" tree sync -endpoint "$E" "$W/$d" "$T" >/dev/null; done
  echo "$T" > "$W/tree"; stopall
fi
T=$(cat "$W/tree")
cd "$W"
for round in $(seq "$ROUNDS"); do
  for arm in $( [ $((round % 2)) = 1 ] && echo pin via direct || echo direct via pin ); do
    BIN=$NEW; FLAG=""; [ "$arm" = pin ] && BIN=$PIN; [ "$arm" = via ] && FLAG=-via-client
    rm -rf src a b c; cp -a srcbase src
    serve "$BIN" src 9100; serve "$BIN" a 9101; serve "$BIN" b 9102; serve "$BIN" c 9103
    proxy
    C="env HTTP_PROXY=http://127.0.0.1:9190 $BIN pool"
    $C create -at "http://$IP:9101" -name lab -copies 2 -allow-shared-device a=http://$IP:9101 b=http://$IP:9102 c=http://$IP:9103 >/dev/null
    curl -s 127.0.0.1:9191/reset >/dev/null; c0=$(cpu); t0=$(date +%s.%N)
    gens=""
    for g in 2 3 4; do
      s=$(date +%s.%N); $C put $FLAG -at "http://$IP:9101" -from "http://$IP:9100" "tree:$T@$g" > put$g.json; e=$(date +%s.%N)
      gens="$gens $(python3 -c "print(round($e-$s,2))")"
    done
    t1=$(date +%s.%N); c1=$(cpu); read -r up down reqs < <(curl -s 127.0.0.1:9191/count)
    el=""; if [ "$arm" != pin ]; then s=$(date +%s.%N); $C eligible -at "http://$IP:9101" -allow-shared-device "tree:$T@4" > elig.json || true; e=$(date +%s.%N); el=$(python3 -c "print(round($e-$s,2))"); fi
    $C status -deep -at "http://$IP:9101" > status.json || echo '{"whole":-1}' > status.json
    sent=$(python3 -c "import json; print(sum(m['bytes_sent'] for g in (2,3,4) for p in json.load(open(f'put{g}.json')) for m in p.get('moved') or []))")
    whole=$(python3 -c "import json; print(json.load(open('status.json'))['whole'])")
    elig=$( [ -f elig.json ] && [ "$arm" != pin ] && python3 -c "import json; print(json.load(open('elig.json'))[0]['eligible'])" || echo null)
    echo "{\"mbit\": $MBIT, \"round\": $round, \"arm\": \"$arm\", \"wall_s\": $(python3 -c "print(round($t1-$t0,2))"), \"puts_s\": \"$gens\", \"eligible_s\": \"$el\", \"eligible\": \"$elig\", \"client_up\": $up, \"client_down\": $down, \"client_requests\": $reqs, \"sent_bytes\": $sent, \"server_cpu_s\": $(python3 -c "print(($c1-$c0)/100)"), \"whole\": $whole}"
    kill $(cat proxy.pid); stopall; rm -f elig.json
  done
done
