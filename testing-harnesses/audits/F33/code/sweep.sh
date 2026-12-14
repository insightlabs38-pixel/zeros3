#!/usr/bin/env bash
# sweep.sh TAG FAMILY: restore-durability scaling (M2). Uses the b3 artifact of an existing
# new-arm chain $W/art/$CHAIN; restores it (reader mode, full remote verify) with
# -sync-workers 0 (per-file fsync, incumbent behaviour) and 1 2 4 8 16, REPS rounds, order
# rotated each round. Receipts $W/out/TAG/S<w>-r<k>.
set -u
TAG=$1 FAM=$2; source "$(dirname "$0")/f33lib.sh"
CHAIN=${CHAIN:?chain tag with artifacts}; O=$W/out/$TAG; mkdir -p "$O"
stop_f33 2>/dev/null; ports_free || exit 1
rm -rf "$W/store" "$W/backend"; cp -a "$W/fix/$FAM/store" "$W/store"; cp -a "$W/keep/$CHAIN/backend" "$W/backend"
start_backend; start_proxy; setnet idle 0 0 0
ws=(0 1 2 4 8 16)
for k in $(seq ${REPS:-3}); do
  for i in "${!ws[@]}"; do w=${ws[$(( (i + k) % ${#ws[@]} ))]}
    rm -rf "$W/restore-s"*; sync; echo 3 >/proc/sys/vm/drop_caches 2>/dev/null
    step S$w-r$k "$ZBIN" remote backup restore -artifact "$W/art/$CHAIN/b3" -dest "$W/restore-s" -mode reader -sync-workers $w -json
  done
done
stop_f33
