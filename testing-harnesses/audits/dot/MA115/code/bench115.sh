#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 scratch-dir allowed-CPU" >&2; exit 2; }
P=$1; CPU=$2
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
vs=(base aa reserve direct batch body prefix icap istream iscratch candidate)
for x in "${vs[@]}"; do mkdir -p "$P/bench/$x"; done
for ((i=0;i<5;i++)); do
 for ((j=0;j<${#vs[@]};j++)); do
  k=$(((i+j)%${#vs[@]}))
  if ((i%2==1)); then k=$(((i+${#vs[@]}-j)%${#vs[@]})); fi
  variant=${vs[k]}; x=$variant; [[ $variant != aa ]] || x=base
  { taskset -c "$CPU" "$P/$x.test" -test.run '^$' -test.bench '^BenchmarkMA115(Sections|Predictor)$' -test.benchtime=50x -test.benchmem
    taskset -c "$CPU" "$P/$x.test" -test.run '^$' -test.bench '^BenchmarkMA115(Context|Signatures)$' -test.benchtime=7x -test.benchmem; } > "$P/bench/$variant/$((i+1)).log"
 done
done
