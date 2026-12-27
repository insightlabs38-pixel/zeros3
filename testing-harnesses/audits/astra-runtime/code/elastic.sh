#!/bin/bash
# AP lab. Distinguish queued work, a permanently idle slot and
# withholding one return on observed competing short demand.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=4000 OBSERVE_WIN=1 OBSERVE_XD=1 GOMAXPROCS=2
order='AP BU AXH full full AXH BU AP'
case $2 in
 quota|quiet|sampled)
  export AUTH=1 HISTORY2=1 CASES='hist4/0/4/416 bulk/0/4/232'
  if [[ $2 != quiet ]];then export SIDE='tiny medium';fi
  if [[ $2 == sampled ]];then export SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1;order='BU AP full AXH AXH full AP BU';fi;;
 pressure) export GOMAXPROCS=3 SIDE='tiny medium' AUTH=1 HISTORY2=1 CASES='hist4/0/4/392 bulk/0/4/218';order='AXH full AP BU BU AP full AXH';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/elastic.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch SIDE='tiny medium' PERIOD_US=3000 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/2/76 exe/3871/3/264'
  order='full AXH BU AP AP BU AXH full';;
 *) exit 2;;
esac
for arm in $order;do
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$2"
 [[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
 TURN_POLICY=$arm python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
