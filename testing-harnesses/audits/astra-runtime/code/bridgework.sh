#!/bin/bash
# Worker + caller sharing needs a serial owner. Default admission and
# oversubscribed readers, explicit single-worker (S), exact CF repeat (A).
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$3" in
 native) export CASES='exe/0/2/35 exe/0/7/61 bulk/0/4/77';order='CF DQ S A A S DQ CF';;
 held)
    root=$(mktemp -d "${TMPDIR:?}/cross.XXXXXX")
    mkdir "$root/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$root/bin/go"
    export GOROOT=$root CASES='exe/0/5/71 exe/4673/3/89'
    order='S A CF DQ DQ CF A S';;
 sampled) export SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/0/7/73';order='DQ S CF CF S DQ';;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/6/128 exe/309/6/128';order='CF S DQ DQ S CF';;
 *) exit 2;;
esac
# With a fourth executable compare independent DR against the same
# controls. Mirror positions, include A on the main and held groups.
if [[ -n ${4:-} ]];then
 case "$3" in
 native) order='CF DQ S DR A A DR S DQ CF';;
 held) order='DR A CF DQ S S DQ CF A DR';;
 sampled) order='DQ S DR CF CF DR S DQ';;
 early) order='CF DR S DQ DQ S DR CF';;
 esac
fi
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 unset ZEROS3_PIPE_WORKERS
 bin=$1
 case $arm in
  S) export ZEROS3_PIPE_WORKERS=1;;
  DQ) bin=$2;;
  DR) bin=$4;;
 esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
