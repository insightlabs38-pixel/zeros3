#!/bin/bash
# Hold layout and lab fixed. In stress and sampled groups enough local
# readers can exhaust spare output. Raw runs remain negative controls.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=8000
case "$3" in
 ordinary) export CASES='exe/0/1/28 exe/0/4/48 bulk/0/4/150';order='BC AP AP BC';;
 stress) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/70 bulk/0/10/175' SIDE='tiny medium';order='AP BC BC AP';;
 serial) export ZEROS3_PIPE_WORKERS=1 CASES='exe/0/4/48';order='BC AP AP BC';;
 sampled) export FOOTPRINT=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/72';order='BC AP AP BC';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/stage.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch SIDE='tiny medium' GOMAXPROCS=2 ZEROS3_PIPE_STREAMS=12 ZEROS3_PIPE_WORKERS=2 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/9/90 exe/4673/3/99'
   order='AP BC BC AP';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in AP) bin=$1;; BC) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
