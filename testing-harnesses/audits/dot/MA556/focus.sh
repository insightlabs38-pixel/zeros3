#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma556";prior="$d/ma552"
exec 9>"$d/.small-native-compiler.lock";flock 9
(cd "$o/raw";sha256sum -c binaries.sha256)
export GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 for round in 0 1;do
  raw="$o/raw/focused-$i-$round";mkdir -p "$raw"
  order=(base native alias alias native base)
  if test "$((i^round))" = 1; then order=(alias native base base native alias);fi
  for k in "${order[@]}";do
   v="$k";test "$v" != alias || v=base
   cd "$o/$v"
   taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA552PhysicalProjection$/^(curl-paths-arrow|curl-paths-duckdb|go-src-paths-duckdb|pa_delta)[.]parquet$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
  done
  python3 "$prior/code/summarize.py" "$raw" MA552 >"$raw/summary.tsv"
 done
done
