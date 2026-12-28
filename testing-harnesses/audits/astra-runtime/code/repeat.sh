#!/bin/bash
# BR from bounded-build.sh, BZ from repeat-build.sh. All full reads use
# the ordinary cache settings unless the group explicitly sets a budget.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE
export PERIOD_US=40000 OBSERVE_WIN=1 OBSERVE_LONG=1
order='BR BZ BZ BR'
case "$3" in
 ordinary) export CASES='exe/0/1/1 exe/0/1/1 exe/0/1/30 exe/0/4/54 bulk/0/4/113 exe/4537/4/107';;
 mixed) export AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/9/66 bulk/0/6/89';order='BZ BR BR BZ';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 CASES='exe/0/9/62';;
 pressure) export AUTH=1 ZEROS3_WINDOW_CACHE_MIB=8 SIDE='long-hist4 tiny' CASES='bulk/0/4/57 exe/0/4/46 exe/0/4/47+scrub';order='BZ BR BR BZ';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/repeat.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 GOMAXPROCS=2 CASES='exe/0/1/1 exe/0/1/1 exe/0/3/68 exe/4673/3/77'
   order='BZ BR BR BZ';;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/4/87 exe/309/4/88';;
 *) exit 2;;
esac
# Optional CD on BR, same HTTP lab with serial counter names. Distinguish
# simultaneous demand from retention under native cache settings.
if [[ $# == 4 ]];then
 case "$3" in
  ordinary) order='BR CD BZ BZ CD BR';;
  mixed) order='BZ BR CD CD BR BZ';;
  sampled) order='CD BZ BR BR BZ CD';;
 esac
fi
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == BZ ]];then bin=$2;elif [[ $arm == CD ]];then bin=$4;fi
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
