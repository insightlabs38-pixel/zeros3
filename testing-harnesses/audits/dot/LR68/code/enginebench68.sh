#!/usr/bin/env bash
set -euo pipefail
p=$1
base=$2
core=${LR68_CPU:-8}
export GOMAXPROCS=1 GOGC=100
export TIMEFORMAT=$'%U\t%S\t%R'
mkdir -p "$p/engine-timing"
n=0
for lim in 900MiB 96MiB; do
  for mode in stock stock candidate stock stock candidate candidate stock stock candidate; do
    b="$base"; [[ $mode == candidate ]] && b="$p/engine68.test"
    export GOMEMLIMIT="$lim"
    { time taskset -c "$core" "$b" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchtime=1x -test.benchmem > "$p/engine-timing/$lim-$n-$mode.log"; } 2> "$p/engine-timing/$lim-$n-$mode.cpu"
    (( n+=1 ))
  done
done
