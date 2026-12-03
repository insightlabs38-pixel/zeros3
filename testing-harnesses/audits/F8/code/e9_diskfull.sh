#!/usr/bin/env bash
# E9: real ENOSPC during offload's local writes (sidecar, read index, stub).
# The store lives on a small dedicated tmpfs (FULLDIR, root mounts it); a filler
# file leaves FREE bytes, then offload runs; the filler is removed, offload is
# rerun and collect clears orphans. Oracle and verify -deep after each step.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f8lib.sh"
FULLDIR=${FULLDIR:?tmpfs mount}; FREE=${FREE:-0}
mkdir -p "$FULLDIR/store"; ln -sfn "$FULLDIR/store" "$W/store"
NO_OFFLOAD=1 "$HERE/setup_offloaded.sh" 6 1200000 >/dev/null 2>&1
st() { local d="$W/store/tiers/cold/packs"; echo "state: stubs=$(for f in "$d"/*.pack; do head -c4 "$f" | grep -c ZSRB; done | paste -sd+ | bc) sidecars=$(ls "$d" | grep -c '\.remote$') tmp=$(find -L "$W/store" -path '*tmp*' -type f | wc -l) remote=$(remote_keys | wc -l) free=$(df -B1 --output=avail "$FULLDIR" | tail -1)"; }
avail=$(df -B1 --output=avail "$FULLDIR" | tail -1)
fallocate -l $((avail - FREE)) "$FULLDIR/filler" 2>/dev/null || dd if=/dev/zero of="$FULLDIR/filler" bs=1 count=0 seek=$((avail - FREE)) status=none
echo "free before offload: $(df -B1 --output=avail "$FULLDIR" | tail -1) B (target $FREE)"
"$ZBIN" remote offload -store "$W/store" -apply -json >"$W/off.json" 2>&1; echo "offload exit $?: $(grep -h '^zeros3:' "$W/off.json" | cut -c1-200)$(tr -d ' \n' <"$W/off.json" | grep -oE '"(packs|objects)":[0-9]+' | tr '\n' ' ')"
st
truncate -s 0 "$FULLDIR/filler"; echo "filler emptied; free $(df -B1 --output=avail "$FULLDIR" | tail -1) B"
start_local; check_oracle "$W/bodies/oracle.txt"; stop_local
echo "rerun offload: $("$ZBIN" remote offload -store "$W/store" -apply -json 2>&1 | tr -d ' \n' | grep -oE '"(packs|objects)":[0-9]+|^zeros3:.{0,160}' | tr '\n' ' ')"
sleep 2; echo "collect: $("$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json 2>&1 | tr -d ' \n' | grep -oE '"(live_objects|pending_sidecars_cleared|retired_sidecars_removed)":[0-9]+|"deleted":\[[^]]*\]|^zeros3:.{0,160}' | sed 's/[0-9a-f]\{64\}/H/g' | tr '\n' ' ')"
st
start_local; check_oracle "$W/bodies/oracle.txt"; stop_local
echo "verify -deep: $("$ZBIN" verify -store "$W/store" -deep 2>&1 | tail -1)"
stop_backend
