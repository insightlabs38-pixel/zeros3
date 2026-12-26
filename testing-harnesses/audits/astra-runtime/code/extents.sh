#!/bin/bash
# On native AT. First whole series populates eligible fragments,
# signed ranges and whole re-entry share one cache. Include repeat
# controls on the primary candidate. Fixed shared-host CPU quota.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB GOMAXPROCS ZEROS3_WINDOW_CACHE_MIB
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000
case "$3" in
 typical) export SIDE='tiny medium' CASES='exe/0/3/75 exe/2023/2/278 exe/0/1/28';order='AT BI BI AT';;
 compiler) export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/2/38 exe/4177/3/137 exe/0/1/27';order='BI AT AT BI';;
 sampled) export HOLD=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/6/44 exe/3275/4/86';order='AT BI BI AT';;
 ordinary) unset ZEROS3_G1_RETIRE_ALL;export HISTORY2=1 AUTH=1 CASES='hist4/0/3/372 bulk/0/4/244';order='BI AT AT BI';;
 held|short)
   scratch=$(mktemp -d "${TMPDIR:?}/extents.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 GOMAXPROCS=2
   if [[ $3 == held ]];then
    export SIDE='tiny medium' CASES='exe/0/1/46 exe/3913/2/254 exe/0/1/36'
    order='AT BI BI AT'
   else
    export NOTRACE=1 CASES='exe/0/1/24 exe/4/3/4542 exe/56/3/2616'
    order='BI AT AT BI'
   fi;;
 *) exit 2;;
esac
for arm in $order; do
 case $arm in AT) bin=$1;; BI) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
