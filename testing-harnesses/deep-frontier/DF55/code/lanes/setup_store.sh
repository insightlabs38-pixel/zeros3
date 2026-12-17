#!/usr/bin/env bash
# setup_store.sh SETDIR [bundle-below]: fresh store under $W/store holding the
# set's objects (PUT through serve, exact), all packs moved cold, the remote
# configured through the proxy, then offloaded under the current network.
# Writes $W/setup.json (put, tier move, offload reports and proxy stats).
set -eu
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f23lib.sh"
SET=$1; BB=${2:-1048576}
rm -rf "$W/store"; mkdir -p "$W/store"
start_local
lg mkbucket -manifest "$SET/manifest.jsonl" -bucket b >/dev/null
lg put -manifest "$SET/manifest.jsonl" -bucket b -conc 4 -lane setup -out "$W/setup-put.jsonl"
stopp local
if [ "${ENC:-lzrc}" = raw ]; then
  "$ZBIN" tier move -store "$W/store" -from hot -to cold -all -apply -json >"$W/tiermove.json"
else # production cold path: policy + rebalance recodes cold packs (LZRC restartable records)
  "$ZBIN" tier policy set -store "$W/store" -scope current -bucket b -tier cold -json >/dev/null
  "$ZBIN" tier rebalance -store "$W/store" -apply -offload=false -json >"$W/tiermove.json"
fi
"$ZBIN" remote init -store "$W/store" -endpoint "http://127.0.0.1:$PPORT" -bucket f23remote -prefix f23 -region $REG >/dev/null
rm -rf "$W/store.cold"; cp -a "$W/store" "$W/store.cold"; stopp backend; cp -a "$W/backend" "$W/backend.cold"; start_backend
t0=$(date +%s.%N)
"$ZBIN" remote offload -store "$W/store" -apply -json -bundle-below "$BB" >"$W/offload.json"
t1=$(date +%s.%N)
echo "{\"offload_wall_s\":$(echo "$t1 - $t0" | bc)}" >"$W/offload-wall.json"
"$ZBIN" remote status -store "$W/store" -json >"$W/remote-status.json"
# Managed repository (DF38): the owner, no unmanaged copies; then snapshot
# the store and the endpoint together so every lane starts identical.
"$ZBIN" remote manage -store "$W/store" -init -apply >/dev/null
"$ZBIN" remote manage -store "$W/store" -release-hold -confirm-no-unmanaged-copies -apply >/dev/null
stopp backend; rm -rf "$W/store.offloaded" "$W/backend.offloaded"
cp -a "$W/store" "$W/store.offloaded"; cp -a "$W/backend" "$W/backend.offloaded"
start_backend
