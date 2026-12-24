#!/bin/bash
# Force misses in the span cache. The control and trial can then differ
# only in long reconstruction in the affected range.
set -euo pipefail
unset AUTH HISTORY2 HOLD FOOTPRINT PRIME_LONG ZEROS3_XD_PROG_CACHE_MIB VERSIONS SIDE ZEROS3_CHUNK_CACHE_MIB
export ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 NOTRACE=1 OBSERVE_XD=1 OBSERVE_WIN=1
case "$3" in
 warm) order='N Q Q N'; export CASES='bulk/1537/3/128 bulk/3467/1/176 bulk/0/2/88 exe/3111/2/72' ;;
 bypass) order='Q N N Q'; export ZEROS3_CHUNK_CACHE_MIB=0 CASES='bulk/1537/3/128 bulk/3467/1/176 bulk/0/2/88' ;;
 footprint) order='N Q Q N'; export FOOTPRINT=1 CASES='bulk/3467/1/40 bulk/0/2/40' ;;
 held) order='Q N N Q'; export HOLD=1 CASES='exe/6145/2/64 exe/0/1/32' ;;
 *) exit 2 ;;
esac
for arm in $order; do
 case "$arm" in N) bin=$1;; Q) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=1 AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 "$bin" -test.run '^TestAstraLab$'
done
