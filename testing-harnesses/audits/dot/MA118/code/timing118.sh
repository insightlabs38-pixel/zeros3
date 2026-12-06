#!/usr/bin/env bash
set -euo pipefail
p=$1
base=$2
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
export TIMEFORMAT=$'%U\t%S\t%R'
cpu=${MA118_CPU:-8}
mkdir -p "$p/timing"
order=(stock stock combo stock stock combo combo stock stock combo)
for i in "${!order[@]}"; do
  v=${order[i]}; b="$base"; [[ "$v" == combo ]] && b="$p/combo.test"
  { time taskset -c "$cpu" "$b" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchmem -test.benchtime=1x > "$p/timing/native-$i-$v.log"; } 2> "$p/timing/native-$i-$v.cpu"
done
for round in 0 1 2; do
  v=(count prep short short64 bucket)
  for i in "${!v[@]}"; do
    j=$(( (i+round*2)%${#v[@]} )); m=${v[j]}
    taskset -c "$cpu" "$p/$m.test" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchmem -test.benchtime=1x > "$p/timing/ablation-$round-$m.log"
  done
done
