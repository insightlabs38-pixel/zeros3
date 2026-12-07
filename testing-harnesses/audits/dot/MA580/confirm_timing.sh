#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma580"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOMAXPROCS=1 MA551_FIXTURES="$d/ma551/frozen"
(cd "$o/raw";sha256sum -c binaries.sha256)
for i in $(python3 -c 'import os; a=sorted(os.sched_getaffinity(0));print(a[0],a[-1])');do
 raw="$o/raw/repeat-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" != 0;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  a="$k";test "$a" != alias || a=base
  cd "$o/$a"
  taskset -c "$i" "$o/raw/$a.test" -test.run '^TestMA580ActualSnapshotGraph$' -test.count=1 -test.v >>"$raw/$k.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$raw">"$raw/summary.tsv"
done
