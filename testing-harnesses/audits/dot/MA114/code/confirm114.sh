#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 scratch-dir allowed-CPU" >&2; exit 2; }
P=$1; CPU=$2
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
for v in base base-repeat rowonly preferred; do mkdir -p "$P"/bench-body-final/"$v" "$P"/bench-native/"$v"; done
vs=(base base-repeat rowonly preferred)
for ((i=0; i<5; i++)); do
 for ((j=0; j<${#vs[@]}; j++)); do
  v=${vs[$(((i+j)%${#vs[@]}))]}
  name=${v%-repeat}
  [[ $name == base ]] && name=native-base
  taskset -c "$CPU" "$P/$name.test" -test.run '^$' -test.bench '^BenchmarkMA114Bodies$' -test.benchtime=40x -test.benchmem > "$P/bench-body-final/$v/$((i+1)).log"
  taskset -c "$CPU" "$P/$name.test" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchtime=3x -test.benchmem > "$P/bench-native/$v/$((i+1)).log"
 done
done
