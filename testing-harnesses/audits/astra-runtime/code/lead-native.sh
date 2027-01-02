#!/bin/bash
# Clean native CF, its duplicate A, inline-first EF and progress-linked EP.
# Balance every position for the full demand and short disconnect comparisons.
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
d=$(mktemp -d "${TMPDIR:?}/workers.XXXXXX")
case "$4" in
 full) export NOTRACE=1 CASES='exe/0/1/49 exe/0/7/65';order='CF EF A EP EF EP CF A EP A EF CF A CF EP EF';;
 disconnect) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/1/103 exe/309/1/103';order='EP A EF CF A CF EP EF CF EF A EP EF EP CF A';;
 disjoint) export STRIPES=1 NOTRACE=1 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/5111/3/91 bulk/4096/2/107';order='CF EP EF A A EF EP CF';;
 sampled) export SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/0/1/37 exe/0/7/73';order='EF EP CF CF EP EF';;
 profile) export NOTRACE=1 CASES='exe/0/1/73';order='A EF CF EP EP CF EF A';;
 held)
    mkdir "$d/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$d/bin/go"
    export NOTRACE=1 GOROOT=$d CASES='exe/0/1/47 exe/4673/3/81'
    order='EP A EF CF CF EF A EP';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 unset ZEROS3_PIPE_WORKERS
 bin=$1
 case $arm in
  EP) bin=$3;;
  EF) bin=$2;;
 esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 if [[ $4 == profile ]];then export PROFILE=$d/cpu$i;fi
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
 if [[ $4 == profile ]];then
   go tool pprof -top -nodecount=12 "$bin" "$PROFILE"
   go tool pprof -top -cum -nodefraction=0 -nodecount=36 -show='zeros3\.|compress/flate' "$bin" "$PROFILE"
   echo "profiled=$i"
 fi
done
