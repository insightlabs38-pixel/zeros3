#!/usr/bin/env bash
set -euo pipefail
p=$1
baseline=$2
core=${MA117_CPU:-8}
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
export TIMEFORMAT=$'%U\t%S\t%R'
mkdir -p "$p/timing"
for r in 0 1 2; do
  taskset -c "$core" "$p/group117.test" -test.run '^$' -test.bench '^BenchmarkMA117Group$' -test.benchmem -test.benchtime=60ms > "$p/timing/group-$r.log"
done
order=(stock stock selected stock stock selected selected stock stock selected)
for i in "${!order[@]}"; do
  v=${order[i]}
  binary="$baseline"
  [[ "$v" == selected ]] && binary="$p/final117.test"
  { time taskset -c "$core" "$binary" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchmem -test.benchtime=1x > "$p/timing/native-$i-$v.log"; } 2> "$p/timing/native-$i-$v.cpu"
done
for r in 0 1 2; do
  variants=(reader filter spans binding)
  for ((i=0;i<${#variants[@]};i++)); do
    j=$(( (i+r)%${#variants[@]} )); v=${variants[j]}
    taskset -c "$core" "$p/$v.test" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchmem -test.benchtime=1x > "$p/timing/ablation-$r-$v.log"
  done
done
