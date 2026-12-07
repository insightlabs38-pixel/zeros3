#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma573"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOMAXPROCS=1 LR275_INPUT="$d/lr254/input"
(cd "$o/raw";sha256sum -c binaries.sha256)
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/repeat-pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias alias native base native base alias)
 if test "$i" = 1;then order=(alias native base base native alias alias base native);fi
 for k in "${order[@]}";do
  v="$k";test "$k" != alias || v=base
  cd "$o/$v"
  taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status;exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA573RealPlannerControlled$/^region$' -test.v -test.count=1 >>"$raw/$k.log" 2>&1
 done
 python3 "$o/code/compare_repeat.py" "$raw" >"$raw/compare.tsv"
done
