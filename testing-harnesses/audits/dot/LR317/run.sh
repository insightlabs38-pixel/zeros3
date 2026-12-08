#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export TMPDIR="$PWD"
test "$(df -Pk . | awk 'END {print $4}')" -gt 1258291
df -T . >fs.txt
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1; do
 pin="${cpus[i]}"
 taskset -c "$pin" python3 probe.py "$i" >"pin-$pin.jsonl"
done
