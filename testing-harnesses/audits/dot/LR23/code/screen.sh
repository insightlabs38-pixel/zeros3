#!/usr/bin/env bash
# From LR23 with binaries prepared, pass output dir and pinned MA33 dev assets.
set -euo pipefail
raw=$1; export GOMAXPROCS=1 MA33_FIXTURES=$2
mkdir -p "$raw"
cpu=$(awk '/Cpus_allowed_list/ {split($2,a,/[,-]/);print a[1]}' /proc/self/status)
variants/trace/trace.test -test.run '^TestLR23Trace$' -test.v >"$raw/trace.log" 2>&1
for v in stock prefix frontier shift prefix+frontier inline; do
  label=${v//+/-}
  "variants/$v/confirm.test" -test.run '^TestLR23(RankTape|NativeProfileTape)$' -test.v >"$raw/exact-$label.log" 2>&1
  grep -E 'LR23(RANK|NATIVE)' "$raw/exact-$label.log" | sed -E 's/^.*LR23(RANK|NATIVE) /LR23\1 /' >"$raw/parity-$label.tsv"
  [[ "$v" == stock ]] || cmp "$raw/parity-$label.tsv" "$raw/parity-stock.tsv"
done
for i in 1 2 3 4 5; do
  case $i in
    1|4) order=(stock prefix frontier shift prefix+frontier);;
    2|5) order=(prefix+frontier shift frontier prefix stock);;
    3) order=(frontier stock shift prefix+frontier prefix);;
  esac
  for v in "${order[@]}";do
    label=${v//+/-}
    taskset -c "$cpu" "variants/$v/confirm.test" -test.run '^$' -test.bench '^BenchmarkLR23Native$/(lua|nginx)/(p0|p7)$' -test.benchmem -test.cpu 1 -test.benchtime=150ms >"$raw/lane-$label-$i.log" 2>&1
  done
done
