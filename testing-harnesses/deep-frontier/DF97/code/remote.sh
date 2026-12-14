#!/usr/bin/env bash
# remote.sh setup NAME SRCSTORE | run TAG BIN NAME RTT_MS MBIT [CACHE_MIB]
# DF97 (from DF87) remote verify -deep lane on DF55's f23lib (zeros3 serve as the signed S3 remote behind DF80's
# netproxy shaper, loopback, scratch credentials). setup offloads a copy of SRCSTORE (cold LZRC packs)
# and snapshots store+backend; run restores the snapshot, sets the link and runs verify -deep with
# memory and disk page caches of CACHE_MIB (default: engine defaults). Prints one JSON line.
set -u
L=/home/user/zeros3/testing-harnesses/deep-frontier/DF55/code/lanes
export BIN=${BIN:-/home/user/fx97/tools} W=${W:-/home/user/fx97/rem}
CMD=$1; shift
case $CMD in
setup) NAME=$1 SRC=$2; ZBIN=${ZBIN:-/home/user/fx97/bin/zeros3-base}; source $L/f23lib.sh
  stop_all; rm -rf $W/store $W/backend; cp -a $SRC $W/store; start_backend; start_proxy; setnet idle 0 0 0
  $ZBIN remote init -store $W/store -endpoint http://127.0.0.1:$PPORT -bucket f23remote -prefix f23 -region $REG >/dev/null
  $ZBIN remote offload -store $W/store -apply -json >$W/$NAME.offload.json
  $ZBIN remote manage -store $W/store -init -apply >/dev/null
  $ZBIN remote manage -store $W/store -release-hold -confirm-no-unmanaged-copies -apply >/dev/null
  stopp backend; rm -rf $W/store.$NAME $W/backend.$NAME; cp -a $W/store $W/store.$NAME; cp -a $W/backend $W/backend.$NAME; stop_all
  du -sh $W/store.$NAME $W/backend.$NAME ;;
run) TAG=$1 Z=$2 NAME=$3 RTT=$4 DN=$5 C=${6:-}; ZBIN=$Z; source $L/f23lib.sh
  stop_all; rm -rf $W/store $W/backend; cp -a $W/store.$NAME $W/store; cp -a $W/backend.$NAME $W/backend
  start_backend; start_proxy; setnet $TAG $RTT $DN $DN 0
  [ -n "$C" ] && export ZEROS3_REMOTE_CACHE_MIB=$C ZEROS3_REMOTE_DISK_CACHE_MIB=$C
  mkdir -p $W/out; python3 -I $L/meas.py $W/out/$TAG.meas -- env DF97DBG=${DBG:-} $Z verify -store $W/store -deep -json >/dev/null 2>$W/out/$TAG.err
  setnet idle 0 0 0; sleep 1.1
  python3 -I - $W/out/$TAG.meas $W/proxy.jsonl $TAG <<'PY'
import json, sys
m = json.load(open(sys.argv[1])); m.pop("cmd", None)
o = json.load(open(sys.argv[1] + ".out"))
gets = byts = 0
for l in open(sys.argv[2]):
    d = json.loads(l)
    if d.get("label") == sys.argv[3] and d.get("method", "GET") == "GET":
        gets += 1; byts += d.get("resp_b", 0)
m.update(tag=sys.argv[3], gets=gets, bytes=byts, ok=not o.get("issues"), verified=o.get("chunks_checked"))
print(json.dumps(m))
PY
  stop_all ;;
esac
