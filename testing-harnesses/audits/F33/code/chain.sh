#!/usr/bin/env bash
# chain.sh FAMILY ARM TAG: one backup-generation chain on a fresh copy of state s0.
# ARM: inc (incumbent `remote backup create`), new (same with -base the previous artifact),
#      bun (full bundle of S0, then changes-only deltas), rep (replicate -recursive to a peer).
# Steps: B0 on s0; B1 quiet; g2 sparse edit + snapshot -> B2; g3 next version + snapshot,
# prune keep-last 1, gc -> B3; then restore / verify / release. Receipts in $W/out/TAG.
set -u
FAM=$1 ARM=$2 TAG=$3; source "$(dirname "$0")/f33lib.sh"
D=${DATA:-/home/user/w/data}/$FAM; F=$W/fix/$FAM; O=$W/out/$TAG; A=$W/art/$TAG
stop_all 2>/dev/null; stopp peer; stopp peerproxy
rm -rf "$W/store" "$W/backend" "$W/peer" "$O" "$A" "$W/proxy.jsonl" "$W/peerproxy.jsonl" "$W/restore"*; mkdir -p "$O" "$A"
cp -a "$F/store" "$W/store"; cp -a "$F/backend" "$W/backend"; source "$F/ids"
sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null
start_backend; start_proxy; setnet idle 0 0 0
[ $ARM = inc -o $ARM = new ] && "$ZBIN" remote manage -store "$W/store" -init -confirm-no-unmanaged-copies -apply -json >"$O/manage.json"
if [ $ARM = rep ]; then start_peer; start_peerproxy; peernet idle 0 0; s3 -X PUT http://127.0.0.1:$NPORT/b -o /dev/null; fi
prev=""
backup() { # backup N: one generation of the arm's protection (store stopped except rep)
  local n=$1
  case $ARM in
    inc) step B$n "$ZBIN" remote backup create -store "$W/store" -dest "$A/b$n" -json ;;
    new) step B$n "$ZBIN" remote backup create -store "$W/store" -dest "$A/b$n" ${prev:+-base "$prev"} -json; prev="$A/b$n" ;;
    bun) local s=$2 b=${3:-}
         if [ -z "$b" ]; then step B$n "$ZBIN" bundle export -store "$W/store" -snapshot $s -out "$A/b$n.zs3b" -json
         else step B$n "$ZBIN" bundle export -store "$W/store" -snapshot $s -base-snapshot $b -changes-only -out "$A/b$n.zs3d" -json; fi ;;
    rep) start_local; peernet B$n $RTT $MBIT
         step B$n "$ZBIN" replicate -recursive -if-unchanged -from http://127.0.0.1:$LPORT -from-access-key $AK -from-secret-key $SK -region $REG \
           -to http://127.0.0.1:$QPORT -to-access-key $AK -to-secret-key $SK s3://b/ s3://b/
         peernet idle 0 0; stopp local ;;
  esac
  echo "B$n rc=$?" >>"$O/rc.txt"
}
change() { start_local; load "$1"; local s; s=$(snap); [ -n "${2:-}" ] && "$ZBIN" versions prune -store "$W/store" -bucket b -keep-last 1 -apply >/dev/null 2>&1; stopp local; echo $s; }
backup 0 $S0
backup 1 $S0 $S0
S2=$(change "$D/g2"); backup 2 $S2 $S0
S3=$(change "$D/g3" prune); "$ZBIN" gc -store "$W/store" -apply -json >"$O/gc3.json" 2>&1; backup 3 $S3 $S2
echo "S0=$S0 S2=$S2 S3=$S3" >"$O/ids"
du -sB1 "$W/store" "$W/backend" >"$O/du.store"; du -sB1 --apparent-size "$W/store" >>"$O/du.store"
for d in "$A"/*; do echo "$(du -sB1 "$d" | cut -f1) $(du -sB1 --apparent-size "$d" | cut -f1) $d"; done >"$O/du.art"
du -sB1 "$A" >>"$O/du.art"   # hard links counted once over the whole tree
cp "$W/proxy.jsonl" "$O/proxy.jsonl" 2>/dev/null; cp "$W/peerproxy.jsonl" "$O/peerproxy.jsonl" 2>/dev/null
find "$W/store" -type f | wc -l >"$O/store.files"
