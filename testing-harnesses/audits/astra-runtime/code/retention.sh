#!/bin/bash
# J with a permanently resident bank, K with reader-owned strong references.
set -euo pipefail
unset SIDE HOLD AUTH NOTRACE HISTORY2 FOOTPRINT PRIME_LONG OBSERVE_XD ZEROS3_WINDOW_CACHE_MIB ZEROS3_G1_RETIRE_ALL
export AUTH=1 HISTORY2=1
case "$3" in
 space) export FOOTPRINT=1 OBSERVE_XD=1 CASES='hist2/3473/3/120 hist1/1537/3/128 hist4/0/1/60 hist2/3473/3/120'
  order='J K K J' ;;
 normal) export NOTRACE=1 CASES='hist1/1537/3/240 hist3/2093/1/176 hist2/3473/3/228 hist4/0/1/112'
  order='K J J K J K' ;;
 hold) unset HISTORY2
  export CASES='hist4/1931/2/224 hist1/2591/4/176 hist3/0/3/144'
  order='J K K J' ;;
 *) exit 2 ;;
esac
for arm in $order; do
 case "$arm" in J) bin=$1;; K) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=1 set=$3"
 "$bin" -test.run '^TestAstraLab$'
done
