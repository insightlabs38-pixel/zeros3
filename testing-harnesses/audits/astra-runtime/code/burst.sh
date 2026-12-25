#!/bin/bash
# No change to existing program admission. Exercise overlap and
# independently offset ranges where a donation should be uncommon.
set -euo pipefail
unset AUTH HISTORY2 HOLD NOTRACE SIDE VERSIONS SAMPLE_RSS FOOTPRINT GOMAXPROCS ZEROS3_XD_PROG_CACHE_MIB ZEROS3_WINDOW_CACHE_MIB
export PERIOD_US=8000 OBSERVE_XD=1 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0
case $3 in
 reads) export HOLD=1 CASES='exe/0/1/19 exe/0/5/60 exe/3841/4/156';order='AP AW AW AP';;
 sampled) export HOLD=1 SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/0/8/72';order='AW AP AP AW';;
 disabled) export ZEROS3_XD_PROG_CACHE_MIB=0 HOLD=1 CASES='exe/0/5/40';order='AW AP AP AW';;
 native) unset ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB;export HISTORY2=1 AUTH=1 CASES='bulk/0/3/248 hist4/0/4/384';order='AP AW AW AP';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/burst.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch GOMAXPROCS=2 SIDE='tiny medium' CASES='exe/0/5/164 exe/3271/3/252'
   order='AW AP AP AW';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in AP) bin=$1;; AW) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
