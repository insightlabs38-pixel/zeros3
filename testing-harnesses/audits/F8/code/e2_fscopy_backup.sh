#!/usr/bin/env bash
# E2: the documented filesystem-level backup ("A stopped store can also be
# protected by a filesystem snapshot or copy", docs/OPERATIONS.md) of a store
# with offloaded packs, then ordinary delete + prune + gc + remote collect on the
# original, then restore of the copy. Oracle: the copy's acknowledged objects.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f8lib.sh"
GRACE=${GRACE:-1s}
"$HERE/setup_offloaded.sh" 6 1200000 >/dev/null 2>&1
cp -a "$W/store" "$W/backup"                       # stopped store, all roots inside
cp "$W/bodies/oracle.txt" "$W/backup-oracle.txt"   # what the backup acknowledges
echo "backup taken: $(find "$W/backup" -name '*.remote' | wc -l) live sidecars, remote objects $(remote_keys | wc -l)"
start_local; del_obj k000; del_obj k001; stop_local
"$ZBIN" versions prune -store "$W/store" -bucket b -keep-last 0 -apply >/dev/null 2>&1; echo "prune exit $?"
"$ZBIN" gc -store "$W/store" -apply -json 2>&1 | grep -E '"(deleted_packs|packs_deleted|dead_packs)"' | tr -d ' \n'; echo
echo "original after gc: $(ls "$W/store/tiers/cold/packs" | grep -c 'remote-retired') retired sidecars"
sleep 2
"$ZBIN" remote collect -store "$W/store" -grace $GRACE -apply -json 2>&1 | tr -d ' \n' | cut -c1-400; echo
echo "remote objects after collect: $(remote_keys | wc -l)"
# Restore: the backup copy replaces the original (stopped), as a restore would.
rm -rf "$W/store"; cp -a "$W/backup" "$W/store"
echo "--- restored backup, reading its acknowledged objects"
start_local; check_oracle "$W/backup-oracle.txt"; stop_local
"$ZBIN" verify -store "$W/store" -deep 2>&1 | tail -2
