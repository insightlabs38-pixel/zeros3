#!/bin/bash
# CF vs DS. Keep forced serial S and a second run A of the CF binary.
# Separate natural peaks, cold-start clients, nonoverlap and CPU profiles.
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
d=$(mktemp -d "${TMPDIR:?}/workers.XXXXXX")
case "$3" in
 disjoint) export STRIPES=1 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/5111/3/91 bulk/4096/2/107';order='CF S DS A A DS S CF';;
 sampled) export SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/0/7/73';order='DS S CF CF S DS';;
 profile) export NOTRACE=1 CASES='exe/0/2/71';order='A DS CF S S CF DS A';;
 held)
    mkdir "$d/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$d/bin/go"
    export GOROOT=$d CASES='exe/0/5/67 exe/4673/3/81'
    order='S A DS CF CF DS A S';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 unset ZEROS3_PIPE_WORKERS
 bin=$1
 case $arm in
  S) export ZEROS3_PIPE_WORKERS=1;;
  DS) bin=$2;;
 esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 if [[ $3 == profile ]];then export PROFILE=$d/cpu$i;fi
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
 if [[ $3 == profile ]];then
   go tool pprof -top -nodecount=12 "$bin" "$PROFILE"
   go tool pprof -top -cum -nodefraction=0 -nodecount=36 -show='zeros3\.|compress/flate' "$bin" "$PROFILE"
   echo "profiled=$i"
 fi
done
