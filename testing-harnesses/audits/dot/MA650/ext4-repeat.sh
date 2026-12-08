#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export TMPDIR="$PWD/ma650/ext4-tmp"
mkdir -p "$TMPDIR" ma650/ext4-ab
df -T "$TMPDIR" >ma650/ext4-ab/fs.txt
test "$(df -Pk "$TMPDIR"|awk 'END{print $4}')" -gt 1258291
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"; mkdir -p "ma650/ext4-ab/pin-$pin"; order=(stock cursor alias); if test "$i" = 1;then order=(alias cursor stock);fi
 for a in "${order[@]}";do v=$a;test "$a" != alias || v=stock
  (cd "ma650/$v"; GOMAXPROCS=1 taskset -c "$pin" "../$v.test" -test.v -test.run '^TestMA650ReopenedEviction$' -test.count=3) >"ma650/ext4-ab/pin-$pin/$a.log" 2>&1
 done
done
python3 ma650/summarize.py ma650/ext4-ab >ma650/ext4-ab/summary.tsv
