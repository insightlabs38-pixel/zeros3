#!/usr/bin/env bash
# chain.sh FAMILY ARM TAG: one backup-generation chain on a fresh copy of state s0.
# ARM: inc (incumbent `remote backup create`), new (same with -base the previous artifact),
#      bun (full bundle of S0, then changes-only deltas), rep (replicate -recursive to a peer).
# Steps: B0 on s0; B1 quiet; g2 sparse edit + snapshot -> B2; g3 next version + snapshot,
# prune keep-last 1, gc -> B3; then restore / verify / release. Receipts in $W/out/TAG.
set -u
FAM=$1 ARM=$2 TAG=$3; source "$(dirname "$0")/f33lib.sh"
D=${DATA:-/home/user/w/data}/$FAM; F=$W/fix/$FAM; O=$W/out/$TAG; A=$W/art/$TAG
stop_f33 2>/dev/null; ports_free || exit 1
rm -rf "$W/store" "$W/backend" "$W/peer" "$O" "$A" "$W/proxy.jsonl" "$W/peerproxy.jsonl" "$W/restore"*; mkdir -p "$O" "$A"
cp -a "$F/store" "$W/store"; cp -a "$F/backend" "$W/backend"; source "$F/ids"
sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null
start_backend; start_proxy; setnet idle 0 0 0
if [ $ARM = inc -o $ARM = new ]; then
  "$ZBIN" remote manage -store "$W/store" -init -confirm-no-unmanaged-copies -apply -json >"$O/manage.json" || { echo "manage failed" >&2; stop_f33; exit 1; }
fi
if [ $ARM = rep ]; then start_peer; start_peerproxy; peernet idle 0 0; s3 -X PUT http://127.0.0.1:$NPORT/b -o /dev/null; fi
prev=""
SWO=""; [ $ARM = new -a -n "${SW:-}" ] && SWO="-sync-workers $SW"   # M2 batched durability (new arm only)
backup() { # backup N: one generation of the arm's protection (store stopped except rep)
  local n=$1 rc
  case $ARM in
    inc) step B$n "$ZBIN" remote backup create -store "$W/store" -dest "$A/b$n" -json ;;
    new) step B$n "$ZBIN" remote backup create -store "$W/store" -dest "$A/b$n" ${prev:+-base "$prev"} -proof $SWO -json; prev="$A/b$n" ;;
    bun) local s=$2 b=${3:-}
         if [ -z "$b" ]; then step B$n "$ZBIN" bundle export -store "$W/store" -snapshot $s -out "$A/b$n.zs3b" -json
         else step B$n "$ZBIN" bundle export -store "$W/store" -snapshot $s -base-snapshot $b -changes-only -out "$A/b$n.zs3d" -json; fi ;;
    rep) start_local; peernet B$n $RTT $MBIT
         step B$n "$ZBIN" replicate -recursive -if-unchanged -from http://127.0.0.1:$LPORT -from-access-key $AK -from-secret-key $SK -region $REG \
           -to http://127.0.0.1:$QPORT -to-access-key $AK -to-secret-key $SK s3://b/ s3://b/
         peernet idle 0 0; stopp local ;;
  esac
  rc=$(python3 -Ic 'import json,sys; print(json.load(open(sys.argv[1]))["rc"])' "$O/B$n" 2>/dev/null); echo "B$n rc=$rc" >>"$O/rc.txt"
}
change() { start_local; load "$1"; local s; s=$(snap); [ -n "${2:-}" ] && "$ZBIN" versions prune -store "$W/store" -bucket b -keep-last 1 -apply >/dev/null 2>&1; stopp local; echo $s; }
backup 0 $S0
backup 1 $S0 $S0
# settle N: what a tiered store does between generations (unmeasured): gc, compact, move cold,
# offload new cold packs (TIER=0 keeps new generations local, the earlier dev shape)
settle() { "$ZBIN" gc -store "$W/store" -apply -json >"$O/gc$1.json" 2>&1
  [ "${TIER:-1}" = 1 ] || return 0
  "$ZBIN" compact -store "$W/store" >/dev/null 2>&1
  "$ZBIN" tier move -store "$W/store" -from hot -to cold -all -apply >/dev/null 2>&1
  "$ZBIN" remote offload -store "$W/store" -apply -json >"$O/offload$1.json" 2>&1 || echo "offload $1 failed" >>"$O/rc.txt"; }
S2=$(change "$D/g2"); settle 2; backup 2 $S2 $S0
S3=$(change "$D/g3" prune); settle 3; backup 3 $S3 $S2
echo "S0=$S0 S2=$S2 S3=$S3" >"$O/ids"
# recovery side, bundle arm: import the full bundle and every delta into a new store, deep verify
if [ $ARM = bun ]; then
  sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null
  step R3B bash -c 'for f in "$2"/b0.zs3b "$2"/b2.zs3d "$2"/b3.zs3d; do "$0" bundle import -store "$1" -in "$f" -json >/dev/null || exit 1; done' "$ZBIN" "$W/restore-b" "$A"
  step D3B "$ZBIN" verify -store "$W/restore-b" -deep -json
fi
# recovery side (managed arms): verify, restore reader + first read, restore local, release + collect
PROBE=${PROBE:-fmt/doc.go}
if [ $ARM = inc -o $ARM = new ]; then
  sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null
  step V3 "$ZBIN" remote backup verify -artifact "$A/b3" -json
  sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null
  PA=""; [ $ARM = new ] && PA="-proof-age ${PROOFAGE:-24h}"
  [ $ARM = new ] && { sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null; step V3P "$ZBIN" remote backup verify -artifact "$A/b3" $PA -json; }
  sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null
  step R3R "$ZBIN" remote backup restore -artifact "$A/b3" -dest "$W/restore-r" -mode reader $PA $SWO -json
  # first read from the restored reader: serve start + one verified GET of a g3 object
  step T3R bash -c '"$0" serve -store "$1" -addr 127.0.0.1:$2 -access-key $3 -secret-key $4 -region $5 >"$1.serve.log" 2>&1 & p=$!
    for i in $(seq 400); do curl -s -o /dev/null http://127.0.0.1:$2/ && break; sleep 0.025; done
    curl -sS --fail --aws-sigv4 "aws:amz:$5:s3" --user "$3:$4" http://127.0.0.1:$2/b/$6 | sha256sum; rc=${PIPESTATUS[0]}; kill $p; wait $p; exit $rc' \
    "$ZBIN" "$W/restore-r" $LPORT $AK $SK $REG "$PROBE"
  sha256sum <"$D/g3/$PROBE" >"$O/T3R.want"
  sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null
  step R3L "$ZBIN" remote backup restore -artifact "$A/b3" -dest "$W/restore-l" -mode local $SWO -json
  step D3L "$ZBIN" verify -store "$W/restore-l" -deep -json
  ids=$(python3 -Ic 'import json,sys; print(" ".join(json.load(open(sys.argv[1]+"/B"+n+".out"))["backup_id"] for n in "012"))' "$O")
  step REL bash -c 'for i in $2; do "$0" remote backup release -store "$1" -id $i -apply -json || exit 1; done' "$ZBIN" "$W/store" "$ids"
  step COL "$ZBIN" remote collect -store "$W/store" -grace 0s -apply -json
  step V3b "$ZBIN" remote backup verify -artifact "$A/b3" -json
fi
du -sB1 "$W/store" "$W/backend" >"$O/du.store"; du -sB1 --apparent-size "$W/store" >>"$O/du.store"
for d in "$A"/*; do echo "$(du -sB1 "$d" | cut -f1) $(du -sB1 --apparent-size "$d" | cut -f1) $d"; done >"$O/du.art"
du -sB1 "$A" >>"$O/du.art"   # hard links counted once over the whole tree
curl -s -o /dev/null http://127.0.0.1:$CPORT/stats; curl -s -o /dev/null http://127.0.0.1:$QCPORT/stats; sleep 0.2
cp "$W/proxy.jsonl" "$O/proxy.jsonl" 2>/dev/null; cp "$W/peerproxy.jsonl" "$O/peerproxy.jsonl" 2>/dev/null
stop_f33
[ "${KEEP:-0}" = 1 ] && { rm -rf "$W/keep/$TAG"; mkdir -p "$W/keep/$TAG"; cp -a "$W/backend" "$W/keep/$TAG/backend"; }
find "$W/store" -type f | wc -l >"$O/store.files"
