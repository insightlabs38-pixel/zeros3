#!/bin/bash
# Same CF lab and workload, with two extra counters on CL. On the
# native three-P host the default stream limit of one excludes demand
# sharing among pipeline readers. Use wide and queued as positive controls.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
order='CF CL CL CF'
case "$3" in
 ordinary) export SIDE='medium tiny' PERIOD_US=8000 CASES='exe/0/1/29 exe/0/4/64 bulk/0/4/100';;
 wide) export GOMAXPROCS=4 SIDE='medium tiny' PERIOD_US=8000 CASES='exe/0/2/54 exe/0/4/64 bulk/0/4/100';order='CL CF CF CL';;
 queued) export ZEROS3_PIPE_STREAMS=10 AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/10/73 bulk/0/6/89';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=10 CASES='exe/0/10/73';order='CL CF CF CL';;
 early) export ZEROS3_PIPE_STREAMS=10 PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/6/128 exe/309/6/128';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/reassess.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2 ZEROS3_PIPE_STREAMS=7 CASES='exe/4673/3/118 exe/0/7/71'
   order='CL CF CF CL';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == CL ]];then bin=$2;fi
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
