#!/bin/bash
# Short cold miss, overlapping ranges, repeated passes and held executable.
set -euo pipefail
unset AUTH HISTORY2 HOLD NOTRACE SIDE VERSIONS SAMPLE_RSS FOOTPRINT GOMAXPROCS ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB
export PERIOD_US=8000 OBSERVE_XD=1 OBSERVE_WIN=1 ZEROS3_G1_RETIRE_ALL=1
case $3 in
 scan) export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/4177/3/155 exe/4177/3/157 exe/0/2/28';order='AP AZ AZ AP';;
 sampled) export HOLD=1 SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 ZEROS3_WINDOW_CACHE_MIB=12 CASES='exe/2195/4/168';order='AZ AP AP AZ';;
 native) unset ZEROS3_G1_RETIRE_ALL;export HISTORY2=1 AUTH=1 CASES='hist3/3457/3/310 bulk/0/4/224';order='AP AZ AZ AP';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/gather.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 SIDE='tiny medium' CASES='exe/3913/2/352 exe/0/1/42'
   order='AZ AP AP AZ';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in AP) bin=$1;; AZ) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
