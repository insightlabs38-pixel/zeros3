#!/usr/bin/env bash
# screen1.sh REGIME RTT UP DOWN: lifecycle lanes on fresh copies of the
# offloaded (or pre-offload) store; receipts in $W/screen/<regime>-<lane>.*
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f23lib.sh"
R=$1; RTT=$2; UP=$3; DN=$4; LANES=${LANES:-offload recall verifydeep scrub tiermove collect backup restore}
O=$W/screen; mkdir -p $O
fresh() { stopp backend; rm -rf "$W/store" "$W/backend" && cp -a "$W/store.${1:-offloaded}" "$W/store" && cp -a "$W/backend.${1:-offloaded}" "$W/backend"; start_backend; }
# owner: the restored copy takes the (isolated, restored) registry over, unshaped, before the lane
owner() { setnet "$R-prep" 0 0 0; $ZBIN remote manage -store $W/store -takeover -previous-owner-stopped -apply >/dev/null || echo "takeover failed"; }
run() { local lane=$1; shift; setnet "$R-$lane" $RTT $UP $DN; python3 -I "$HERE/meas.py" "$O/$R-$lane.meas" -- "$@"; sleep 1.2; python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$R-$lane" >"$O/$R-$lane.trace"; echo "$R $lane $(cat $O/$R-$lane.meas)"; cat $O/$R-$lane.trace; }
for lane in $LANES; do case $lane in
  offload) fresh cold; run offload $ZBIN remote offload -store $W/store -apply -json ;;
  recall) fresh; run recall $ZBIN remote recall -store $W/store -apply -json ;;
  verifydeep) fresh; run verifydeep $ZBIN verify -store $W/store -deep -json ;;
  scrub) fresh; run scrub $ZBIN scrub -store $W/store ;;
  tiermove) fresh; run tiermove $ZBIN tier move -store $W/store -from cold -to warm -all -apply -json ;;
  collect) fresh; setnet "$R-collect-prep" 0 0 0
     owner; $ZBIN tier move -store $W/store -from cold -to warm -all -apply -json >/dev/null 2>&1   # retires every stub
     run collect $ZBIN remote collect -store $W/store -grace 0s -apply -json ;;
  backup) fresh; owner
     rm -rf $W/bk-$R; run backup $ZBIN remote backup create -store $W/store -dest $W/bk-$R; cp -a $W/store $W/store.managed-$R ;;
  restore) rm -rf $W/rs-$R; run restore $ZBIN remote backup restore -artifact $W/bk-$R -dest $W/rs-$R -mode local ;;
esac; done
