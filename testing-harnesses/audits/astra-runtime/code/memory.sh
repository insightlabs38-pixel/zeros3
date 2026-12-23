#!/bin/bash
# Held capacity after a forced GC and return of idle pages, compared in
# processes separate from timings. Compare D with H on delta-only reads.
set -euo pipefail
unset HOLD NOTRACE PRIME_LONG SIDE ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB
export AUTH=1 HISTORY2=1 OBSERVE_XD=1 FOOTPRINT=1
export CASES='hist2/3473/3/120 hist1/1537/3/128 hist4/0/1/60 hist2/3473/3/120'
for arm in H D D H; do
 case "$arm" in D) bin=$1;; H) bin=$2;; esac
 echo "arm=$arm AUTH=1 HOLD=0 NOTRACE=0 set=space"
 "$bin" -test.run '^TestAstraLab$'
done
