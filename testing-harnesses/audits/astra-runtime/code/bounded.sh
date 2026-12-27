#!/bin/bash
# Fresh processes preserve isolated peaks. Alternate the leading arm
# between groups. Six whole-object permutations to investigate drift.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
order='BR BV BV BR'
case "$3" in
 queued) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/70' SIDE='tiny medium' PERIOD_US=8000;;
 wider) export GOMAXPROCS=4 CASES='exe/0/4/52 bulk/0/4/148';order='BV BR BR BV';;
 mixed) export AUTH=1 SIDE='long-hist4 tiny' ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/78 bulk/0/10/156';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/72';order='BV BR BR BV';;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_PIPE_STREAMS=8 CASES='exe/0/6/156 exe/309/6/156 bulk/0/6/178 bulk/309/6/178';;
 ordinary) export SIDE='tiny medium' PERIOD_US=8000 CASES='exe/0/1/31 exe/0/4/55 bulk/0/4/171';order='BV BR BR BV';;
 disjoint) export STRIPES=1 ZEROS3_CHUNK_CACHE_MIB=0 GOMAXPROCS=3 ZEROS3_PIPE_WORKERS=2 ZEROS3_PIPE_STREAMS=4 CASES='exe/4251/3/177 exe/5501/3/163';;
 held|whole)
   scratch=$(mktemp -d "${TMPDIR:?}/bounded.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 ZEROS3_PIPE_STREAMS=12 ZEROS3_PIPE_WORKERS=2 CASES='exe/4673/3/146'
   order='BV BR BR BV'
   if [[ $3 == whole ]];then
    export CASES='exe/0/9/87'
    order='BR BV BV BR BV BR BR BV BR BV BV BR'
   fi;;
 *) exit 2;;
esac
if [[ $# == 4 ]];then
 case $3 in
  whole) order='BR BV BX BX BV BR BV BX BR BR BX BV BX BR BV BV BR BX';;
  wider|sampled|held|ordinary) order='BV BX BR BR BX BV';;
  queued|disjoint) order='BX BR BV BV BR BX';;
  *) order='BR BV BX BX BV BR';;
 esac
fi
for arm in $order;do
 bin=$1
 if [[ $arm == BV ]];then bin=$2;elif [[ $arm == BX ]];then bin=$4;fi
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
