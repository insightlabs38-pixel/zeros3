#!/usr/bin/env bash
set -euo pipefail
go=$1; bin=$2; out=$3
export GOMAXPROCS=4
for v in base long8; do
 (
  cd "$out"
  "$bin/lr5-$v.test" -test.run '^$' -test.bench '^BenchmarkLR5NativeMatch$/^(dev|holdout)$/^(same-prefix-stress|go.tool.elf)$/^dict-true$' -test.benchtime=1s -test.cpuprofile "$v.cpu" > "$v-profile-bench.txt"
  "$go" tool pprof -top -nodecount=20 "$bin/lr5-$v.test" "$v.cpu" > "$v-profile-top.txt"
  "$go" tool pprof -top -cum -nodecount=20 "$bin/lr5-$v.test" "$v.cpu" > "$v-profile-cum.txt"
 )
done
