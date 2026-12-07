#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma542"
exec 9>"$d/.small-native-compiler.lock"; flock 9
(cd "$o/raw"; sha256sum -c binaries.sha256)
export MA538_INPUTS="$d/ma541/input" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1; then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
   v="$k";test "$v" != alias || v=base
   cd "$o/$v"
   taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA542ActualSignedHeadHeap$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$raw" >"$raw/summary.tsv"
done
