#!/bin/bash
# Whole foreground pipelines vs unchanged CF, caller-driven CF (S)
# and the verified rolling full-output BX2 alternative on BR.
# Use no side traffic in this comparison. Each full-body arm owes
# exactly the same foreground bytes, including the unshared controls.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$4" in
 wide) export GOMAXPROCS=4 CASES='exe/0/1/21 exe/0/2/43 bulk/0/4/65'; order='CF CZ S BX2 BX2 S CZ CF';;
 queued) export ZEROS3_PIPE_STREAMS=10 CASES='exe/0/10/67 exe/5153/4/77'; order='CZ BX2 CF S S CF BX2 CZ';;
 early) export ZEROS3_PIPE_STREAMS=10 PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/6/128 exe/309/6/128'; order='S CF BX2 CZ CZ BX2 CF S';;
 sampled) export NOTRACE=1 SAMPLE_RSS=1 FOOTPRINT=1 ZEROS3_PIPE_STREAMS=10 CASES='exe/0/10/73';order='BX2 S CZ CF CF CZ S BX2';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/momentum.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch GOMAXPROCS=2 ZEROS3_PIPE_STREAMS=7 CASES='exe/4673/3/93 exe/0/7/71'
  order='CZ S BX2 CF CF BX2 S CZ';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 unset ZEROS3_PIPE_WORKERS
 if [[ $4 == held ]];then export ZEROS3_PIPE_WORKERS=2;fi
 case "$arm" in
  CF) bin=$1;;
  CZ) bin=$2;;
  BX2) bin=$3;;
  S) bin=$1; export ZEROS3_PIPE_WORKERS=1;;
 esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
