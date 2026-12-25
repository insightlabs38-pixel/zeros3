#!/bin/bash
# Verify discrimination on the combined source. Include duplicate
# controls and a separate window-cache-off held compiler.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB GOMAXPROCS ZEROS3_WINDOW_CACHE_MIB
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000
case "$3" in
 compiler) export HOLD=1 ZEROS3_WINDOW_CACHE_MIB=0 GOMAXPROCS=2 CASES='exe/3833/3/192 exe/0/2/42';order='AP AT AT AP';;
 memory) export HOLD=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/0/6/56';order='AT AP AP AT';;
 inactive) unset ZEROS3_G1_RETIRE_ALL;export GOMAXPROCS=2 HISTORY2=1 AUTH=1 CASES='bulk/0/3/284 hist3/3457/3/306';order='AT AP AX TX TX AX AP AT';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/attach.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/asm" "$scratch/bin/go"
  export GOROOT=$scratch SIDE='tiny medium' ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/3/132 exe/2173/2/192'
  order='AP AT AT AP';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in AP|AX) bin=$1;; AT|TX) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
