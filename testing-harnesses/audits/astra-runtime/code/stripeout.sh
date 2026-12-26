#!/bin/bash
# Signed GETs. Preserve cancellation, raw, non-overlap and ordinary controls.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=8000
case "$2" in
 typical) export SIDE='tiny medium' CASES='exe/0/1/41 exe/0/4/83 bulk/0/4/184';order='both ready base serial serial base ready both';;
 disjoint) export ZEROS3_CHUNK_CACHE_MIB=0 STRIPES=1 CASES='exe/4251/3/173 bulk/1613/4/348';order='base both both base';;
 sampled) export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/76';order='both base base both';;
 preview) export PREVIEW_KIB=96 CASES='exe/0/4/155 bulk/0/4/192';order='base both both base';;
 serial) export ZEROS3_PIPE_WORKERS=1 SIDE='tiny medium' CASES='exe/0/1/37 exe/0/6/70';order='both base base both';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/stripeout.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch SIDE='tiny medium' GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/6/116 exe/4673/3/144'
   order='base both both base';;
 *) exit 2;;
esac
for arm in $order;do
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$2"
 [[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
 PACKED_WRITES=$arm python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
