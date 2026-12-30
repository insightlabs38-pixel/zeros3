#!/bin/bash
# A is the same CF binary. Mirror the order, comparing two runs per
# label and varying which control is adjacent. No side traffic.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$3" in
 raw) export CASES='bulk/0/4/33 bulk/0/4/133 bulk/0/1/71';order='CF DM A A DM CF';;
 striped) export STRIPES=1 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_PIPE_WORKERS=1 CASES='bulk/1477/4/147 bulk/1477/4/149 bulk/3139/2/121';order='DM CF A A CF DM';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == DM ]];then bin=$2;fi
 echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
