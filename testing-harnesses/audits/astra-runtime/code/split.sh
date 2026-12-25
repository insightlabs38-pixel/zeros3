#!/bin/bash
# One executable. "base" approximates CN with dormant switches,
# "all" approximates AJd. Same code shape, identical atomic counters.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROBE
export PERIOD_US=16000
case "$2" in
 demand) export CASES='exe/0/1/180 bulk/0/1/222' NOTRACE=1;order='base pool depth all all depth pool base';;
 diagnostic) export PROBE=1 SAMPLE_RSS=1 FOOTPRINT=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='bulk/0/12/312 exe/0/10/180';order='depth all base both pool quota quota pool both base all depth';;
 context) export PROBE=1 HISTORY2=1 AUTH=1 SIDE='long-hist2 tiny' SAMPLE_RSS=1 FOOTPRINT=1 CASES='bulk/0/6/236 exe/0/4/150';order='pool both base depth all all depth base both pool';;
 held)
    scratch=$(mktemp -d "${TMPDIR:?}/split.XXXXXX")
    mkdir "$scratch/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
    export GOROOT=$scratch HISTORY2=1 AUTH=1 SIDE='long-hist2 tiny' GOMAXPROCS=2 CASES='exe/4673/3/352 exe/0/4/164'
    order='all depth pool base base pool depth all';;
 *) exit 2;;
esac
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
for arm in $order;do
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$2"
 SPLIT=$arm python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
