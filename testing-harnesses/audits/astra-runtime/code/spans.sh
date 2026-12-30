#!/bin/bash
# Inputs are CF, DL, DO, group. Use identical task limits for every
# arm. Compare native admission separately from a saturated worker path.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$4" in
 native) export CASES='exe/0/2/47 exe/0/7/67 bulk/0/4/77';order='CF DO DL A A DL DO CF';;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/6/128 exe/309/6/128';order='A DL CF DO DO CF DL A';;
 queued) export ZEROS3_PIPE_STREAMS=10 CASES='exe/0/10/71';order='DO DL A CF CF A DL DO';;
 sampled) export NOTRACE=1 SAMPLE_RSS=1 FOOTPRINT=1 CASES='exe/0/7/67';order='DL A DO CF CF DO A DL';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/spans.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch CASES='exe/0/5/61 exe/4673/3/71'
  order='DL CF A DO DO A CF DL';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in
  CF|A) bin=$1;;
  DL) bin=$2;;
  DO) bin=$3;;
 esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$4 pipeKiB=1024"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
