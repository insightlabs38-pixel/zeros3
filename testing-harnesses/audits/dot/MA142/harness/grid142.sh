#!/usr/bin/env bash
set -euo pipefail
bin=$1
export GOMAXPROCS=2
for round in 1 2 3 4; do
 if ((round%2==0)); then modes='handle open'; else modes='open handle'; fi
 for shape in one grouped alternating cold-grouped; do
  for width in 64 4096 65536; do
   for trace in 0 1; do
    for v in $modes; do
      printf 'PAIR142 %s %s %s %s %s\n' "$round" "$v" "$shape" "$width" "$trace"
      ZS_MA142_SHAPE=$shape ZS_MA142_WIDTH=$width ZS_MA142_TRACE=$trace ZS_MA142_MODE=$v "$bin" -test.run '^TestMA142PackProof$' -test.timeout=30s
    done
   done
  done
 done
done
