#!/bin/bash
# Inputs are CF, DM, DN, group. Use identical task limits for every
# arm. Compare native admission separately from a saturated worker path.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$4" in
 native) export CASES='bulk/0/4/133 exe/0/1/23 exe/0/4/61 bulk/0/4/133';order='CF DN DM DM DN CF';;
 queued) export ZEROS3_PIPE_STREAMS=10 CASES='exe/5153/4/63 exe/0/10/59 exe/5153/4/63';order='DN DM CF CF DM DN';;
 sampled) export NOTRACE=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=10 CASES='exe/5153/4/77 exe/0/10/67 exe/5153/4/77 exe/5153/4/77';order='DM CF DN DN CF DM';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/turninput.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch CASES='exe/0/5/61 exe/4673/3/83' ZEROS3_PIPE_STREAMS=5 GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2
  order='DM CF DN DN CF DM';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in
  CF) bin=$1;;
  DM) bin=$2;;
  DN) bin=$3;;
 esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
