#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma546"; p="$d/ma540"; q="$d/ma545"
exec 9>"$d/.small-native-compiler.lock"; flock 9
test -s "$q/raw/summary.tsv"
(cd "$p/raw";sha256sum -c binaries.sha256)
(cd "$q/raw";sha256sum -c binary.sha256)
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
export GOMAXPROCS=1 MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data"
for i in 0 1; do
 cpu="${cpus[i]}"
 raw="$o/raw/pin-$i"; mkdir -p "$raw"
 order=(base compact native alias alias native compact base)
 if test "$i" = 1; then order=(alias native compact base base compact native alias);fi
 for k in "${order[@]}"; do
  case "$k" in
  base|alias) bin="$p/raw/base.test"; dir="$p/base";;
  compact) bin="$p/raw/native.test"; dir="$p/native";;
  native) bin="$q/raw/native.test"; dir="$q/native";;
  esac
  cd "$dir"
  taskset -c "$cpu" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$bin" \
     -test.run '^TestMA522PhysicalProjection$/^gisette-dict-256-snappy-v1[.]parquet$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$raw" MA522 >"$raw/summary.tsv"
done
