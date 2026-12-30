#!/bin/bash
# On BR builds of BR (bounded-build.sh) and CD (serial-native-build.sh).
# CASES use independent local HTTP clients and exact signed reads.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
order='BR CD CD BR'
case "$3" in
 serial) export ZEROS3_PIPE_WORKERS=1 CASES='exe/0/1/21 exe/0/6/60 bulk/0/6/100';;
 default) export SIDE='tiny medium' PERIOD_US=8000 CASES='exe/0/4/64 bulk/0/4/100';order='CD BR BR CD';;
 mixed) export ZEROS3_PIPE_STREAMS=1 AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/10/73';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=1 CASES='exe/0/10/73';order='CD BR BR CD';;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_PIPE_WORKERS=1 CASES='exe/0/6/128 exe/309/6/128';;
 disjoint) export STRIPES=1 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_PIPE_WORKERS=1 CASES='exe/4251/3/121 exe/5501/3/123';order='CD BR BR CD';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/pages.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 CASES='exe/4673/3/118 exe/0/7/71'
   order='CD BR BR CD';;
 *) exit 2;;
esac
# CE changes only the page release policy. Keep the same cell order.
case ${4:-CD} in
 CD) control=BR;trial=CD;;
 CE) control=CD;trial=CE;;
 CY) control=CF;trial=CY;;
 DA) control=CF;trial=DA;;
 DK) control=CF;trial=DK;;
 DM) control=CF;trial=DM;;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == CD ]];then bin=$2;arm=$trial;else arm=$control;fi
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
