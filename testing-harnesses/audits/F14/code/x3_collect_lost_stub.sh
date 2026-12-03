#!/usr/bin/env bash
# X3 (F14): remote collect when a live pack's local stub AND sidecar are gone
# (cold/packs file loss, partial restore, stray rm), while the store's records
# still reference the pack. Uses F8's harness (code/f8lib.sh, setup_offloaded.sh).
# Usage: F8=<path to audits/F8/code> ZBIN=... W=... x3_collect_lost_stub.sh one|all
set -u
F8=${F8:?F8 code dir}; source "$F8/f8lib.sh"
VARIANT=$1; GRACE=${GRACE:-1s}
"$F8/setup_offloaded.sh" 6 1200000 >/dev/null 2>&1
COLD="$W/store/tiers/cold/packs"
STUB=$(ls "$COLD"/*.remote | head -1); ID=$(basename "$STUB" .remote)
echo "victim pack $ID; remote objects before: $(remote_keys | wc -l)"
mkdir -p "$W/saved"; cp -a "$COLD/." "$W/saved/"     # what a later restore of cold/packs would bring back
if [ "$VARIANT" = one ]; then rm "$COLD/$ID.pack" "$COLD/$ID.remote"; else rm -f "$COLD"/*; fi
echo "local cold files now: $(ls "$COLD" | wc -l)"
echo "--- verify (before collect)"; "$ZBIN" verify -store "$W/store" 2>&1 | tail -3
sleep 2
echo "--- remote status"; "$ZBIN" remote status -store "$W/store" -json 2>&1 | tr -d ' \n' | cut -c1-300; echo
echo "--- collect apply (grace $GRACE)"; "$ZBIN" remote collect -store "$W/store" -grace "$GRACE" -apply -json 2>&1 | tr -d ' \n' | cut -c1-600; echo
echo "remote objects after: $(remote_keys | wc -l); victim present: $(remote_keys | grep -c "$ID")"
echo "--- restore cold/packs from the saved copy and read everything"
rm -f "$COLD"/*; cp -a "$W/saved/." "$COLD/"
start_local; check_oracle "$W/bodies/oracle.txt"; stop_local
echo "--- verify -deep"; "$ZBIN" verify -store "$W/store" -deep 2>&1 | tail -3
