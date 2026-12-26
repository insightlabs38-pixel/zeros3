#!/bin/bash
# Same image. Whole then small or overlapping long hits, plus non-grouped controls.
set -euo pipefail
unset AUTH HISTORY2 HOLD NOTRACE SIDE VERSIONS SAMPLE_RSS FOOTPRINT GOMAXPROCS ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB ZEROS3_XD_PROG_CACHE_MIB PRIME_LONG
export PERIOD_US=8000 OBSERVE_XD=1 OBSERVE_WIN=1 ZEROS3_G1_RETIRE_ALL=1
case "$2" in
 overlap) export CASES='exe/0/3/59 exe/2023/2/321 exe/4411/4/252';order='blocks view view blocks';;
 compiler) export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/2/32 exe/4177/3/147 exe/4177/3/229';order='view blocks blocks view';;
 ordinary) unset ZEROS3_G1_RETIRE_ALL;export AUTH=1 HISTORY2=1 CASES='hist4/0/3/297 hist4/56/3/1824 bulk/0/4/202';order='blocks view view blocks';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/borrow.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 GOMAXPROCS=2 NOTRACE=1 CASES='exe/0/1/24 exe/4/3/4542 exe/56/3/12620 exe/3913/2/315'
   order='view blocks blocks view view blocks';;
 *) exit 2;;
esac
for arm in $order;do
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$2"
 [[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
 EXTENT_POLICY=$arm python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
