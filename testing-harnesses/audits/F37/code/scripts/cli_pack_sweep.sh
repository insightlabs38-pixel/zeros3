#!/bin/bash
# cli_pack_sweep.sh STORE WORK OUT LABEL BIN... -- for every pack of STORE (a
# lab store dir holding store/), delete that one pack from a disposable copy
# and run `BIN repair -from PEER` for each engine binary; then let the
# unpatched pin binary (first BIN) deep-verify the result. Writes JSON lines.
set -u
SRC=$1/store; WORK=$2; OUT=$3; LABEL=$4; shift 4; BINS=("$@")
AK=AKIAF37LABPEERACCESS; SK=F37LabPeerSecretKeyForRepairTests0123456
mkdir -p "$WORK"; rm -rf "$WORK/peer"; cp -a "$SRC" "$WORK/peer"
PORT=$((20000 + RANDOM % 20000))
"${BINS[0]}" serve -store "$WORK/peer" -addr 127.0.0.1:$PORT -access-key $AK -secret-key $SK >"$WORK/peer.log" 2>&1 &
PEER=$!; trap 'kill $PEER 2>/dev/null' EXIT; sleep 1
for p in "$SRC"/packs/*.pack; do
  id=$(basename "$p" .pack)
  for b in "${BINS[@]}"; do
    rm -rf "$WORK/v"; cp -a "$SRC" "$WORK/v"; rm "$WORK/v/packs/$id.pack"
    t0=$(date +%s.%N)
    "$b" repair -store "$WORK/v" -from http://127.0.0.1:$PORT -access-key $AK -secret-key $SK -json >"$WORK/rep.json" 2>"$WORK/rep.err"; rc=$?
    t1=$(date +%s.%N)
    "${BINS[0]}" verify -store "$WORK/v" -deep >"$WORK/ver.txt" 2>&1; vrc=$?
    python3 -I - "$WORK/rep.json" "$id" "$b" $rc $vrc "$t0" "$t1" "$LABEL" "$(basename $(dirname $SRC))" >>"$OUT" <<'PY'
import json,sys
f,pid,b,rc,vrc,t0,t1,label,store=sys.argv[1:]
try: r=json.load(open(f))
except Exception: r={}
print(json.dumps({"exp":"cli_pack_sweep","label":label,"store":store,"pack":pid,"bin":b.rsplit('/',1)[-1],"repair_rc":int(rc),
 "pin_deep_verify_ok":int(vrc)==0,"wall_s":float(t1)-float(t0),
 "post_repair_ok":r.get("post_repair_ok", r.get("PostRepairOK")),"bad_chunks":r.get("bad_chunks",r.get("BadChunks")),
 "bad_manifests":r.get("bad_manifests",r.get("BadManifests")),"manifests_repaired":r.get("manifests_repaired",r.get("ManifestsRepaired"))}))
PY
  done
done
