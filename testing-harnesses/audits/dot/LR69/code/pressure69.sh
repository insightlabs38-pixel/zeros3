#!/usr/bin/env bash
set -euo pipefail
r=$1
base=$2
core=${LR69_CPU:-8}
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=64MiB
mkdir -p "$r/timing"
order=(base schema schema base base schema schema base)
for i in "${!order[@]}"; do
  v=${order[i]}
  b="$r/schema.test"
  [[ "$v" == base ]] && b="$base"
  taskset -c "$core" "$b" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$/^decode$' -test.benchmem -test.benchtime=350ms > "$r/timing/pressure-$i-$v.log"
done
