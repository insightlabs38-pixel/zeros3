#!/bin/bash
# BR, BV, CB and CC overlay builds. Each process owns a complete store and HTTP clients.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
order='BR BV CB CC CC CB BV BR'
case "$5" in
 solo) export SIDE='tiny medium' PERIOD_US=8000 CASES='exe/0/1/33';order='BR BV CC CB BV CB BR CC CB CC BV BR CC BR CB BV';;
 ordinary) export SIDE='tiny medium' PERIOD_US=8000 CASES='exe/0/4/50 bulk/0/4/102';;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/1/140 exe/0/6/121';order='CC BR BV CB CB BV BR CC';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 CASES='exe/0/1/43';order='BV CC CB BR BR CB CC BV';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/tandem.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2 CASES='exe/4673/1/67 exe/0/1/38';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in BR) bin=$1;; BV) bin=$2;; CB) bin=$3;; CC) bin=$4;;esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$5"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
