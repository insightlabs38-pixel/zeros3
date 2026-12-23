#!/bin/bash
# Run groups independently so a stopped series need never repeat successful cells.
set -euo pipefail
a=$1 b=$2
unset AUTH PRIME_LONG OBSERVE_LONG HISTORY2 ZEROS3_WINDOW_CACHE_MIB ZEROS3_G1_RETIRE_ALL HOLD NOTRACE
export CASES='hist4/0/1/96 hist3/0/3/144 hist2/1024/2/96'
case "$3" in
 miss) export AUTH=1 ZEROS3_WINDOW_CACHE_MIB=0 ;;
 natural) export AUTH=1 OBSERVE_LONG=1 ;;
 primed) export AUTH=1 OBSERVE_LONG=1 PRIME_LONG=1 CASES="hist4/0/1/96 hist3/0/3/144" ;;
 hold) export AUTH=1 HISTORY2=1 OBSERVE_LONG=1 NOTRACE=1 CASES='hist4/0/1/64 hist3/0/4/96 hist1/1537/3/72' ;;
 holdMiss) export AUTH=1 HISTORY2=1 ZEROS3_WINDOW_CACHE_MIB=0 NOTRACE=1 CASES='hist4/0/1/64 hist3/0/4/96 hist1/1537/3/72' ;;
 retired) export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_LONG=1 CASES='bulk/0/1/32 medium/0/4/64 exe/0/2/24' ;;
 raw) export OBSERVE_LONG=1 CASES='bulk/0/1/64 exe/0/1/48 medium/0/4/128' ;;
 *) exit 2 ;;
esac
for arm in ${ORDER:-D E E D}; do
 case "$arm" in D) bin=$a ;; E) bin=$b ;; *) exit 2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} PRIME_LONG=${PRIME_LONG:-0} set=$3"
 "$bin" -test.run '^TestAstraLab$'
done
