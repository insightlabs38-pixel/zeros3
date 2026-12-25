#!/bin/bash
set -euo pipefail
unset STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=12000 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 typical) export CASES='exe/0/1/18 exe/0/4/50 exe/0/8/64'; order='off live flight both both flight live off';;
 pressure) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/64' SIDE='tiny medium';order='both flight off live live off flight both';;
 sampled) export FOOTPRINT=1 SAMPLE_RSS=1 NOTRACE=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/8/64';order='live off both flight flight both off live';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/join.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch SIDE='tiny medium' GOMAXPROCS=2 CASES='exe/0/6/88 exe/4673/3/86'
   order='flight off both live live both off flight';;
 *) exit 2;;
esac
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
for arm in $order;do
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$2"
 JOIN=$arm python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
