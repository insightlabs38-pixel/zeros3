#!/bin/bash
# Compare speculative worker availability, bytes only and AT in one binary. Reconstruction clients request 3611 KiB signed ranges.
# Timestamp from scheduled arrival, report offered and completed counts.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 mixed) export AUTH=1 SIDE='long-hist4 tiny' ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/78 bulk/0/10/156';order='wave stage base base stage wave';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/72';order='base wave stage stage wave base';;
 typical) export SIDE='tiny medium' PERIOD_US=8000 CASES='exe/0/1/31 exe/0/4/55 bulk/0/4/171';order='wave base base wave';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/comp.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 ZEROS3_PIPE_STREAMS=12 ZEROS3_PIPE_WORKERS=2 CASES='exe/0/9/107 exe/4673/3/146'
   order='stage base wave wave base stage';;
 *) exit 2;;
esac
for arm in $order;do
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$2"
 [[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
 OUTPUT_POLICY=$arm python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
