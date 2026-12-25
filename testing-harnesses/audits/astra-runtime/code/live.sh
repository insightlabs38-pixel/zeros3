#!/bin/bash
# Compare local active windows with the same AP control as the fanout
# experiment. The first timed row starts after pack construction.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=8000
case "$3" in
 streams) export CASES='exe/0/1/17 exe/0/4/48 bulk/0/6/148'; order='AP BA BA AP';;
 serial) export ZEROS3_PIPE_WORKERS=1 SIDE='tiny medium' CASES='exe/0/6/60';order='BA AP AP BA';;
 queued) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/70' SIDE='tiny medium';order='AP BA BA AP';;
 disjoint) export ZEROS3_CHUNK_CACHE_MIB=0 STRIPES=1 CASES='exe/4251/3/117 bulk/1613/4/294';order='BA AP AP BA';;
 sampled) export FOOTPRINT=1 SAMPLE_RSS=1 NOTRACE=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/8/64';order='BA AP AP BA';;
 held)
   export ZEROS3_WINDOW_CACHE_MIB=0
   scratch=$(mktemp -d "${TMPDIR:?}/live.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch SIDE='tiny medium' GOMAXPROCS=2 CASES='exe/0/6/72 exe/4673/3/104'
   order='AP BA BA AP';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in AP) bin=$1;; BA) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
