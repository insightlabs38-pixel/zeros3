#!/bin/bash
# Contrast default and high concurrency, local reconstruction and
# standalone pack pressure with the same signed client.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=16000 OBSERVE_WIN=1 OBSERVE_XD=1
case "$3" in
 ordinary) export CASES='bulk/0/1/196 exe/0/1/124 exe/4171/4/224';order='CN AJ AJ CN';;
 serial) export ZEROS3_PIPE_WORKERS=1 CASES='exe/0/2/86 bulk/1665/1/192';order='AJ CN CN AJ';;
 active) export HISTORY2=1 AUTH=1 SIDE='long-hist2 tiny' CASES='bulk/0/4/176 exe/0/3/132';order='CN AJ AJ CN';;
 stress) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='bulk/0/12/336 exe/0/10/200' NOTRACE=1 SAMPLE_RSS=1 FOOTPRINT=1;order='AJ CN CN AJ';;
 sampled) export HISTORY2=1 AUTH=1 SIDE='long-hist2 tiny' CASES='bulk/0/6/232 exe/0/4/144' SAMPLE_RSS=1 FOOTPRINT=1;order='CN AJ AJ CN';;
 held)
    scratch=$(mktemp -d "${TMPDIR:?}/quota.XXXXXX")
    mkdir "$scratch/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
    export GOROOT=$scratch HISTORY2=1 AUTH=1 SIDE='long-hist2 tiny' GOMAXPROCS=2 CASES='exe/4673/3/512 exe/0/4/216'
    order='AJ CN CN AJ';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in CN) bin=$1;; AJ) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
