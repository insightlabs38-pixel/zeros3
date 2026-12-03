#!/bin/bash
# (copied unchanged from F15 code/cold_rebalance.sh; run with the F16 pin binary)
# F15 cold store: copy a lane store, request the cold tier for every root class by policy and let the
# production `tier rebalance` rewrite (LZRC records, pack dictionary) - the path DF23 uses for cold moves.
# Reports allocation (st_blocks*512) without the disposable plan-cache, then the stats decomposition.
set -e
src=$1; dst=$2; Z=${Z:?set Z to the engine binary}
rm -rf $dst; cp -a $src $dst; rm -f $dst/LOCK $dst/.b6-*; rm -rf $dst/plan-cache
$Z tier init -store $dst -tier cold >/dev/null
for sc in current history; do $Z tier policy set -store $dst -scope $sc -tier cold >/dev/null; done
t0=$(date +%s.%N)
$Z tier rebalance -store $dst -apply >/dev/null
t1=$(date +%s.%N)
rm -f $dst/LOCK
$Z verify -store $dst >/dev/null 2>&1 && v=ok || v=FAIL
rm -f $dst/LOCK
a=$(find $dst -type f -printf '%b\n' | awk '{s+=$1*512} END{print s}')
$Z stats -store $dst -json > $dst.stats.json 2>/dev/null || true
rm -f $dst/LOCK
echo "$src cold_alloc=$a verify=$v rebalance_s=$(echo "$t1 - $t0" | bc)"
