#!/usr/bin/env bash
# Interleaved A/A and A/B native codec, fixed repetitions & pinned worker.
set -euo pipefail
p=$1; old=$2; a=$3; new=$4
for _ in $(seq 1 210); do
 if grep -q '^PASS$' "$p/logs/selected-root.log" 2>/dev/null && grep -q '^width+layout' "$p/logs/native-matrix.tsv" 2>/dev/null && grep -q '^PASS$' "$p/logs/final-race.log" 2>/dev/null && grep -q '^PASS$' "$p/logs/wire-selected.log" 2>/dev/null; then break; fi
 sleep 1
done
grep -q '^PASS$' "$p/logs/selected-root.log"
grep -q '^width+layout' "$p/logs/native-matrix.tsv"
grep -q '^PASS$' "$p/logs/final-race.log"
grep -q '^PASS$' "$p/logs/wire-selected.log"
export MA100_MANAGED="$a/holdout/Microsoft.CodeAnalysis.Common-4.14.0.dll:$a/original/Newtonsoft.Json-13.0.4.dll:$new/System.Linq-R2R-10.0.4.dll"
export GOMAXPROCS=1 GOGC=100
dest="$p/${5:-timing}"; mkdir -p "$dest"
seq=(rebased selected selected rebased rebased rebased selected rebased rebased selected)
for k in "${!seq[@]}"; do
  n=${seq[$k]}
  f="$p/flat+width+packed-native.test"; [[ "$n" != rebased ]] || f="$old"
  TIMEFORMAT=$'%R\t%U\t%S'
  { time taskset -c 8 "$f" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged' -test.benchtime=1x -test.benchmem > "$dest/$k-$n.log"; } 2> "$dest/$k-$n.cpu"
  grep -q '^PASS$' "$dest/$k-$n.log"
done
python "$p/code/whole120.py" "$dest" cpu > "$p/logs/${5:-timing}-cpu.tsv"
python "$p/code/whole120.py" "$dest" native > "$p/logs/${5:-timing}-native.tsv"
