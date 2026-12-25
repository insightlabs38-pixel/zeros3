#!/bin/bash
# Side clients are paced. With slower foreground transfers they contribute
# more CPU per main operation. Also compare quiet at a fixed two Ps.
set -euo pipefail
unset AUTH HISTORY2 HOLD NOTRACE SIDE VERSIONS SAMPLE_RSS FOOTPRINT GOMAXPROCS ZEROS3_XD_PROG_CACHE_MIB ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB DIRECTORY
export PERIOD_US=8000 OBSERVE_XD=1
case $4 in
 active) export ZEROS3_G1_RETIRE_ALL=1 HOLD=1 ZEROS3_WINDOW_CACHE_MIB=0 GOMAXPROCS=2 CASES='exe/3833/3/144';order='off on on off';;
 plain) export NOTRACE=1 GOMAXPROCS=2 CASES='bulk/0/3/312';order='on off off on AT AP AP AT';;
 held|quiet)
   scratch=$(mktemp -d "${TMPDIR:?}/dir-probe.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/asm" "$scratch/bin/go"
   export GOROOT=$scratch ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/3/154 exe/2173/2/252'
   if [[ $4 == quiet ]];then
     export GOMAXPROCS=2 NOTRACE=1
     order='AP on off AT AT off on AP'
   else
     export SIDE='tiny medium'
     order='on AT AP off off AP AT on'
   fi;;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in AP) bin=$1;; AT) bin=$2;; on|off) bin=$3;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 DIRECTORY=$arm python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
