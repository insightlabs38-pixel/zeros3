#!/usr/bin/env bash
# From MA33's experiment directory with generated engine variants:
# bash code/confirm.sh RAW_DIR FIXTURE_DIR
set -euo pipefail
raw=$1
export MA33_FIXTURES=$2 GOMAXPROCS=1 MA33_BENCH_CURL=1
core=$(awk '/Cpus_allowed_list/ {split($2,a,/[,-]/);print a[1]}' /proc/self/status)
bin(){
  case "$1" in
    stock) echo variants/stock/confirm.test;;
    core) echo variants/ring+tables+fuse/confirm.test;;
    plus-contiguous) echo variants/ring+contiguous+tables+fuse/confirm.test;;
  esac
}
for v in stock core plus-contiguous; do
  path=$(bin "$v"); test -x "$path"
  MA33_INCLUDE_CURL=1 "$path" -test.run '^TestMA33' -test.v >"$raw/confirmed-exact-$v.log" 2>&1
  grep -E 'MA33(EXACT|OUT|NATIVE)' "$raw/confirmed-exact-$v.log" | sed -E 's/^.*MA33(EXACT|OUT|NATIVE) /MA33\1 /' >"$raw/identity-$v.tsv"
  if [[ "$v" != stock ]]; then cmp "$raw/identity-$v.tsv" "$raw/identity-stock.tsv"; fi
done
for i in 1 2 3 4 5; do
  case $i in
    1|4) order=(stock core plus-contiguous);;
    2|5) order=(plus-contiguous core stock);;
    3) order=(core stock plus-contiguous);;
  esac
  for v in "${order[@]}"; do
    path=$(bin "$v")
    taskset -c "$core" "$path" -test.run '^$' -test.bench '^BenchmarkMA33Archive$/(memory|stream)/(curl|lua|nginx)$' -test.cpu 1 -test.benchmem -test.benchtime=180ms >"$raw/confirm-$v-$i.log"
    taskset -c "$core" "$path" -test.run '^$' -test.bench '^BenchmarkMA33(Writer|NativeEncode)$/(lua|nginx)$' -test.cpu 1 -test.benchmem -test.benchtime=180ms >"$raw/native-$v-$i.log"
  done
done
python3 code/summarize.py "$raw" confirm >"$raw/confirm.tsv"
python3 code/summarize.py "$raw" native >"$raw/native.tsv"
