#!/usr/bin/env bash
# repfix.sh: independent local store for repair.py, from the kept scored chain $SRC (default sc-dsrc-t1-new-r1)
# (local restore of b3 against a copy of its backend). Post-freeze, not a scored run.
set -u; source "$(dirname "$0")/f33lib.sh"
stop_f33 2>/dev/null; ports_free || exit 1
rm -rf "$W/backend" "$W/repstore"; cp -a "$W/keep/${SRC:-sc-dsrc-t1-new-r1}/backend" "$W/backend"
start_backend; start_proxy; setnet idle 0 0 0
"$ZBIN" remote backup restore -artifact "$W/art/${SRC:-sc-dsrc-t1-new-r1}/b3" -dest "$W/repstore" -mode local -json >"$W/repstore.json"
stop_f33
