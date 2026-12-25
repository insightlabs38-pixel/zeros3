#!/bin/bash
# Client close, actual completed full GET, and matching range use the same
# signed handler and pack. Wait for every HTTP handler on disconnect rows.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS DISCONNECT_EVERY
export PERIOD_US=8000
case "$3" in
 preview) export ZEROS3_CHUNK_CACHE_MIB=0 PREVIEW_KIB=96 ZEROS3_PIPE_STREAMS=8 CASES='exe/0/6/132 exe/96/6/132 bulk/0/6/168 bulk/96/6/168';order='AP BB BB AP';;
 ordinary) export PREVIEW_KIB=96 CASES='exe/0/4/144 bulk/0/4/192';order='BB AP AP BB';;
 mix) export PREVIEW_KIB=192 DISCONNECT_EVERY=3 CASES='exe/0/4/96 bulk/0/4/156';order='AP BB BB AP';;
 complete) export CASES='exe/0/1/24 bulk/0/4/180';order='BB AP AP BB';;
 sampled) export FOOTPRINT=1 SAMPLE_RSS=1 NOTRACE=1 PREVIEW_KIB=96 ZEROS3_PIPE_STREAMS=8 CASES='exe/0/6/124 bulk/0/6/132';order='AP BB BB AP';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/ramp.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch PREVIEW_KIB=309 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/5/188 exe/309/5/188'
   order='BB AP AP BB';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in AP) bin=$1;; BB) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
