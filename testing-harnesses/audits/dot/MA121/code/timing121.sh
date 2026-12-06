#!/usr/bin/env bash
set -euo pipefail
p="$d/ma121/tmp"; source "$p/code/inputs121.sh"
export MA100_MANAGED="$MA121_BENCH" GOMAXPROCS=1 GOGC=100
m="$p/count_scratch-native.test"; old="$d/ma119/tmp/prefix+hybrid+tail-native.test"
n="$p/timing"; mkdir -p "$n"
for _ in $(seq 1 480); do
 [ -s "$p/logs/standalone.log" ] || {
   [ -x "$p/standalone" ] && [ -s "$p/logs/bench-2-count_scratch_mark.log" ] && grep -q '^PASS$' "$p/logs/bench-2-count_scratch_mark.log" &&
   grep -q '^PASS$' "$p/logs/count_scratch-race.log" && [ -s "$p/logs/count_scratch-new.tsv" ] && break
 }
 sleep 1
done
[[ -x "$m" && -x "$old" ]]
seq=(rebased selected selected rebased rebased rebased selected rebased rebased selected)
for k in "${!seq[@]}"; do
  v=${seq[$k]}; f=$m; [[ "$v" != rebased ]] || f=$old
  TIMEFORMAT=$'%R\t%U\t%S'
  { time taskset -c 8 "$f" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged' -test.benchtime=1x -test.benchmem > "$n/$k-$v.log"; } 2> "$n/$k-$v.cpu"
  grep -q '^PASS$' "$n/$k-$v.log"
done
python "$p/code/whole121.py" "$n" cpu > "$p/logs/whole-cpu.tsv"
python "$p/code/whole121.py" "$n" native > "$p/logs/whole-native.tsv"
