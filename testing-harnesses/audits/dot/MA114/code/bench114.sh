#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 scratch-dir allowed-CPU" >&2; exit 2; }
P=$1; CPU=$2
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
vs=(base names layout scratch parse typed body both base-repeat)
for k in "${vs[@]}" ablate; do mkdir -p "$P/bench/$k"; done
for ((i=0; i<5; i++)); do
 for ((j=0; j<${#vs[@]}; j++)); do
   v=${vs[$(((i+j)%${#vs[@]}))]}
   name=${v%-repeat}
   { taskset -c "$CPU" "$P/$name.test" -test.run '^$' -test.bench '^BenchmarkMA114Parser$' -test.benchtime=500x -test.benchmem
     taskset -c "$CPU" "$P/$name.test" -test.run '^$' -test.bench '^BenchmarkMA114Bodies$' -test.benchtime=32x -test.benchmem; } > "$P/bench/$v/$((i+1)).log"
 done
 taskset -c "$CPU" "$P/ablate.test" -test.run '^$' -test.bench '^BenchmarkMA114(Marks|Collect)Ablation$' -test.benchtime=24x -test.benchmem > "$P/bench/ablate/$((i+1)).log"
done
