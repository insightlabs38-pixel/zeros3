#!/bin/bash
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB GOMAXPROCS
export PERIOD_US=10000 OBSERVE_WIN=1 OBSERVE_XD=1 ZEROS3_G1_RETIRE_ALL=1
case "$4" in
 compiler) export HOLD=1 CASES='exe/0/1/32 exe/4185/3/132';order='CN AN AQ AQ AN CN';;
 middle) export HOLD=1 SIDE='tiny medium' CASES='exe/0/3/56';order='AQ CN AN AN CN AQ';;
 sampled) export HOLD=1 NOTRACE=1 CASES='exe/0/1/18 exe/0/6/52' SAMPLE_RSS=1 FOOTPRINT=1;order='CN AN AQ AQ AN CN';;
 ordinary) unset ZEROS3_G1_RETIRE_ALL;export AUTH=1 HISTORY2=1 CASES='hist3/3091/3/360 hist4/0/2/240 bulk/0/3/132';order='AQ CN AN AN CN AQ';;
 held)
    scratch=$(mktemp -d "${TMPDIR:?}/pin.XXXXXX")
    mkdir "$scratch/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
    export GOROOT=$scratch CASES='exe/0/2/80 exe/2017/1/124'
    order='CN AN AQ AQ AN CN';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in CN) bin=$1;; AN) bin=$2;; AQ) bin=$3;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
