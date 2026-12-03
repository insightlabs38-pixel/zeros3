#!/usr/bin/env bash
# Build a disposable store with N objects, move them cold, configure the
# remote (optionally through a proxy port RPORT) and offload. Prints JSON reports.
# Usage: ZBIN=... W=... setup_offloaded.sh N SIZE [bundle-below]
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f8lib.sh"
N=$1 SIZE=$2 BB=${3:-1048576}; RPORT=${RPORT:-$BPORT}
python3 -I "$HERE/gen_bodies.py" "$W/bodies" "$N" "$SIZE" 8
start_backend
start_local
s3 PUT "http://127.0.0.1:$LPORT/b" $AK $SK -o /dev/null
while read -r k h; do put_obj "$k" "$W/bodies/$k"; done <"$W/bodies/oracle.txt"
stop_local
"$ZBIN" tier move -store "$W/store" -from hot -to cold -all -apply -json >"$W/tiermove.json" 2>&1 || { echo "tier move failed"; cat "$W/tiermove.json"; }
"$ZBIN" remote init -store "$W/store" -endpoint "http://127.0.0.1:$RPORT" -bucket f8remote -prefix f8 -region $REG
[ -n "${NO_OFFLOAD:-}" ] && exit 0
"$ZBIN" remote offload -store "$W/store" -apply -json -bundle-below "$BB" >"$W/offload.json" 2>&1; echo "offload exit $?"
