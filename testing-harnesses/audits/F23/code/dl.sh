#!/usr/bin/env bash
# dl.sh: dependency lane. A history family whose current version is delta-coded
# against its archived version (zeros3 optimize), moved cold and offloaded, then
# read cold through zeros3 serve under r80 so every base window and delta frame is
# a remote dependency. Measures requests, dependency rounds per read and bytes.
# Variants: ZBIN (default incumbent). Receipts: $W/dl/*.
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
ZBIN=${ZBIN:-/home/user/bin/zeros3}; W=${W:-/home/user/f23w/d1}; SETS=${SETS:-/home/user/f23w/sets}
BPORT=19500 PPORT=19501 CPORT=19502 LPORT=19503
source "$HERE/f23lib.sh"
O=$W/dl; mkdir -p "$O"
if [ ! -d "$W/store.offloaded" ]; then
  stray_guard || exit 1
  rm -rf "$W/store" "$W/backend"; mkdir -p "$W/store"; start_backend; start_proxy; setnet unshaped 0 0 0
  python3 -I - "$SETS" "$O" <<'PY'
import json, sys
sets, o = sys.argv[1], sys.argv[2]
keys = {'bin/link', 'src/cmd-compile-internal-ssa.tar'}
v1 = [l for l in open(sets + '/dev/manifest.jsonl') if json.loads(l)['key'] in keys]
v2 = [l for l in open(sets + '/dev2/delta.jsonl') if json.loads(l)['key'] in keys]
open(o + '/v1.jsonl', 'w').writelines(v1); open(o + '/v2.jsonl', 'w').writelines(v2)
PY
  start_local
  lg mkbucket -manifest "$O/v2.jsonl" -bucket b >/dev/null
  lg put -manifest "$O/v1.jsonl" -bucket b -lane dl-v1 -out "$O/put-v1.jsonl"
  lg put -manifest "$O/v2.jsonl" -bucket b -lane dl-v2 -out "$O/put-v2.jsonl"
  stopp local
  for k in bin/link src/cmd-compile-internal-ssa.tar; do "$ZBIN" versions -store "$W/store" -bucket b -key "$k" -json; done >"$O/versions.json" 2>&1
  t0=$(date +%s.%N)
  "$ZBIN" authority optimize -store "$W/store" -bucket b -executables -apply >"$O/optimize.out" 2>"$O/optimize.err"
  echo "{\"rc\": $?, \"wall_s\": $(echo "$(date +%s.%N) - $t0" | bc)}" >"$O/optimize.time"
  "$ZBIN" authority optimize -store "$W/store" -bucket b -executables >"$O/optimize-after.out" 2>&1
  for sc in current history; do "$ZBIN" tier policy set -store "$W/store" -scope $sc -bucket b -tier cold -json >/dev/null 2>>"$O/policy.err"; done
  "$ZBIN" tier rebalance -store "$W/store" -apply -offload=false -json >"$O/rebalance.json"
  "$ZBIN" remote init -store "$W/store" -endpoint "http://127.0.0.1:$PPORT" -bucket f23remote -prefix f23 -region $REG >/dev/null
  "$ZBIN" remote offload -store "$W/store" -apply -json -bundle-below 1048576 >"$O/offload.json"
  "$ZBIN" remote manage -store "$W/store" -init -apply >/dev/null
  "$ZBIN" remote manage -store "$W/store" -release-hold -confirm-no-unmanaged-copies -apply >/dev/null
  "$ZBIN" remote status -store "$W/store" -json >"$O/remote-status.json"
  stopp proxy; stopp backend
  cp -a "$W/store" "$W/store.offloaded"; cp -a "$W/backend" "$W/backend.offloaded"
fi
fresh() { stopp local; stopp proxy; stopp backend; rm -rf "$W/store" "$W/backend"; cp -a "$W/store.offloaded" "$W/store"; cp -a "$W/backend.offloaded" "$W/backend"; start_backend; start_proxy; }
V=${V:-INC}
for probe in whole sparse clustered; do
  tag="dl-$V-$probe"; fresh; start_local; setnet "$tag" 80 100 100 0
  case $probe in
    whole) lg read -manifest "$O/v2.jsonl" -bucket b -lane $tag -mode whole -conc 1 -gap 400ms -out "$O/$tag.ops.jsonl" >"$O/$tag.check" ;;
    sparse) lg read -manifest "$O/v2.jsonl" -bucket b -lane $tag -mode sparse -len 4096 -count 30 -conc 1 -gap 400ms -seed 7 -out "$O/$tag.ops.jsonl" >"$O/$tag.check" ;;
    clustered) lg read -manifest "$O/v2.jsonl" -bucket b -lane $tag -mode clustered -len 4096 -count 12 -conc 1 -gap 400ms -seed 7 -out "$O/$tag.ops.jsonl" >"$O/$tag.check" ;;
  esac
  echo "read_rc=$?" >>"$O/$tag.check"; setnet idle 0 0 0; grep VmHWM /proc/$(cat $W/local.pid)/status >>"$O/$tag.check"; stopp local; sleep 1.2
  python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$tag" >"$O/$tag.trace"
  python3 -I "$HERE/rounds.py" "$W/proxy.jsonl" "$tag" >"$O/$tag.rounds"
  python3 -I "$HERE/lgsum.py" "$O/$tag.ops.jsonl" >"$O/$tag.sum"; gzip -f "$O/$tag.ops.jsonl"
  echo "$tag $(tr '\n' ' ' <"$O/$tag.check" | cut -c1-120) $(tail -1 "$O/$tag.rounds")"
done
stop_all
