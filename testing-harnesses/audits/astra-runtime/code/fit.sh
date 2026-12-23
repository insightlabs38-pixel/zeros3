#!/bin/bash
# D2, E and F share the same overlay and exact byte oracle.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB OBSERVE_LONG
export OBSERVE_LONG=1
case "$4" in
 ranges|rangesMiss)
  export HISTORY2=1 AUTH=1 NOTRACE=1
  export CASES='hist1/1537/3/210 hist3/2093/1/128 hist4/2870/4/160 hist4/0/1/96 hist3/0/4/96'
  order='D E F F E D E D F'
  if [[ $4 == rangesMiss ]]; then
   unset OBSERVE_LONG
   export ZEROS3_WINDOW_CACHE_MIB=0
   order='F D E E D F'
  fi ;;
 retired)
  export ZEROS3_G1_RETIRE_ALL=1 CASES='bulk/1537/3/96 bulk/0/1/32 exe/3111/2/48'
  order='F D D F' ;;
 natural|primed)
  export AUTH=1 CASES='hist4/0/1/96 hist3/0/3/144'
  order='D F F D'
  if [[ $4 == primed ]]; then export PRIME_LONG=1; order='F D D F'; fi ;;
 *) exit 2 ;;
esac
for arm in $order; do
 case "$arm" in D) bin=$1;; E) bin=$2;; F) bin=$3;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} PRIME_LONG=${PRIME_LONG:-0} set=$4"
 "$bin" -test.run '^TestAstraLab$'
done
