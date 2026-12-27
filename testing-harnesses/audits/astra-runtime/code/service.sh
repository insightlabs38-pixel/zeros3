#!/bin/bash
# AP vs AXG. Multi-reader work, incidental maintenance and quiet reference.
set -euo pipefail
trial=${4:-AXG}
[[ $trial == AXG || $trial == AXH ]]
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=4000 OBSERVE_WIN=1 OBSERVE_XD=1
case "$3" in
 idle) export AUTH=1 HISTORY2=1 CASES='hist4/0/1/234 bulk/0/1/184';order='AP AXG AXG AP';;
 pressure) export AUTH=1 HISTORY2=1 SIDE='tiny medium' CASES='hist4/0/4/392 bulk/0/4/218';order='AXG AP AP AXG';;
 quota) export AUTH=1 HISTORY2=1 GOMAXPROCS=2 SIDE='tiny medium' CASES='hist4/0/4/416 bulk/0/4/232';order='AP AXG AXG AP';;
 serial) export ZEROS3_PIPE_WORKERS=1 SIDE='tiny medium' CASES='exe/0/2/118 bulk/0/3/180';order='AXG AP AP AXG';;
 scrub) export SIDE='tiny medium' CASES='exe/0/2/108+scrub';order='AP AXG AXG AP';;
 sampled) export AUTH=1 HISTORY2=1 SIDE='tiny medium' SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='hist4/0/6/312 bulk/0/6/180';order='AP AXG AXG AP';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/turn.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch SIDE='tiny medium' PERIOD_US=3000 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/2/76 exe/3871/3/264'
  order='AXG AP AP AXG';;
 *) exit 2;;
esac
for arm in ${order//AXG/$trial};do
 case "$arm" in AP) bin=$1;; AXG|AXH) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
