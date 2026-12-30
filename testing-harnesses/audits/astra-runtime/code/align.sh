#!/bin/bash
# DL and CF use native pipeline admission. S runs CF with one worker.
# DL4 changes only the pipeline run ceiling (test switch, not a default).
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$3" in
 native) export CASES='exe/0/2/47 exe/0/7/67 bulk/0/4/77'; order='CF DL S DL4 DL4 S DL CF';;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/6/128 exe/309/6/128';order='S DL4 DL CF CF DL DL4 S';;
 sampled) export NOTRACE=1 SAMPLE_RSS=1 FOOTPRINT=1 CASES='exe/0/7/67';order='DL4 S CF DL DL CF S DL4';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/align.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch CASES='exe/0/5/61 exe/4673/3/71'
  order='DL CF DL4 S S DL4 CF DL';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 unset ZEROS3_PIPE_WORKERS ZEROS3_PIPE_RUN_KIB
 case "$arm" in
  CF) bin=$1;;
  DL) bin=$2;;
  DL4) bin=$2;export ZEROS3_PIPE_RUN_KIB=4096;;
  S) bin=$1;export ZEROS3_PIPE_WORKERS=1;;
 esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3 pipeKiB=${ZEROS3_PIPE_RUN_KIB:-1024}"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
