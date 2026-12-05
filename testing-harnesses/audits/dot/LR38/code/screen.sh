#!/usr/bin/env bash
set -euo pipefail
bin=$1; fixtures=$2; work=$3; family=$4; cores=$5
sizes="65536 1024 2048 4096 8192 16384"
if [ "$#" -gt 5 ];then sizes=$6;fi
for k in $sizes; do
    LR38_FIXTURES="$fixtures" LR38_FAMILY="$family" LR38_BLOCK_KIB=$k TMPDIR="$work" GOMAXPROCS=3 \
      python3 code/rss.py "raw/screen-$family-$k.rss" taskset -c "$cores" "$bin" -test.v -test.run '^TestLR38WarmBlock$' >"raw/screen-$family-$k.txt"
done
