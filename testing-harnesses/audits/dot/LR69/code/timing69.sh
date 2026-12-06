#!/usr/bin/env bash
set -euo pipefail
r=$1
base=$2
core=${LR69_CPU:-8}
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
export TIMEFORMAT=$'%U\t%S\t%R'
mkdir -p "$r/timing"
order=(base base schema phase boundary base phase boundary schema base boundary schema phase)
for n in "${!order[@]}"; do
  v=${order[n]}
  b="$r/$v.test"
  [[ "$v" == base ]] && b="$base"
  { time taskset -c "$core" "$b" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$/^decode$' -test.benchmem -test.benchtime=1x > "$r/timing/native-$n-$v.log"; } 2> "$r/timing/native-$n-$v.cpu"
done
for v in base boundary phase schema; do
  LR69_GC_EACH=1 taskset -c "$core" "$r/live-$v.test" -test.v -test.run '^TestLR69PhysicalLife$' > "$r/timing/heap-$v.log"
done
