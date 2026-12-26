#!/bin/bash
# Same binary per arm. Raw bulk cannot release early. A serial reader
# uses the input pool, but never materializes and detaches an entire run.
set -euo pipefail
unset STRIPES PREVIEW_KIB RUN_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=8000 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 typical) export SIDE='tiny medium' CASES='exe/0/1/42 exe/0/4/62 bulk/0/4/198';order='class return base base return class';;
 queued) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/88 bulk/0/10/224';order='return base class class base return';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/78 bulk/0/10/170';order='base class return return class base';;
 serial) export ZEROS3_PIPE_WORKERS=1 CASES='exe/0/1/36 exe/0/6/71 exe/4251/3/141';order='return base base return';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/turnover.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch SIDE='tiny medium' GOMAXPROCS=2 ZEROS3_PIPE_STREAMS=12 ZEROS3_PIPE_WORKERS=2 CASES='exe/0/9/112 exe/4673/3/172'
   order='base return class class return base';;
 *) exit 2;;
esac
for arm in $order;do
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$2"
 [[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
 RUN_POLICY=$arm python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
