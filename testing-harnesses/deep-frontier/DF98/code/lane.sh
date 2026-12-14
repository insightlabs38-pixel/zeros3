#!/usr/bin/env bash
# lane.sh TAG BIN LANE RTT_MS DOWN_MBIT [extra]: one DF98 lane (DF80 lane.sh, unchanged lanes plus DF98 ones) on the snapshot
# pair in $W (built by DF55's setup_store.sh), through DF55's netproxy shaper
# and loadgen (real signed requests, loopback, scratch credentials). Prints
# one JSON line: process receipt (wall/CPU/RSS), proxy trace (GETs, bytes,
# in-flight, busy time) and, for foreground lanes, loadgen latency summary.
set -u
L=/home/user/zeros3/testing-harnesses/deep-frontier/DF55/code/lanes
HERE=$(cd "$(dirname "$0")" && pwd)
TAG=$1 Z=$2 LANE=$3 RTT=$4 DN=$5; shift 5
ZBIN=$Z; source "$L/f23lib.sh"
SET=${SET:?set dir}; O=$W/df98; mkdir -p $O
fresh() { stopp local; stopp backend; rm -rf "$W/store" "$W/backend"; cp -a "$W/store.${SNAP:-offloaded}" "$W/store"; cp -a "$W/backend.${SNAP:-offloaded}" "$W/backend"; start_backend; }
net() { setnet "$1" $RTT $DN $DN 0; }
idle() { setnet idle 0 0 0; }
meas() { python3 -I "$L/meas.py" "$O/$TAG.meas" -- "$@" 2>"$O/$TAG.err"; }
fg() { ZBIN=$Z start_local; net "$TAG"; lg read -manifest $SET/manifest.jsonl -bucket b -lane $TAG "$@" -out $O/$TAG.ops.jsonl >"$O/$TAG.lg" 2>&1; echo "rc=$?" >>"$O/$TAG.lg"; idle
  grep VmHWM /proc/$(cat $W/local.pid)/status | awk '{print "hwm_kb="$2}' >>"$O/$TAG.lg"; stopp local; }
case $LANE in
  recall) fresh; net $TAG; meas $Z remote recall -store $W/store -apply -json ;;
  verifydeep) fresh; net $TAG; meas $Z verify -store $W/store -deep -json ;;
  tiermove) fresh; net $TAG; meas $Z tier move -store $W/store -from cold -to warm -all -apply -json ;;
  scrub) fresh; net $TAG; meas $Z scrub -store $W/store ;;
  whole) fresh; fg -mode whole -conc ${CONC:-1} ;;
  sparse) fresh; fg -mode sparse -len ${LEN:-4096} -count ${COUNT:-200} -conc ${CONC:-1} -seed 31 ;;
  clustered) fresh; fg -mode clustered -len ${LEN:-4096} -count ${COUNT:-200} -conc ${CONC:-1} -seed 31 ;;
  range) fresh; fg -mode range -len ${LEN:-1048576} -count ${COUNT:-60} -conc ${CONC:-1} -seed 31 ;;
  disjoint) fresh; ZBIN=$Z start_local; net "$TAG"; head -5 $SET/manifest.jsonl >$O/bg.jsonl; tail -5 $SET/manifest.jsonl >$O/fg.jsonl
    lg read -manifest $O/bg.jsonl -bucket b -lane $TAG -mode whole -count 400 -conc ${BG:-2} -dur ${DUR:-14s} -seed 7 -out $O/$TAG.bg.jsonl >/dev/null 2>&1 & bgp=$!
    sleep 1; lg read -manifest $O/fg.jsonl -bucket b -lane $TAG -mode sparse -len 4096 -count ${COUNT:-100} -conc 1 -gap ${GAP:-50ms} -seed 31 -out $O/$TAG.ops.jsonl >"$O/$TAG.lg" 2>&1; echo "rc=$?" >>"$O/$TAG.lg"; wait $bgp; idle
    grep VmHWM /proc/$(cat $W/local.pid)/status | awk '{print "hwm_kb="$2}' >>"$O/$TAG.lg"; stopp local ;;
  restart) fresh; rm -rf $W/store/remote-cache; ZBIN=$Z start_local; net "$TAG-cold"; t0=$(date +%s%N)
    lg read -manifest $SET/manifest.jsonl -bucket b -lane $TAG-cold -mode whole -conc ${CONC:-2} -out $O/$TAG.cold.jsonl >/dev/null 2>&1; t1=$(date +%s%N); idle
    pid=$(cat $W/local.pid); awk '/write_bytes|^wchar|syscw/{print "cold_"$1"="$2}' /proc/$pid/io | tr -d ':' >"$O/$TAG.lg"; grep VmHWM /proc/$pid/status | awk '{print "hwm_kb="$2}' >>"$O/$TAG.lg"
    awk -v d=$(( (t1-t0)/1000000 )) 'BEGIN{print "cold_ms="d}' >>"$O/$TAG.lg"; stopp local
    echo "cache_alloc=$(du -sB1 $W/store/remote-cache | cut -f1)" >>"$O/$TAG.lg"; echo "cache_apparent=$(du -sb --apparent-size $W/store/remote-cache | cut -f1)" >>"$O/$TAG.lg"
    echo "cache_files=$(ls $W/store/remote-cache | wc -l)" >>"$O/$TAG.lg"
    ZBIN=$Z start_local; net "$TAG"; t0=$(date +%s%N); lg read -manifest $SET/manifest.jsonl -bucket b -lane $TAG -mode whole -conc ${CONC:-2} -out $O/$TAG.ops.jsonl >/dev/null 2>&1; t1=$(date +%s%N); idle
    echo "warm_ms=$(( (t1-t0)/1000000 ))" >>"$O/$TAG.lg"; stopp local ;;
  mixed) fresh; fg -mode sparse -len ${LEN:-4096} -count ${COUNT:-100} -conc 1 -gap ${GAP:-50ms} -bg ${BG:-2} -seed 31 ;;
  *) echo "unknown lane $LANE" >&2; exit 2 ;;
esac
idle; sleep 1.1
python3 -I - "$O" "$TAG" "$W/proxy.jsonl" <<'PY'
import json, sys, os, statistics as st
o, tag, plog = sys.argv[1:4]
r = {"tag": tag}
p = os.path.join(o, tag + ".meas")
if os.path.exists(p): r.update(json.load(open(p))); r.pop("cmd", None)
lg = os.path.join(o, tag + ".lg")
if os.path.exists(lg):
    for l in open(lg):
        if "=" in l and " " not in l.strip(): k, v = l.strip().split("=", 1); r[k] = v
ops = os.path.join(o, tag + ".ops.jsonl")
if os.path.exists(ops):
    cls = {}; bad = 0
    for l in open(ops):
        d = json.loads(l); cls.setdefault(d.get("class", ""), []).append(d.get("ms", 0))
        bad += 0 if d.get("exact") else 1
    r["bad"] = bad
    for c, lat in sorted(cls.items()):
        lat.sort(); q = lambda f: lat[min(len(lat) - 1, int(f * len(lat)))]
        pre = "" if c in ("whole", "sparse", "clustered", "range") else c + "_"
        r.update({pre + "ops": len(lat), pre + "p50": round(q(.5), 2), pre + "p95": round(q(.95), 2), pre + "p99": round(q(.99), 2), pre + "sum_ms": round(sum(lat), 1)})
n = b = 0; infl = 0; spans = []
for l in open(plog):
    d = json.loads(l)
    if d["label"] != tag or d["m"] != "GET": continue
    n += 1; b += d["resp_b"]; infl = max(infl, d["infl"]); spans.append((d["t0"], d["t0"] + d["tot_ms"]))
spans.sort(); busy = 0; cur = None
for s, e in spans:
    if cur is None or s > cur[1]:
        if cur: busy += cur[1] - cur[0]
        cur = [s, e]
    else: cur[1] = max(cur[1], e)
if cur: busy += cur[1] - cur[0]
r.update(gets=n, get_bytes=b, max_infl=infl, busy_ms=round(busy), span_ms=round(spans[-1][1] - spans[0][0]) if spans else 0)
print(json.dumps(r))
PY
