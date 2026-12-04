#!/usr/bin/env bash
# DF38 C2 controls on the DF38 engine (F8 harness; F8, ZBIN, W). MODE=unmanaged:
# the F8 E2 `cp -a` procedure on a store without `remote manage` -> collect
# refuses, the copy reads back exactly. MODE=managed-copy: the store is managed,
# then copied with `cp -a` (the unsupported procedure the warning names) ->
# collect on the original is allowed and the copy loses the collected objects;
# the copy itself refuses destructive work (location binding).
set -u
F8=${F8:?}; source "$F8/f8lib.sh"; MODE=${MODE:?unmanaged|managed-copy}
NO_OFFLOAD=1 "$F8/setup_offloaded.sh" 6 1200000 >/dev/null 2>&1
[ $MODE = managed-copy ] && "$ZBIN" remote manage -store "$W/store" -init -confirm-no-unmanaged-copies -apply >/dev/null && echo "managed"
"$ZBIN" remote offload -store "$W/store" -apply -json >/dev/null 2>&1; echo "offload exit $?"
cp -a "$W/store" "$W/backup"; cp "$W/bodies/oracle.txt" "$W/backup-oracle.txt"
start_local; del_obj k000; del_obj k001; stop_local
"$ZBIN" versions prune -store "$W/store" -bucket b -keep-last 0 -apply >/dev/null 2>&1
"$ZBIN" gc -store "$W/store" -apply >/dev/null 2>&1; sleep 2
"$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json 2>&1 | tr -d ' \n' | cut -c1-300; echo
echo "remote payload objects after collect: $(remote_keys | grep -c -E '/(packs|bundles)/')"
"$ZBIN" remote collect -store "$W/backup" -grace 1s -apply 2>&1 | head -1 | cut -c1-200
rm -rf "$W/store"; cp -a "$W/backup" "$W/store"
echo "--- restored cp -a copy ($MODE)"; start_local; check_oracle "$W/backup-oracle.txt"; stop_local
