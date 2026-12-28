#!/bin/bash
# BZ on BR, CD native and CG on CD. Same signed lab, separate stores.
# Keep process order mirrored and compare step by ordinal, including
# single first and second GETs. No prefill or time manipulation.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB
export PERIOD_US=40000 OBSERVE_WIN=1 OBSERVE_LONG=1
order='CD BZ CG CG BZ CD'
case "$4" in
 ordinary) export CASES='exe/0/1/1 exe/0/1/1 exe/4537/4/107 exe/0/4/54 bulk/0/4/91';;
 mixed) export AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/9/66 exe/0/9/66 exe/4537/4/75 bulk/0/6/89';order='CG CD BZ BZ CD CG';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 CASES='exe/0/9/62 exe/4537/4/100';order='BZ CG CD CD CG BZ';;
 pressure) export AUTH=1 ZEROS3_WINDOW_CACHE_MIB=8 SIDE='long-hist4 tiny' CASES='bulk/0/4/57 exe/0/4/46 exe/0/4/47+scrub';order='CG CD CD CG';;
 transition)
   # Same ordered range offsets before and after naturally admitting
   # a prefix. The final repetition also observes any pool warmup.
   scratch=$(mktemp -d "${TMPDIR:?}/trans.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 GOMAXPROCS=2
   export CASES='exe/4673/3/77 exe/0/3/26 exe/4673/3/77 exe/4673/3/77'
   order='CD CG BZ BZ CG CD';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/retained.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
   export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=12 GOMAXPROCS=2 CASES='exe/0/3/68 exe/4253/3/117 exe/1543/3/175'
   order='BZ CG CD CD CG BZ';;
 compiler) export HOLD=1 CASES='exe/0/4/33 exe/6127/4/61 exe/0/1/16' SIDE='medium tiny' PERIOD_US=9000;order='CG CD CD CG';;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/4/87 exe/309/4/88';order='CD CG CG CD';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in CD) bin=$1;; BZ) bin=$2;; CG) bin=$3;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
