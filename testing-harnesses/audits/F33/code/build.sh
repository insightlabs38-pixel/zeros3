#!/usr/bin/env bash
# build.sh FAMILY: state s0 of a family in $W/fix/FAMILY (store + remote backend + ids):
# generation g0 loaded by directory sync, snapshot S0, compacted, moved cold, remote
# configured (through the shaper port), every cold pack offloaded (the chain manages its own copy: the owner fence binds a directory).
set -eu
FAM=$1; source "$(dirname "$0")/f33lib.sh"
D=${DATA:-/home/user/w/data}/$FAM; F=$W/fix/$FAM
stop_f33 2>/dev/null || true; ports_free; rm -rf "$W/store" "$W/backend" "$F"; mkdir -p "$F"
start_backend; start_proxy; setnet idle 0 0 0
start_local; s3 -X PUT http://127.0.0.1:$LPORT/b -o /dev/null
load "$D/g0"; S0=$(snap); stopp local
"$ZBIN" compact -store "$W/store" >/dev/null
"$ZBIN" tier move -store "$W/store" -from hot -to cold -all -apply >/dev/null
"$ZBIN" remote init -store "$W/store" -endpoint http://127.0.0.1:$PPORT -bucket $BKT -prefix s/$FAM >/dev/null
"$ZBIN" remote offload -store "$W/store" -apply -json >"$F/offload.json"
stop_f33
cp -a "$W/store" "$F/store"; cp -a "$W/backend" "$F/backend"; echo "S0=$S0" >"$F/ids"
du -sB1 "$F/store" "$F/backend" | tee "$F/du.txt"
