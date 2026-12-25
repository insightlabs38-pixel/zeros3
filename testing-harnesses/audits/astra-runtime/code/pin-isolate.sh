#!/bin/bash
# First-use and repeated requests without any contribution from verified
# output spans. Keep the independent frame program and chunk caches on.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB
export PERIOD_US=10000 OBSERVE_WIN=1 OBSERVE_XD=1 ZEROS3_G1_RETIRE_ALL=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=0
case "$4" in
 no-span) export HOLD=1 CASES='exe/4185/1/112 exe/4185/3/256';order='CN AN AQ AQ AN CN AN CN AQ AQ CN AN';;
 link)
    scratch=$(mktemp -d "${TMPDIR:?}/links.XXXXXX")
    mkdir "$scratch/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
    export GOROOT=$scratch CASES='exe/2017/1/344 exe/0/2/128'
    order='AQ AN CN CN AN AQ';;
 program-off)
    export HOLD=1 ZEROS3_XD_PROG_CACHE_MIB=0 CASES='exe/4185/3/192'
    order='CN AQ AQ CN';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in CN) bin=$1;; AN) bin=$2;; AQ) bin=$3;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=0 AUTH=0 set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
