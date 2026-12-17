#!/bin/bash
# Call only while the launcher holds both native locks, and only for new
# phases. Keep the compiler diagnostic on scratch until the ext4 receipt
# can be written. Never convert a failed compiler command into success.
set -euo pipefail
cache="$1"; receipt_fs="$2"; shift 2
[[ "$(basename "$cache")" == cache && -d "$cache" && ! -L "$cache" && -d "$receipt_fs" && "$#" -gt 0 ]]
tools="$(cd "$(dirname "$0")" && pwd)"
capture="$(mktemp /tmp/zeros3-native-receipt.XXXXXX)"
trap 'rm -f -- "$capture"' EXIT
status=0
"$@" >"$capture" 2>&1 || status=$?
free="$(df -m "$receipt_fs" | awk 'NR==2 {print $4}')"
if [[ "$free" =~ ^[0-9]+$ ]] && (( free < 24 )); then
    python3 "$tools/cache-reclaim.py" "$cache" --min-free 100000000 --age-hours 0 >&2 || true
fi
cat -- "$capture"
exit "$status"
