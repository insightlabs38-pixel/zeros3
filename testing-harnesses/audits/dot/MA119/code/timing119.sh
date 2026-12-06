#!/usr/bin/env bash
# Interleaved A/A and A/B processes, always same permitted CPU.
set -euo pipefail
p=$1
selected=$2
a=$3
export MA100_MANAGED="$a/holdout/Microsoft.CodeAnalysis.Common-4.14.0.dll:$a/original/Newtonsoft.Json-13.0.4.dll"
export GOMAXPROCS=1 GOGC=100
mkdir -p "$p/timing"
while ! test -s "$p/logs/native-$selected.tsv"; do sleep 1; done
seq=(rebased "$selected" "$selected" rebased rebased rebased rebased "$selected" "$selected" rebased prefix prefix prefix+dense+tail prefix+dense+tail)
for k in "${!seq[@]}"; do
  f=${seq[$k]}
  TIMEFORMAT=$'%R\t%U\t%S'
  { time taskset -c 8 "$p/$f-native.test" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged' -test.benchtime=1x -test.benchmem > "$p/timing/$k-$f.log"; } 2> "$p/timing/$k-$f.cpu"
  grep -q '^PASS$' "$p/timing/$k-$f.log"
done
