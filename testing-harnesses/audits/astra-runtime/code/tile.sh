#!/bin/bash
# One-key small ranges, overlap and whole re-entry on the same immutable
# response. AS is the 4KiB control. Include CN and AM in held workload.
set -euo pipefail
unset AUTH HISTORY2 HOLD NOTRACE SIDE VERSIONS SAMPLE_RSS FOOTPRINT GOMAXPROCS ZEROS3_XD_PROG_CACHE_MIB
export PERIOD_US=8000 OBSERVE_XD=1 OBSERVE_WIN=1 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=24
case $5 in
 topology) export HOLD=1 GOMAXPROCS=2 CASES='exe/0/2/36 exe/4177/3/128 exe/0/1/20'; order='AS AY AY AS';;
 memory) export HOLD=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/0/6/48 exe/3275/4/112';order='AY AS AS AY';;
 held|small)
   scratch=$(mktemp -d "${TMPDIR:?}/extent.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=16
   if [[ $5 == held ]];then
    export SIDE='tiny medium' CASES='exe/0/1/46 exe/3913/2/254 exe/0/1/36'
    order='CN AS AM AY AY AM AS CN'
   else
    export NOTRACE=1 CASES='exe/0/1/20 exe/4/3/3012 exe/56/3/1902'
    order='AS AY AY AS'
   fi;;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in CN) bin=$1;; AM) bin=$2;; AS) bin=$3;; AY) bin=$4;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$5"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
