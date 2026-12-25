#!/bin/bash
# Same store and signed exact client. Total process counters include
# packing. Timed rows start after reload and server setup.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=8000
case "$3" in
 disjoint) export ZEROS3_CHUNK_CACHE_MIB=0 STRIPES=1 CASES='exe/3027/4/176 bulk/1613/4/396';order='AP AU AU AP';;
 preview) export ZEROS3_CHUNK_CACHE_MIB=0 PREVIEW_KIB=96 ZEROS3_PIPE_STREAMS=8 CASES='exe/0/6/220 exe/96/6/220 bulk/0/6/260 bulk/96/6/260';order='AU AP AP AU';;
 streams) export CASES='exe/0/1/19 exe/0/4/48 exe/3287/4/96 bulk/0/6/148';order='AP AU AU AP';;
 serial) export ZEROS3_PIPE_WORKERS=1 SIDE='tiny medium' CASES='exe/0/4/48 exe/0/8/64';order='AU AP AP AU';;
 queued) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/8/64 exe/0/12/72' SIDE='tiny medium';order='AP AU AU AP';;
 sampled) export FOOTPRINT=1 SAMPLE_RSS=1 NOTRACE=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/8/64';order='AU AP AP AU';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/fan.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch SIDE='tiny medium' GOMAXPROCS=2 CASES='exe/0/6/84 exe/3871/5/112'
   order='AU AP AP AU';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in AP) bin=$1;; AU) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
