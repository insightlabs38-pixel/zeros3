#!/bin/bash
# CF and CK, exercise mixed serial and pipeline bursts at identical worker limits.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
order='CF CK CK CF'
case "$3" in
 ordinary) export SIDE='medium tiny' PERIOD_US=8000 CASES='exe/0/1/24 exe/0/4/64 bulk/0/4/100';;
 wave) export ZEROS3_PIPE_STREAMS=3 CASES="exe/0/7/7 exe/0/7/7 exe/0/7/7 exe/0/7/7 exe/0/7/7 exe/0/7/7";order="CK CF CF CK";;
 queued) export ZEROS3_PIPE_STREAMS=4 AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/10/73 bulk/0/6/89';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=4 CASES='exe/0/10/73';order='CK CF CF CK';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/drain.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2 ZEROS3_PIPE_STREAMS=2 CASES='exe/4673/3/118 exe/0/7/71'
   order='CK CF CF CK';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == CK ]];then bin=$2;fi
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
